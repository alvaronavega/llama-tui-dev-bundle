# Roadmap Técnico `llama-tui` - Arquitetura Multiplataforma e Multimodo

---

## Visão geral dos modos

- **Modo TUI local**: interface terminal conectada localmente ao backend
- **Modo servidor**: processo principal expõe API HTTP/REST para controle, stats, models, configs, logs e gerenciamento do `llama-server`
- **Modo client**: TUI pode conectar ao backend remoto (modo “client”)
- **Modo web**: servidor pode subir interface Web opcional (local ou remote-enabled)
- **Modo CLI/headless**: comandos via CLI para start/stop/status e automação (via API HTTP)

---

## Passos práticos planejados

- [x] Scripts multiplataforma para fetch/build/bundle/backend portátil
- [ ] Implementar módulo backend `internal/backend/server.go`
    - Expor REST API
    - Controlar e monitorar processo `llama-server` oficial
- [ ] Implementar TUI `main.go` para se conectar a backend local/remoto (modo client/server switch)
- [ ] Permitir rodar TUI, Server/API, WebUI em paralelo ou separado (flags/config)
- [ ] Documentar modos e arquitetura no README/PORTABLE_GO.md
- [ ] Implementar REST API endpoints principais:
    - /start, /stop, /status, /models, /stats, /logs, /config
- [ ] Implementar start opcional do Web UI dentro do server Go (`--web` flag)
- [ ] Prototipar Web UI leve (Go/React/Vue? Adaptável)
- [ ] Validar multiplataforma (Windows+Linux empacotando tudo via scripts)

---

## Considerações chave

- Multiplataforma desde o build ao runtime
- Backend modular (fácil automação e integração futura)
- Permitir deployment real local/headless ou remoto com múltiplos clients (TUI e WebUI)
- Pensar portabilidade: empacotar server/frontend/binaries juntos

---
