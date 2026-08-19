package backend

import (
	"errors"
	"runtime"
)

// BackendProfile representa qual engine/binário vamos usar para rodar o llama.cpp.
//
// Ideia: manter o frontend (TUI/Client) agnóstico, e trocar apenas o profile.
//
// Em Windows, normalmente cada profile vem como uma pasta com executável + DLLs.
// Em Linux, normalmente é um binário + .so no mesmo diretório ou em LD_LIBRARY_PATH.
//
// Exemplos práticos:
// - CPU padrão: llama-server(.exe) + ggml-cpu + ggml
// - OpenVINO:   llama-openvino/llama-server(.exe) + libs OpenVINO
//
// Obs: Intel NPU normalmente entra pelo stack OpenVINO.
// Então a sugestão é tratar CPU e OpenVINO como perfis, e deixar o device
// específico (CPU/GPU/NPU) ser ajustado por argumentos do backend.
type BackendProfile struct {
	Name        string   `json:"name"`
	Executable  string   `json:"executable"`
	WorkDir     string   `json:"workdir"`
	DefaultArgs []string `json:"default_args"`
}

func DefaultProfiles() []BackendProfile {
	return []BackendProfile{
		{
			Name:       "cpu",
			Executable: defaultLlamaServerName(),
			WorkDir:    "",
			DefaultArgs: []string{
				"--host", "127.0.0.1",
				"--port", "8081",
			},
		},
		{
			Name:       "openvino",
			Executable: defaultLlamaServerName(),
			WorkDir:    "llama-openvino",
			DefaultArgs: []string{
				"--host", "127.0.0.1",
				"--port", "8081",
			},
		},
	}
}

func defaultLlamaServerName() string {
	if runtime.GOOS == "windows" {
		return "llama-server.exe"
	}
	return "llama-server"
}

func (p BackendProfile) Validate() error {
	if p.Name == "" {
		return errors.New("profile name is required")
	}
	if p.Executable == "" {
		return errors.New("profile executable is required")
	}
	return nil
}
