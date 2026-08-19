# API HTTP — llama-tui

Este documento descreve a API HTTP do modo `--server`.

## Base

Servidor padrão:
- `http://localhost:8080`

## Endpoints

### `GET /status`
Retorna status atual do processo gerenciado e configuração ativa.

Exemplo de resposta:
```json
{
  "status": "running",
  "executable": "llama-server.exe",
  "args": ["--host", "127.0.0.1", "--port", "8081"],
  "workdir": "llama-openvino"
}
```

---

### `GET /start?exe=...&workdir=...&args=...`
Inicia o backend `llama-server`.

Parâmetros opcionais:
- `exe`: caminho/nome do executável
- `workdir`: pasta de execução
- `args`: string de argumentos separada por espaço

Exemplo:
```text
/start?exe=llama-server.exe&workdir=llama-openvino&args=--host 127.0.0.1 --port 8081
```

---

### `GET /stop`
Encerra o processo gerenciado.

---

### `GET /config`
Lê a configuração atual do backend.

### `POST /config?exe=...&workdir=...&args=...`
Atualiza a configuração atual do backend.

---

### `GET /profiles`
Lista perfis disponíveis.

Perfis atuais:
- `cpu`
- `openvino`

Exemplo:
```json
{
  "profiles": [
    {
      "name": "cpu",
      "executable": "llama-server.exe",
      "workdir": "",
      "default_args": ["--host", "127.0.0.1", "--port", "8081"]
    },
    {
      "name": "openvino",
      "executable": "llama-server.exe",
      "workdir": "llama-openvino",
      "default_args": ["--host", "127.0.0.1", "--port", "8081"]
    }
  ]
}
```

---

### `GET /profile/select?name=cpu|openvino`
Seleciona e aplica um perfil.

---

### `GET /models?dir=...`
Lista arquivos `.gguf` do diretório informado.

Se `dir` não for enviado:
- usa `workdir` se existir
- senão usa diretório atual

---

### `GET /stats`
Retorna estatísticas do sistema e do processo.

Campos atuais:
- status
- uptime_s
- system
- cpu.percent_total
- cpu.cores_logical
- memory.total
- memory.available
- memory.used
- memory.usedPercent
- llama.tokens_per_s (placeholder)
- llama.requests (placeholder)

---

### `GET /logs`
Retorna logs capturados de `stdout` / `stderr` do processo backend.

Formato:
```json
{
  "logs": [
    "linha 1",
    "linha 2"
  ]
}
```

## Observações

- O buffer de logs atual é simples e mantido em memória.
- A API atual é MVP e será expandida com:
  - detecção automática de profile
  - métricas mais detalhadas
  - integração client/server no TUI
  - WebUI opcional
