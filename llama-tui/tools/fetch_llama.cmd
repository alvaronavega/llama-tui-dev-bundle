@echo off
rem Script para clonar/atualizar o repo oficial llama.cpp via MSYS2 bash

setlocal

rem Caminho para bash do MSYS2, configurado pelo usuário
set MSYS2_BASH=C:\Agents\llama-tui\C\msys64\usr\bin\bash.exe

echo Fetching or updating official llama.cpp repository...

"%MSYS2_BASH%" -lc " \
  if [ ! -d ../../third_party/llama.cpp ]; then \
    git clone https://github.com/ggerganov/llama.cpp.git ../../third_party/llama.cpp; \
  else \
    cd ../../third_party/llama.cpp && git pull origin master; \
  fi"

if errorlevel 1 (
  echo Failed to fetch or update llama.cpp repository.
  exit /b 1
) else (
  echo Done.
)

endlocal
