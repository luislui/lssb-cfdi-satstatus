package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"lssb-cfdi-satstatus/internal/sat"

	"go.uber.org/zap"
)

// StatusRequest is the JSON body for CFDI status consulta.
type StatusRequest struct {
	RFCEmisor   string `json:"rfc_emisor"`
	RFCReceptor string `json:"rfc_receptor"`
	Total       string `json:"total"`
	UUID        string `json:"uuid"`
}

// StatusResponse is the JSON response.
type StatusResponse struct {
	Estado string `json:"estado"`
}

// StatusHandler handles POST /api/v1/sat/cfdi/status.
func StatusHandler(satClient *sat.Client, log *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}

		var req StatusRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Warn("status decode error", zap.Error(err))
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
			return
		}

		if req.RFCEmisor == "" || req.RFCReceptor == "" || req.Total == "" || req.UUID == "" {
			log.Warn("status validation failed", zap.Any("request", req))
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "rfc_emisor, rfc_receptor, total and uuid are required"})
			return
		}

		params := sat.ConsultaParams{
			RFCEmisor:   req.RFCEmisor,
			RFCReceptor: req.RFCReceptor,
			Total:       req.Total,
			UUID:        req.UUID,
		}

		ctx := r.Context()
		start := time.Now()

		// Run SAT consulta in a goroutine; wait for result or context cancellation.
		resultCh := make(chan string, 1)
		go func() {
			resultCh <- satClient.Consulta(ctx, params)
		}()

		var estado string
		select {
		case estado = <-resultCh:
			// done
		case <-ctx.Done():
			log.Warn("request cancelled", zap.Error(ctx.Err()))
			estado = sat.EstadoError
		}

		latency := time.Since(start)
		if estado == sat.EstadoError {
			log.Error("consulta returned error or failed", zap.String("uuid", req.UUID), zap.Duration("latency", latency))
		} else {
			log.Info("consulta ok", zap.String("uuid", req.UUID), zap.String("estado", estado), zap.Duration("latency", latency))
		}

		writeJSON(w, http.StatusOK, StatusResponse{Estado: estado})
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
