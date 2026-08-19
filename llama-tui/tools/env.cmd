@echo off
setlocal

REM -----------------------------------------------------------------------------
REM llama-tui portable environment
REM -----------------------------------------------------------------------------
REM Expected layout:
REM   llama-tui\.toolchain\go\bin\go.exe
REM
REM After placing/confirming the Go toolchain there, run:
REM   tools\env.cmd
REM and then:
REM   go version
REM   go mod tidy
REM   go run .\cmd
REM -----------------------------------------------------------------------------

set ROOT=%~dp0..
set GOPATH=%ROOT%\.gopath
set GOMODCACHE=%ROOT%\.gomodcache

if exist "%ROOT%\.toolchain\go\bin\go.exe" (
  set PATH=%ROOT%\.toolchain\go\bin;%PATH%
  echo Using portable Go from %ROOT%\.toolchain\go\bin\go.exe
) else (
  echo Portable Go not found at %ROOT%\.toolchain\go\bin\go.exe
  echo Place a Go toolchain there.
)

echo ROOT=%ROOT%
echo GOPATH=%GOPATH%
echo GOMODCACHE=%GOMODCACHE%
echo PATH updated for this session.

endlocal & (
  set PATH=%PATH%
  set ROOT=%ROOT%
  set GOPATH=%GOPATH%
  set GOMODCACHE=%GOMODCACHE%
)
