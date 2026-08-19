# Instalando Go Portátil para llama-tui

Para construir e rodar o projeto `llama-tui` sem permissões administrativas em Windows, recomendamos usar uma instalação portátil do Go, versão **1.21 ou superior**.

## Passos para configurar Go portátil

1. Baixe a versão zip oficial do Go para Windows:

   - Acesse: https://go.dev/dl/
   - Escolha a versão Windows ZIP Archive (ex: `go1.21.windows-amd64.zip`)

2. Descompacte o arquivo na pasta do projeto assim:

```
llama-tui\.toolchain\go\
```

   O executável `go.exe` deverá estar em:

```
llama-tui\.toolchain\go\bin\go.exe
```

3. No terminal, execute o script para configurar o ambiente:

```
tools\env.cmd
```

4. Teste a instalação com:

```
go version
```

5. Caso reflita versão incompatível ou erro, substitua os arquivos descompactados por uma versão recente do Go zip.

## Alternativa

Você pode também usar a ferramenta golang-portable-windows:

- https://github.com/josephspurrier/golang-portable-windows
- Atenção para baixar versões atualizadas e compatíveis.

## Observações

- Versões antigas do Go (ex: 1.9.x) não suportam os módulos e recursos usados pelo projeto.
- A configuração do PATH é feita apenas para a sessão do prompt, garantindo portabilidade.

Em caso de dúvidas, consulte:

- [Documentação oficial do Go](https://go.dev/doc/)
- [Configuração do PATH no Windows](https://stackoverflow.com/questions/1488373/how-to-set-path-environment-variable-in-windows-7)
