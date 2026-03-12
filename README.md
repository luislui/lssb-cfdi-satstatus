# lssb-cfdi-satstatus

Versión: **1.0.0**

Backend en Go que actúa como proxy entre el frontend (lss-cfdi-reader) y el servicio SOAP de consulta de estado CFDI del SAT. Expone una API REST/JSON y traduce las peticiones a SOAP, evitando problemas con CORS.

## Rutas

| Método | Ruta | Descripción |
|--------|------|--------------|
| POST | `/api/v1/sat/cfdi/status` | Consulta el estado de un CFDI en el SAT |
| GET | `/health` | Health check (probes, orquestación) |

### Consulta de estado (POST /api/v1/sat/cfdi/status)

**Request (JSON):**
```json
{
  "rfc_emisor": "RFC_EMISOR",
  "rfc_receptor": "RFC_RECEPTOR",
  "total": "1234.56",
  "uuid": "UUID_DEL_CFDI"
}
```

**Response (JSON):**
```json
{
  "estado": "Vigente"
}
```

Valores posibles de `estado`: `"No encontrado"` | `"Vigente"` | `"Cancelado"` | `"Error"`.

## Configuración

Por defecto se busca un archivo `config.yaml` en el directorio actual o en `./config`. La ruta se puede sobreescribir con la variable de entorno `CONFIG_PATH`.

Variables de entorno (sobrescriben el YAML):

| Variable | Descripción |
|----------|-------------|
| `HOST` | Host donde escuchar: `0.0.0.0` (todas las interfaces) o `127.0.0.1` (solo localhost). Default: 0.0.0.0 |
| `PORT` | Puerto del servidor (default: 8080) |
| `SAT_URL` | URL del servicio SOAP del SAT |
| `SAT_TIMEOUT` | Timeout en segundos para la llamada al SAT |
| `CORS_ORIGINS` | Orígenes permitidos (CORS) |
| `LOG_FILE` | Ruta del archivo de log |

Ejemplo de `config.yaml`: ver `config.example.yaml`.

## Ejecución

```bash
# Con config por defecto (config.yaml o valores por defecto + env)
go run ./cmd/server

# O compilar y ejecutar
go build -o lssb-cfdi-satstatus ./cmd/server
./lssb-cfdi-satstatus
```

Ejemplo de llamada a la API:

```bash
curl -X POST http://localhost:8080/api/v1/sat/cfdi/status \
  -H "Content-Type: application/json" \
  -d '{"rfc_emisor":"ABC123","rfc_receptor":"XYZ789","total":"1000.00","uuid":"abc-def-uuid"}'
```

## Servicio systemd

En `deploy/` hay un archivo de unidad systemd para ejecutar el backend como servicio.

1. Instalar el binario y la configuración, por ejemplo en `/opt/lssb-cfdi-satstatus/`:
   - `lssb-cfdi-satstatus` (binario)
   - `config.yaml`
   - Opcional: archivo `env` con variables de entorno (`PORT`, `HOST`, etc.)

2. Crear usuario y grupo si no existen:
   ```bash
   sudo useradd -r -s /bin/false lssb
   ```

3. Copiar el unit e iniciar:
   ```bash
   sudo cp deploy/lssb-cfdi-satstatus.service /etc/systemd/system/
   sudo systemctl daemon-reload
   sudo systemctl enable lssb-cfdi-satstatus
   sudo systemctl start lssb-cfdi-satstatus
   ```

Ajusta en el `.service` las rutas (`WorkingDirectory`, `ExecStart`) y el usuario (`User`, `Group`) si usas otra ubicación.

## Requisitos

- Go 1.21+
