@echo off
rem Script para compilar a biblioteca e executáveis do llama.cpp via MSYS2 bash

setlocal

rem Caminho para bash do MSYS2, configurado pelo usuário
set MSYS2_BASH=C:\Agents\llama-tui\C\msys64\usr\bin\bash.exe

echo Building llama.cpp library and executables...

"%MSYS2_BASH%" -lc " \
  cd ../../third_party/llama.cpp && \
  make clean && \
  make -j$(nproc)"

if errorlevel 1 (
  echo Failed to build llama.cpp.
  exit /b 1
) else (
  echo Build completed successfully.
)

endlocal
