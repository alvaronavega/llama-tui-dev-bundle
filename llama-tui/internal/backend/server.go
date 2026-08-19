package backend

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
)

// LlamaServerManager gerencia o ciclo de vida de um processo externo do llama.cpp
// (ex.: `llama-server(.exe)`), mantendo configuração persistida, buffer de logs e
// métricas básicas do host.
//
// Thread-safety:
//   - Campos de configuração e status são protegidos por mu.
//   - O buffer de logs é protegido por logMu.
//
// Observação: este código é MVP; intencionalmente evita orquestração complexa
// (supervisão, retries, graceful shutdown) para manter portabilidade.
//
// A configuração é persistida em JSON via ConfigPath.
// Por padrão, ConfigPath aponta para `llama-tui/config.json`.
// Se o arquivo não existir, loadConfig retorna erro e o manager segue com defaults.
// (O erro é ignorado no NewLlamaServerManager.)
func (lsm *LlamaServerManager) consumeLogs(reader io.ReadCloser) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		lsm.AddLog(scanner.Text())
	}
}

// LlamaServerManager encapsula:
//   - processo (`cmd`)
//   - estado (`status`)
//   - configuração (Executable/Args/WorkDir)
//   - persistência de configuração (ConfigPath)
//   - logs em memória
//   - timestamp de início (uptime)
//
// Status possíveis (MVP): "stopped", "starting", "running", "error".
type LlamaServerManager struct {
	cmd         *exec.Cmd
	mu          sync.Mutex
	status      string // "stopped", "starting", "running", "error"
	Executable  string
	Args        []string
	WorkDir     string
	ConfigPath  string // path to persistent config JSON file
	startedAt   time.Time
	logMu       sync.Mutex
	logs        []string // buffer simples (MVP)
}

// Config é a estrutura persistida em disco (JSON).
//
// Observação: alguns campos são derivados dos Args (ModelPath/Device) e/ou do WorkDir
// (Profile) no momento do save.
type Config struct {
	Executable string   `json:"executable"`
	Args       []string `json:"args"`
	WorkDir    string   `json:"workdir"`
	ModelPath  string   `json:"modelPath"`
	Profile    string   `json:"profile"`
	Device     string   `json:"device"`
}

// NewLlamaServerManager cria um manager com defaults e tenta carregar o config.
//
// Defaults:
//   - Executable: "llama-server" (ou "llama-server.exe" se o profile selecionar)
//   - Args: vazio
//   - ConfigPath: "llama-tui/config.json"
func NewLlamaServerManager() *LlamaServerManager {
	lsm := &LlamaServerManager{
		status:     "stopped",
		Executable: "llama-server",
		Args:       []string{},
		ConfigPath: "llama-tui/config.json",
	}
	_ = lsm.loadConfig()
	return lsm
}

// loadConfig carrega o JSON em ConfigPath e aplica overrides em memória.
func (lsm *LlamaServerManager) loadConfig() error {
	lsm.mu.Lock()
	defer lsm.mu.Unlock()
	data, err := os.ReadFile(lsm.ConfigPath)
	if err != nil {
		return err
	}
	var cfg Config
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return err
	}
	if cfg.Executable != "" {
		lsm.Executable = cfg.Executable
	}
	if cfg.Args != nil {
		lsm.Args = cfg.Args
	}
	if cfg.WorkDir != "" {
		lsm.WorkDir = cfg.WorkDir
	}
	return nil
}

// saveConfig grava a configuração atual em ConfigPath.
//
// Campos derivados:
//   - ModelPath e Device são extraídos de Args.
//   - Profile é inferido de WorkDir (heurística).
func (lsm *LlamaServerManager) saveConfig() error {
	lsm.mu.Lock()
	defer lsm.mu.Unlock()
	cfg := Config{
		Executable: lsm.Executable,
		Args:       append([]string{}, lsm.Args...),
		WorkDir:    lsm.WorkDir,
		ModelPath:  extractArgValue(lsm.Args, "--model"),
		Profile:    detectProfile(lsm.WorkDir),
		Device:     extractArgValue(lsm.Args, "--device"),
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(lsm.ConfigPath, data, 0644)
}

// extractArgValue retorna o valor imediatamente após uma flag (ex.: "--model")
// dentro de um slice de args estilo argv.
func extractArgValue(args []string, key string) string {
	for i := 0; i < len(args)-1; i++ {
		if args[i] == key {
			return args[i+1]
		}
	}
	return ""
}

func basenameOrEmpty(path string) string {
	if path == "" {
		return ""
	}
	return filepath.Base(path)
}

// formatBytes converte bytes para uma string legível (KB/MB/GB).\
func formatBytes(v uint64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)
	switch {
	case v >= GB:
		return fmt.Sprintf("%.2f GB", float64(v)/float64(GB))
	case v >= MB:
		return fmt.Sprintf("%.2f MB", float64(v)/float64(MB))
	case v >= KB:
		return fmt.Sprintf("%.2f KB", float64(v)/float64(KB))
	default:
		return fmt.Sprintf("%d B", v)
	}
}

// detectProfile aplica uma heurística simples para inferir o profile a partir do WorkDir.\
func detectProfile(workDir string) string {
	if strings.Contains(strings.ToLower(workDir), "openvino") {
		return "openvino"
	}
	return "cpu"
}

// ModelsRoot retorna o diretório base onde o projeto procura modelos.\
//
// No estado atual (MVP), o root é sempre `llama-tui/models`.
func (lsm *LlamaServerManager) ModelsRoot() string {
	if lsm.WorkDir == "." || lsm.WorkDir == "" {
		return "llama-tui/models"
	}
	return "llama-tui/models"
}

// ListModels lista modelos `.gguf` dentro de ModelsRoot().\
func (lsm *LlamaServerManager) ListModels() ([]string, error) {
	root := lsm.ModelsRoot()
	matches := []string{}
	patterns := []string{"*.gguf", "*.GGUF"}
	for _, pattern := range patterns {
		files, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil {
			return nil, err
		}
		matches = append(matches, files...)
	}
	return matches, nil
}

// upsertArg atualiza o valor de uma flag (key) se ela existir, senão adiciona ao final.\
func upsertArg(args []string, key string, value string) []string {
	out := append([]string{}, args...)
	for i := 0; i < len(out)-1; i++ {
		if out[i] == key {
			out[i+1] = value
			return out
		}
	}
	return append(out, key, value)
}

// SetArg aplica uma flag no argv (Args) e persiste o config.
func (lsm *LlamaServerManager) SetArg(key string, value string) error {
	lsm.mu.Lock()
	lsm.Args = upsertArg(lsm.Args, key, value)
	lsm.mu.Unlock()
	return lsm.saveConfig()
}

// Start inicia o processo externo configurado em Executable/Args/WorkDir.\
//\
// Comportamento:\
//   - Se já estiver "running", retorna nil (idempotente).\
//   - Persiste o config antes de iniciar.\
//   - Captura stdout/stderr e adiciona ao buffer de logs.\
//   - Atualiza startedAt para permitir cálculo de uptime.\
//\
// Observação: o stop é via Kill (hard stop). Não há graceful shutdown no MVP.\
func (lsm *LlamaServerManager) Start() error {
	lsm.mu.Lock()
	defer lsm.mu.Unlock()

	if lsm.status == "running" {
		return nil
	}
	if lsm.Executable == "" {
		lsm.Executable = "llama-server"
	}

	err := lsm.saveConfig()
	if err != nil {
		log.Printf("Warning: failed to save config: %v", err)
	}

	lsm.cmd = exec.Command(lsm.Executable, lsm.Args...)
	if lsm.WorkDir != "" {
		lsm.cmd.Dir = lsm.WorkDir
	}

	stdout, _ := lsm.cmd.StdoutPipe()
	stderr, _ := lsm.cmd.StderrPipe()

	err = lsm.cmd.Start()
	if err == nil {
		go lsm.consumeLogs(stdout)
		go lsm.consumeLogs(stderr)
	}
	if err != nil {
		lsm.status = "error"
		return err
	}

	lsm.startedAt = time.Now()
	lsm.status = "running"
	go func() {
		_ = lsm.cmd.Wait()
		lsm.mu.Lock()
		lsm.status = "stopped"
		lsm.mu.Unlock()
	}()

	return nil
}

// Stop encerra o processo atual (se estiver rodando).\
//\
// No MVP, usa Process.Kill() (equivalente a um terminate forçado).\
func (lsm *LlamaServerManager) Stop() error {
	lsm.mu.Lock()
	defer lsm.mu.Unlock()
	if lsm.cmd != nil && lsm.status == "running" {
		err := lsm.cmd.Process.Kill()
		lsm.status = "stopped"
		return err
	}
	return nil
}

// Status retorna o status atual (thread-safe).\
func (lsm *LlamaServerManager) Status() string {
	lsm.mu.Lock()
	defer lsm.mu.Unlock()
	return lsm.status
}

// AddLog adiciona uma linha ao buffer circular de logs em memória.\
//\
// Limite atual: 500 linhas.\
func (lsm *LlamaServerManager) AddLog(line string) {
	if line == "" {
		return
	}
	lsm.logMu.Lock()
	defer lsm.logMu.Unlock()
	lsm.logs = append(lsm.logs, line)
	if len(lsm.logs) > 500 {
		lsm.logs = lsm.logs[len(lsm.logs)-500:]
	}
}

// GetLogs retorna uma cópia do buffer atual de logs.\
func (lsm *LlamaServerManager) GetLogs() []string {
	lsm.logMu.Lock()
	defer lsm.logMu.Unlock()
	out := make([]string, len(lsm.logs))
	copy(out, lsm.logs)
	return out
}

// StatsSnapshot é uma captura de métricas do sistema + estado do manager.
//
// A intenção é ser serializável facilmente para o endpoint /stats.
// Métricas do llama.cpp (tokens/s, requests etc.) não são coletadas neste MVP.
type StatsSnapshot struct {
	Status      string
	Executable  string
	WorkDir     string
	ModelPath   string
	ModelName   string
	Profile     string
	Device      string
	UptimeS     int64
	OS          string
	Arch        string
	Hostname    string
	Platform    string
	PlatformVer string
	KernelVer   string
	CPUPercent  float64
	CPUCores    int
	MemTotal    uint64
	MemAvail    uint64
	MemUsed     uint64
	MemUsedPct  float64
}

// StatsSnapshot monta e retorna a captura atual de métricas.
func (lsm *LlamaServerManager) StatsSnapshot() StatsSnapshot {
	v, _ := mem.VirtualMemory()
	c, _ := cpu.Percent(0, false)
	h, _ := host.Info()

	uptimeS := int64(0)
	if !lsm.startedAt.IsZero() && lsm.Status() == "running" {
		uptimeS = int64(time.Since(lsm.startedAt).Seconds())
	}

	cpuPct := float64(0)
	if len(c) > 0 {
		cpuPct = c[0]
	}

	modelPath := extractArgValue(lsm.Args, "--model")
	return StatsSnapshot{
		Status:      lsm.Status(),
		Executable:  lsm.Executable,
		WorkDir:     lsm.WorkDir,
		ModelPath:   modelPath,
		ModelName:   basenameOrEmpty(modelPath),
		Profile:     detectProfile(lsm.WorkDir),
		Device:      extractArgValue(lsm.Args, "--device"),
		UptimeS:     uptimeS,
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		Hostname:    h.Hostname,
		Platform:    h.Platform,
		PlatformVer: h.PlatformVersion,
		KernelVer:   h.KernelVersion,
		CPUPercent:  cpuPct,
		CPUCores:    runtime.NumCPU(),
		MemTotal:    v.Total,
		MemAvail:    v.Available,
		MemUsed:     v.Used,
		MemUsedPct:  v.UsedPercent,
	}
}

// Server expõe uma API HTTP simples em cima de um LlamaServerManager.
//
// Observação: os handlers são registrados no DefaultServeMux (net/http global).
// Se você precisar embutir esse server em uma aplicação maior, o ideal é migrar
// para um http.ServeMux próprio.
type Server struct {
	Manager  *LlamaServerManager
	Profiles []BackendProfile
}

// NewServer cria um Server com um manager novo e os perfis default.
func NewServer() *Server {
	return &Server{
		Manager:  NewLlamaServerManager(),
		Profiles: DefaultProfiles(),
	}
}

// Run registra os handlers e inicia o http.ListenAndServe.
func (s *Server) Run(addr string) {
	http.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		if exe := r.URL.Query().Get("exe"); exe != "" {
			s.Manager.Executable = exe
		}
		if wd := r.URL.Query().Get("workdir"); wd != "" {
			s.Manager.WorkDir = wd
		}
		if args := r.URL.Query().Get("args"); args != "" {
			s.Manager.Args = strings.Fields(args)
		}

		err := s.Manager.Start()
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":     s.Manager.Status(),
			"error":      errString(err),
			"executable": s.Manager.Executable,
			"args":       s.Manager.Args,
			"workdir":    s.Manager.WorkDir,
		})
	})

	http.HandleFunc("/stop", func(w http.ResponseWriter, r *http.Request) {
		err := s.Manager.Stop()
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": s.Manager.Status(),
			"error":  errString(err),
		})
	})

	http.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":     s.Manager.Status(),
			"executable": s.Manager.Executable,
			"args":       s.Manager.Args,
			"workdir":    s.Manager.WorkDir,
		})
	})

	http.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			changed := false
			if exe := r.URL.Query().Get("exe"); exe != "" && exe != s.Manager.Executable {
				s.Manager.Executable = exe
				changed = true
			}
			if wd := r.URL.Query().Get("workdir"); wd != "" && wd != s.Manager.WorkDir {
				s.Manager.WorkDir = wd
				changed = true
			}
			if args := r.URL.Query().Get("args"); args != "" && strings.Join(s.Manager.Args, " ") != args {
				s.Manager.Args = strings.Fields(args)
				changed = true
			}
			if model := r.URL.Query().Get("model"); model != "" {
				s.Manager.Args = upsertArg(s.Manager.Args, "--model", model)
				changed = true
			}
			if device := r.URL.Query().Get("device"); device != "" {
				s.Manager.Args = upsertArg(s.Manager.Args, "--device", device)
				changed = true
			}
			if changed {
				err := s.Manager.saveConfig()
				if err != nil {
					log.Printf("Failed to save config: %v", err)
				}
			}
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"executable": s.Manager.Executable,
			"args":       s.Manager.Args,
			"workdir":    s.Manager.WorkDir,
			"modelPath":  extractArgValue(s.Manager.Args, "--model"),
			"profile":    detectProfile(s.Manager.WorkDir),
			"device":     extractArgValue(s.Manager.Args, "--device"),
		})
	})

	http.HandleFunc("/profiles", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"profiles": s.Profiles,
		})
	})

	http.HandleFunc("/profile/select", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": "missing name",
			})
			return
		}

		var selected *BackendProfile
		for i := range s.Profiles {
			if s.Profiles[i].Name == name {
				selected = &s.Profiles[i]
				break
			}
		}
		if selected == nil {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": "profile not found",
			})
			return
		}

		s.Manager.Executable = selected.Executable
		s.Manager.WorkDir = selected.WorkDir
		s.Manager.Args = append([]string{}, selected.DefaultArgs...)
		_ = s.Manager.saveConfig()

		json.NewEncoder(w).Encode(map[string]interface{}{
			"selected": selected,
			"config": map[string]interface{}{
				"executable": s.Manager.Executable,
				"workdir":    s.Manager.WorkDir,
				"args":       s.Manager.Args,
			},
		})
	})

	http.HandleFunc("/models", func(w http.ResponseWriter, r *http.Request) {
		root := "models"
		if wd := r.URL.Query().Get("dir"); wd != "" {
			root = wd
		} else if s.Manager.WorkDir != "" {
			if s.Manager.WorkDir == "." || s.Manager.WorkDir == "" {
				root = "models"
			} else {
				root = filepath.Join(s.Manager.WorkDir, "models")
			}
		}

		matches := []string{}
		patterns := []string{"*.gguf", "*.GGUF"}
		for _, pattern := range patterns {
			files, _ := filepath.Glob(filepath.Join(root, pattern))
			matches = append(matches, files...)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"directory": root,
			"models":    matches,
		})
	})

	http.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		snap := s.Manager.StatsSnapshot()

		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    snap.Status,
			"uptime_s":  snap.UptimeS,
			"modelPath": snap.ModelPath,
			"modelName": snap.ModelName,
			"profile":   snap.Profile,
			"device":    snap.Device,

			"system": map[string]interface{}{
				"os":          snap.OS,
				"arch":        snap.Arch,
				"hostname":    snap.Hostname,
				"platform":    snap.Platform,
				"platformVer": snap.PlatformVer,
				"kernelVer":   snap.KernelVer,
			},

			"cpu": map[string]interface{}{
				"percent_total": snap.CPUPercent,
				"cores_logical": snap.CPUCores,
			},

			"memory": map[string]interface{}{
				"total":         snap.MemTotal,
				"total_human":   formatBytes(snap.MemTotal),
				"available":     snap.MemAvail,
				"available_human": formatBytes(snap.MemAvail),
				"used":          snap.MemUsed,
				"used_human":    formatBytes(snap.MemUsed),
				"usedPercent":   snap.MemUsedPct,
			},

			"llama": map[string]interface{}{
				"tokens_per_s":  0,
				"requests":      0,
				"clock_mhz":     0,
				"temperature_c": nil,
			},
		})
	})

	http.HandleFunc("/logs", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"logs": s.Manager.GetLogs(),
		})
	})

	log.Printf("Llama backend server listening at %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// errString serializa um error para JSON de forma simples.
func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
