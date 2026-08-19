# llama-tui

## Modos de execução

Este projeto tem um binário principal com 2 modos:

### 1) TUI (padrão)
Abre a interface no terminal para controle local.

```bash
llama-tui
```

### 2) Server (API HTTP)
Sobe um servidor HTTP no processo (para automação/clients remotos).

```bash
llama-tui --server
```

> Por padrão o server escuta em `localhost:8080` (MVP). Ajuste será refinado.

---

## API HTTP (MVP)

Endpoints disponíveis:

- `GET /status`  
  Retorna status atual + config de execução.

- `GET /start?exe=...&workdir=...&args=...`  
  Inicia o processo backend (`llama-server`), com overrides opcionais.

- `GET /stop`  
  Para o processo backend.

- `GET|POST /config?exe=...&workdir=...&args=...`  
  Lê/ajusta configuração atual do backend.

- `GET /profiles`  
  Lista perfis disponíveis (`cpu`, `openvino`).

- `GET /profile/select?name=cpu|openvino`  
  Seleciona um profile e aplica defaults no backend.

- `GET /models?dir=...`  
  Lista modelos `.gguf` no diretório informado (ou `workdir`).

- `GET /stats`  
  Métricas reais (CPU/RAM/uptime) + placeholders para métricas do llama.

- `GET /logs`  
  Retorna logs capturados via stdout/stderr do processo backend (buffer simples em memória).

---

## Perfis (CPU / OpenVINO / Intel GPU/NPU)

Para manter o projeto simples e portátil, usamos poucos perfis:

- **cpu**: build padrão do `llama-server`
- **openvino**: build OpenVINO (pode atender Intel CPU/GPU e, dependendo do ambiente, Intel NPU)

A seleção de device específico (CPU/GPU/NPU) tende a ser feita por **argumentos do backend** quando disponível.

---

## Scripts (Windows / Linux)

Scripts essenciais em `tools/`:

- Windows:
  - `fetch_llama.cmd` (clona/atualiza repo oficial)
  - `build_llama.cmd` (compila via MSYS2)
  - `bundle_portable.cmd` (gera bundle portátil)
  - `env.cmd` (Go portátil)

- Linux:
  - `fetch_llama.sh`
  - `build_llama.sh`
  - `bundle_portable.sh`
  - `env.sh`

---

## Observações importantes

- Este projeto controla o `llama-server` como processo externo (oficial).
- A detecção automática de GPU/NPU e a WebUI ainda estão em evolução (ver `docs/roadmap.md`).
# llama-tui

Interface TUI (Terminal User Interface) para gerenciar e interagir com `llama.cpp` (`llama-server` e `llama-cli`), feita com Go, Bubble Tea e Lipgloss, totalmente portátil para rodar em ambientes Windows sem permissão de admin.

## Objetivo

- Start/stop dos binários `llama-server.exe` e `llama-cli.exe`
- Seleção e visualização de modelos `.gguf`, `.mmproj` etc
- Configuração dinâmica de flags e argumentos
- Visualização de logs, estatísticas e recursos do sistema
- Perfis de parâmetros/modelo
- TUI bonito usando [Bubble Tea](https://github.com/charmbracelet/bubbletea) e [Lipgloss](https://github.com/charmbracelet/lipgloss)

## Roadmap

Veja [`docs/roadmap.md`](docs/roadmap.md) para um detalhamento dos requisitos, arquitetura e etapas.

## Requisitos

- Windows 11 (mas compatível com Windows 10+)
- Go portátil já presente em `llama-tui\go\bin\go.exe`
- Binários compatíveis do `llama.cpp` (como em `llama-openvino/` neste workspace)

## Começando

1. Entre na pasta do projeto:
   ```sh
   cd llama-tui
   ```
2. Carregue o ambiente portátil:
   ```sh
   tools\env.cmd
   ```
3. Rode:
   ```sh
   go version
   go mod tidy
   go run ./cmd/main.go
   ```

## Stack utilizada

- Go
- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [Lipgloss](https://github.com/charmbracelet/lipgloss)
- [Bubbles](https://github.com/charmbracelet/bubbles) (componentes prontos)
- Go portátil local em `go\bin`

## Estrutura de pastas

```
llama-tui/
  cmd/        # Entrypoint main.go
  internal/   # Lógica de negócio, TUI, models, processos
  pkg/        # Pacotes utilitários e reusáveis
  src/        # Reservado para fontes externos ou legacy
  docs/       # Documentação do projeto
  tools/      # Scripts utilitários de ambiente
  go/         # Toolchain Go portátil local
