@echo off
rem Gera um bundle portátil com o TUI + binários do llama.cpp

setlocal enabledelayedexpansion

set PROJECT_ROOT=%~dp0..
set DIST_DIR=%PROJECT_ROOT%\dist\llama-tui-portable
set GO_ROOT=%PROJECT_ROOT%\go
set GO_BIN=%GO_ROOT%\bin\go.exe
set LLAMA_ROOT=%PROJECT_ROOT%\third_party\llama.cpp

echo Creating portable bundle directories...
if exist "%DIST_DIR%" rmdir /s /q "%DIST_DIR%"
mkdir "%DIST_DIR%"
mkdir "%DIST_DIR%\bin"
mkdir "%DIST_DIR%\tools"

echo Building llama-tui.exe...
set GOROOT=%GO_ROOT%
set PATH=%GO_ROOT%\bin;%PATH%
"%GO_BIN%" build -o "%DIST_DIR%\llama-tui.exe" .\cmd
if errorlevel 1 (
  echo Failed to build llama-tui.exe
  exit /b 1
)

echo Copying llama.cpp binaries...
if exist "%LLAMA_ROOT%\llama-server.exe" copy "%LLAMA_ROOT%\llama-server.exe" "%DIST_DIR%\bin\" >nul
if exist "%LLAMA_ROOT%\llama-cli.exe" copy "%LLAMA_ROOT%\llama-cli.exe" "%DIST_DIR%\bin\" >nul
if exist "%LLAMA_ROOT%\llama.dll" copy "%LLAMA_ROOT%\llama.dll" "%DIST_DIR%\bin\" >nul
if exist "%LLAMA_ROOT%\ggml.dll" copy "%LLAMA_ROOT%\ggml.dll" "%DIST_DIR%\bin\" >nul
if exist "%LLAMA_ROOT%\ggml-base.dll" copy "%LLAMA_ROOT%\ggml-base.dll" "%DIST_DIR%\bin\" >nul
if exist "%LLAMA_ROOT%\ggml-cpu.dll" copy "%LLAMA_ROOT%\ggml-cpu.dll" "%DIST_DIR%\bin\" >nul

echo Copying helper tools and docs...
copy "%PROJECT_ROOT%\tools\env.cmd" "%DIST_DIR%\tools\" >nul
copy "%PROJECT_ROOT%\README.md" "%DIST_DIR%\" >nul

echo Portable bundle created at:
echo %DIST_DIR%

endlocal
