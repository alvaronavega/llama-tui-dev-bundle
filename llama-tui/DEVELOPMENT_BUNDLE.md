# Development bundle — llama-tui

Este diretório é um pacote mínimo para continuar o desenvolvimento do `llama-tui` em outra máquina/pasta.

## O que está incluído

- Código-fonte Go do projeto:
  - `cmd/`, `internal/`, `pkg/`, `tools/`, `docs/`, `src/`
  - `go.mod`, `go.sum`, `README.md`, `.gitignore`

- Dependências externas úteis (sem modelos):
  - `_external/llama-openvino/` — binários do llama.cpp com OpenVINO + DLLs (opcional, mas prático).
  - `_external/llama-b10502-*.zip|tar.gz` — archives baixados (se existiam no host de origem).

## O que NÃO está incluído

- Modelos `.gguf`/`.mmproj` (pedido explícito): não foram incluídos.
- Cache de módulos Go (`.gomodcache`) e `GOPATH` (`.gopath`): podem ser recriados rodando `go mod download`.
- O toolchain Go portátil: **não estava presente no host de origem** em `llama-tui/.toolchain/go/bin/go.exe`.

## Como usar em outro lugar

1) Copie o diretório `llama-tui/` inteiro (este bundle) para o destino.

2) Instale Go no sistema **ou** coloque um Go portátil em:

```
llama-tui/.toolchain/go/bin/go.exe
```

3) No Windows, carregue o ambiente:

```
tools\env.cmd
```

4) Build/test/run:

```
go mod tidy

go test ./...

go run .\cmd
```

## Notas sobre o backend (llama.cpp)

- O `llama-tui` controla um processo externo (`llama-server`).
- Se você quiser rodar com OpenVINO, use o profile `openvino` e garanta que `_external/llama-openvino/` exista (ou ajuste `WorkDir`/`Executable`).
