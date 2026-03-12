package sat

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	EstadoNoEncontrado = "No encontrado"
	EstadoVigente      = "Vigente"
	EstadoCancelado    = "Cancelado"
	EstadoError        = "Error"
)

const soapAction = `http://tempuri.org/IConsultaCFDIService/Consulta`

// Client calls the SAT ConsultaCFDI SOAP service.
type Client struct {
	baseURL string
	timeout time.Duration
	client  *http.Client
}

// NewClient builds a SAT client.
func NewClient(baseURL string, timeoutSec int) *Client {
	timeout := time.Duration(timeoutSec) * time.Second
	return &Client{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		timeout: timeout,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// ConsultaParams holds the CFDI query parameters.
type ConsultaParams struct {
	RFCEmisor   string
	RFCReceptor string
	Total       string
	UUID        string
}

// Consulta calls the SAT and returns the estado string.
// It is safe to call from a goroutine; use ctx for cancellation (e.g. request context).
func (c *Client) Consulta(ctx context.Context, p ConsultaParams) string {
	expr := fmt.Sprintf("?re=%s&rr=%s&tt=%s&id=%s",
		p.RFCEmisor, p.RFCReceptor, p.Total, p.UUID)
	body := buildSOAPEnvelope(expr)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader([]byte(body)))
	if err != nil {
		return EstadoError
	}
	req.Header.Set("Content-Type", `text/xml;charset="utf-8"`)
	req.Header.Set("Accept", "text/xml")
	req.Header.Set("SOAPAction", soapAction)

	resp, err := c.client.Do(req)
	if err != nil {
		return EstadoError
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return EstadoError
	}

	return parseEstado(resp.Body)
}

func buildSOAPEnvelope(expresionImpresa string) string {
	// CDATA escape: ]]> in value would break CDATA; replace if ever needed
	const tpl = `<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tem="http://tempuri.org/">` + "\n" +
		`<soap:Body>` + "\n" +
		`<tem:Consulta>` + "\n" +
		`<tem:expresionImpresa><![CDATA[%s]]></tem:expresionImpresa>` + "\n" +
		`</tem:Consulta>` + "\n" +
		`</soap:Body>` + "\n" +
		`</soap:Envelope>`
	return fmt.Sprintf(tpl, expresionImpresa)
}

// parseEstado reads the SOAP response body and extracts Estado; returns one of the four constants.
func parseEstado(r io.Reader) string {
	dec := xml.NewDecoder(r)
	var estado string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return EstadoError
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		local := se.Name.Local
		if local != "Estado" {
			continue
		}
		var inner struct {
			XMLName xml.Name
			Value   string `xml:",chardata"`
		}
		inner.XMLName = se.Name
		if err := dec.DecodeElement(&inner, &se); err != nil {
			return EstadoError
		}
		estado = strings.TrimSpace(inner.Value)
		break
	}
	return mapEstado(estado)
}

func mapEstado(s string) string {
	switch s {
	case "No encontrado", "No Encontrado":
		return EstadoNoEncontrado
	case "Vigente":
		return EstadoVigente
	case "Cancelado":
		return EstadoCancelado
	default:
		return EstadoError
	}
}
