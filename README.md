# hermes-api-go

API REST estilo OpenAI para orquestrar o Hermes Agent e entregar resultados em callback realtime.

## Features
- `POST /v1/responses`
- `GET /v1/responses/{id}`
- `POST /v1/sessions`
- fila async com workers
- callback com retry e assinatura HMAC
- prioridade de callback: payload `callback_url` > `.env`

## Rodar local
```bash
cp .env.example .env
# ajuste RUNNER_MODE e Hermes CLI

go mod tidy
go run ./cmd/api
```

## Docker
```bash
docker compose up -d --build
```

## Endpoints
### Health
`GET /health`

### Criar sessão
`POST /v1/sessions`

### Criar response
`POST /v1/responses`

Body:
```json
{
  "model": "hermes-1",
  "mode": "chat",
  "input": "echo oi",
  "session_id": "sess_123",
  "callback_url": "https://seu-sistema.com/callback",
  "metadata": {"tenant_id": "acme"}
}
```

Resposta:
```json
{
  "id": "resp_...",
  "object": "response",
  "model": "hermes-1",
  "status": "queued",
  "session_id": "sess_123",
  "created": 1770000000
}
```

### Consultar response
`GET /v1/responses/{id}`

## Callback events
- `response.queued`
- `response.started`
- `response.delta`
- `response.completed`
- `response.failed`

Headers enviados:
- `X-Hermes-Delivery`
- `X-Hermes-Signature` (se `CALLBACK_HMAC_SECRET` configurado)

## Deploy GHCR + Hostinger
1. Suba o projeto para GitHub.
2. Workflow `.github/workflows/docker-image.yml` gera imagem em `ghcr.io/<owner>/<repo>`.
3. Na VPS/Hostinger, use compose stack apontando para a imagem publicada.

Exemplo stack:
```yaml
services:
  hermes-api-go:
    image: ghcr.io/SEU_OWNER/hermes-api-go:latest
    restart: unless-stopped
    ports:
      - "8080:8080"
    env_file:
      - .env
```

- RUNNER_MODE: `hermes_cli_local` (recomendado), `hermes_cli_ssh`, `ws` ou `ssh_exec`
- HERMES_CLI_EXEC_PREFIX: opcional. Ex.: `docker exec -i hermes-agent-ecpt-hermes-agent-1`
- HERMES_WS_MODE: `hermes` (default) ou `ttyd` (somente quando `RUNNER_MODE=ws`)
- mode no payload: `chat` ou `command` (default)
