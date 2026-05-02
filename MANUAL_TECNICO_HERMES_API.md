# Manual Tecnico IA - Integracao Portatil com Hermes

## Objetivo
Este manual descreve a arquitetura que funciona para conversar com o Hermes Agent via API REST, sem dependencia estrutural de SSH, com sessao e callback.

## Travas Resolvidas
1. Conversa de IA sem depender de TTY/WS fragil.
2. Resposta textual consistente para `mode=chat`.
3. Continuidade de contexto entre mensagens.
4. Portabilidade para diferentes ambientes de deploy.

## Decisao Tecnica que Funciona
Usar `RUNNER_MODE=hermes_cli_local` como caminho principal.

A API executa o Hermes CLI diretamente:
- `hermes chat -Q -q "<mensagem>"`
- `--resume <session_id_remoto>` para manter contexto.

SSH ficou opcional (`hermes_cli_ssh`) apenas para desenvolvimento remoto.

## Arquitetura Implementada
1. Cliente chama `POST /v1/responses`.
2. API enfileira e processa assincronamente.
3. Runner `hermes_cli` envia a mensagem para o Hermes CLI.
4. API mapeia `session_id` local para `session_id` remoto do Hermes.
5. API atualiza status e envia eventos para callback.

## Modos de Execucao
- `hermes_cli_local` (recomendado): execucao local, portatil.
- `hermes_cli_ssh` (opcional): desenvolvimento remoto.
- `ws` e `ssh_exec`: modos alternativos.

## Variaveis de Ambiente Relevantes (Portavel)
```env
RUNNER_MODE=hermes_cli_local
LOCAL_SHELL=sh
HERMES_CLI_BIN=/opt/hermes/hermes
HERMES_CLI_VENV_ACTIVATE=/opt/hermes/.venv/bin/activate
HERMES_CLI_EXEC_PREFIX=
```

`HERMES_CLI_EXEC_PREFIX` e opcional:
- vazio: API executa Hermes no proprio ambiente.
- exemplo: `docker exec -i hermes-agent-ecpt-hermes-agent-1` quando API e Hermes estao no mesmo host, mas em containers diferentes.

## Contrato de Entrada
Endpoint:
- `POST /v1/responses`

Campos principais:
- `model`: string
- `mode`: `chat` ou `command` (default: `command`)
- `input`: texto
- `session_id`: string para continuidade de contexto
- `callback_url`: opcional (prioriza sobre `.env`)

Exemplo:
```json
{
  "model": "hermes-1",
  "mode": "chat",
  "input": "Quem e voce?",
  "session_id": "sess_cliente_001",
  "callback_url": "https://seu-sistema/callback"
}
```

## Fluxo de Sessao que Funciona
1. Primeira mensagem entra com `mode: "chat"` e `session_id`.
2. Hermes responde e retorna `session_id` remoto.
3. API salva o mapeamento local -> remoto.
4. Proximas mensagens no mesmo `session_id` usam `--resume` automaticamente.

## Passos de Implementacao Aplicados
1. Criado `mode` no payload de `/v1/responses` (`chat`/`command`).
2. Atualizada interface do runner para receber `session_id`.
3. Implementado runner `hermes_cli` com:
   - ativacao de venv
   - execucao `hermes chat -Q -q`
   - suporte a `--resume`
4. Implementado executor local (`cmdexec`) para remover dependencia obrigatoria de SSH.
5. Adicionado `HERMES_CLI_EXEC_PREFIX` para cenarios com `docker exec`.
6. Mantido callback assicrono com eventos de ciclo de vida.
7. Validado E2E com `mode=chat` retornando resposta textual do Hermes.

## Evidencia de Funcionamento
Teste validado com:
- Input: `mode=chat`, `input="Quem e voce?"`
- Output: `status=completed` com resposta do Hermes em `output_text`.

## Arquivos-Chave
- `cmd/api/main.go`
- `internal/config/config.go`
- `internal/httpapi/api.go`
- `internal/service/response_service.go`
- `internal/hermescli/client.go`
- `internal/cmdexec/client.go`

