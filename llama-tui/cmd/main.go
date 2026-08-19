package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"llama-tui/internal/backend"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Este arquivo implementa o entrypoint do binário e a UI TUI (Bubble Tea).
//
// Modos de execução:
//   - TUI (padrão): UI local para start/stop/config do backend.
//   - Server (--server): expõe uma API HTTP para automação.
//
// A TUI conversa diretamente com backend.LlamaServerManager (mesmo processo)
// e persiste a configuração em `llama-tui/config.json`.

var (
	docStyle    = lipgloss.NewStyle().Margin(1, 2)
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#8BE9FD"))
	panelStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#7D56F4")).Padding(1, 2)
	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#50FA7B"))
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFB86C"))
	statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#BD93F9"))
)

// model é o estado da aplicação Bubble Tea (TUI).
//
// Ele armazena o cursor do menu, painéis toggláveis (config/models/profiles/etc)
// e uma referência ao backend.LlamaServerManager que controla o processo externo.
type model struct {
	cursor  int
	choices []string

	manager *backend.LlamaServerManager
	status  string
	message string

	// config view
	showConfig bool

	// models
	modelCursor int
	models      []string
	showModels  bool

	// profiles
	profileCursor int
	profiles      []backend.BackendProfile
	showProfiles  bool

	// device
	deviceCursor int
	devices      []string
	showDevices  bool

	// stats/logs
	showStats bool
	showLogs  bool
	statsText string
	logsText  string
}

// initialModel cria o estado inicial da TUI.\n//\n// Ele monta as escolhas do menu e pré-carrega:\n//   - lista de modelos detectados em `llama-tui/models`\n//   - perfis default (cpu/openvino)\n//   - lista simples de devices (CPU/GPU/NPU)\nfunc initialModel() model {
	manager := backend.NewLlamaServerManager()
	models, _ := manager.ListModels()
	profiles := backend.DefaultProfiles()
	devices := []string{"CPU", "GPU", "NPU"}
	return model{
		choices: []string{
			"Start llama-server",
			"Stop llama-server",
			"Show status",
			"Toggle config view",
			"Toggle models",
			"Toggle profiles",
			"Toggle devices",
			"Toggle stats",
			"Toggle logs",
			"Exit",
		},
		manager:  manager,
		status:   manager.Status(),
		models:   models,
		profiles: profiles,
		devices:  devices,
		message:  "Pronto para controlar o backend.",
	}
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return tickCmd()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		if m.showStats {
			m.statsText = buildStatsText(m.manager)
		}
		if m.showLogs {
			m.logsText = buildLogsText(m.manager)
		}
		return m, tickCmd()
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter":
			switch m.cursor {
			case 0:
				if err := m.manager.Start(); err != nil {
					m.message = "Erro ao iniciar llama-server: " + err.Error()
				} else {
					m.message = "llama-server iniciado."
				}
				m.status = m.manager.Status()
			case 1:
				if err := m.manager.Stop(); err != nil {
					m.message = "Erro ao parar llama-server: " + err.Error()
				} else {
					m.message = "llama-server parado."
				}
				m.status = m.manager.Status()
			case 2:
				m.status = m.manager.Status()
				m.message = "Status atualizado."
			case 3:
				m.showConfig = !m.showConfig
				if m.showConfig {
					m.message = "Config view ativada."
				} else {
					m.message = "Config view desativada."
				}
			case 4:
				m.showModels = !m.showModels
				m.models, _ = m.manager.ListModels()
				if m.showModels {
					m.message = "Lista de modelos aberta. Use ↑/↓ e Enter para selecionar."
				} else {
					m.message = "Lista de modelos fechada."
				}
			case 5:
				m.showProfiles = !m.showProfiles
				if m.showProfiles {
					m.message = "Lista de perfis aberta. Use ↑/↓ e Enter para selecionar."
				} else {
					m.message = "Lista de perfis fechada."
				}
			case 6:
				m.showDevices = !m.showDevices
				if m.showDevices {
					m.message = "Lista de devices aberta. Use ↑/↓ e Enter para selecionar."
				} else {
					m.message = "Lista de devices fechada."
				}
			case 7:
				m.showStats = !m.showStats
				if m.showStats {
					m.statsText = buildStatsText(m.manager)
					m.message = "Painel de stats ativado."
				} else {
					m.message = "Painel de stats desativado."
				}
			case 8:
				m.showLogs = !m.showLogs
				if m.showLogs {
					m.logsText = buildLogsText(m.manager)
					m.message = "Painel de logs ativado."
				} else {
					m.message = "Painel de logs desativado."
				}
			case 9:
				return m, tea.Quit
			}
		}

		// Navegação e seleção na lista de modelos quando estiver aberta
		if m.showModels {
			switch msg.String() {
			case "up", "k":
				if m.modelCursor > 0 {
					m.modelCursor--
				}
			case "down", "j":
				if m.modelCursor < len(m.models)-1 {
					m.modelCursor++
				}
			case "enter":
				if len(m.models) > 0 {
					selected := m.models[m.modelCursor]
					_ = m.manager.SetArg("--model", selected)
					m.message = "Modelo selecionado e salvo: " + selected
				}
			}
		}

		if m.showProfiles {
			switch msg.String() {
			case "up", "k":
				if m.profileCursor > 0 {
					m.profileCursor--
				}
			case "down", "j":
				if m.profileCursor < len(m.profiles)-1 {
					m.profileCursor++
				}
			case "enter":
				if len(m.profiles) > 0 {
					selected := m.profiles[m.profileCursor]
					m.manager.Executable = selected.Executable
					m.manager.WorkDir = selected.WorkDir
					m.manager.Args = append([]string{}, selected.DefaultArgs...)
					_ = m.manager.SetArg("--host", "127.0.0.1")
					_ = m.manager.SetArg("--port", "8081")
					m.message = "Profile selecionado: " + selected.Name
				}
			}
		}

		if m.showDevices {
			switch msg.String() {
			case "up", "k":
				if m.deviceCursor > 0 {
					m.deviceCursor--
				}
			case "down", "j":
				if m.deviceCursor < len(m.devices)-1 {
					m.deviceCursor++
				}
			case "enter":
				if len(m.devices) > 0 {
					selected := m.devices[m.deviceCursor]
					_ = m.manager.SetArg("--device", selected)
					m.message = "Device selecionado e salvo: " + selected
				}
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	avatar := titleStyle.Render("◉ llama-tui") + "\n" +
		statusStyle.Render("avatar: local operator") + "\n" +
		statusStyle.Render("backend: "+m.status)

	menu := ""
	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		menu += fmt.Sprintf("%s %s\n", cursor, choice)
	}

	messageStyle := okStyle
	if m.status == "error" {
		messageStyle = warnStyle
	}

	configPanel := ""
	if m.showConfig {
		cfg := fmt.Sprintf(
			"Executable: %s\nWorkDir: %s\nArgs: %s\n",
			m.manager.Executable,
			m.manager.WorkDir,
			strings.Join(m.manager.Args, " "),
		)
		configPanel = "\n" + panelStyle.Render(titleStyle.Render("Config (persistida em llama-tui/config.json)")+"\n\n"+cfg)
	}

	modelsPanel := ""
	if m.showModels {
		list := ""
		if len(m.models) == 0 {
			list = "(nenhum modelo encontrado em llama-tui/models)"
		} else {
			for i, mm := range m.models {
				prefix := "  "
				if i == m.modelCursor {
					prefix = "> "
				}
				list += prefix + mm + "\n"
			}
		}
		modelsPanel = "\n" + panelStyle.Render(titleStyle.Render("Models (llama-tui/models)")+"\n\n"+list)
	}

	profilesPanel := ""
	if m.showProfiles {
		list := ""
		for i, pp := range m.profiles {
			prefix := "  "
			if i == m.profileCursor {
				prefix = "> "
			}
			list += prefix + pp.Name + " | exe=" + pp.Executable + " | workdir=" + pp.WorkDir + "\n"
		}
		profilesPanel = "\n" + panelStyle.Render(titleStyle.Render("Profiles")+"\n\n"+list)
	}

	devicesPanel := ""
	if m.showDevices {
		list := ""
		for i, dd := range m.devices {
			prefix := "  "
			if i == m.deviceCursor {
				prefix = "> "
			}
			list += prefix + dd + "\n"
		}
		devicesPanel = "\n" + panelStyle.Render(titleStyle.Render("Devices")+"\n\n"+list)
	}

	statsPanel := ""
	if m.showStats {
		statsPanel = "\n" + panelStyle.Render(titleStyle.Render("Stats")+"\n\n"+m.statsText)
	}

	logsPanel := ""
	if m.showLogs {
		logsPanel = "\n" + panelStyle.Render(titleStyle.Render("Logs")+"\n\n"+m.logsText)
	}

	content := panelStyle.Render(
		avatar + "\n\n" +
			titleStyle.Render("Controle do llama.cpp") + "\n\n" +
			menu + "\n" +
			messageStyle.Render(m.message) + "\n",
	)

	return "\n" + docStyle.Render(content) + configPanel + modelsPanel + profilesPanel + devicesPanel + statsPanel + logsPanel + "\nUse ↑/↓, Enter e q para sair.\n"
}

func buildStatsText(manager *backend.LlamaServerManager) string {
	return fmt.Sprintf(
		"Status: %s\nExecutable: %s\nWorkDir: %s\nArgs: %s\nAtualização: %s",
		manager.Status(),
		manager.Executable,
		manager.WorkDir,
		strings.Join(manager.Args, " "),
		time.Now().Format("15:04:05"),
	)
}

func buildLogsText(manager *backend.LlamaServerManager) string {
	logs := manager.GetLogs()
	if len(logs) == 0 {
		return "(sem logs ainda)"
	}
	if len(logs) > 20 {
		logs = logs[len(logs)-20:]
	}
	return strings.Join(logs, "\n")
}

func main() {
	params := os.Args[1:]
	serverAddr := "localhost:8080"
	isServerMode := false

	for _, param := range params {
		if param == "--server" {
			isServerMode = true
		}
	}

	if isServerMode {
		server := backend.NewServer()
		fmt.Println("Iniciando servidor LlamaTUI em modo servidor...")
		server.Run(serverAddr)
		return
	}

	p := tea.NewProgram(initialModel())
	if err := p.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Erro: %v\n", err)
		os.Exit(1)
	}
}
