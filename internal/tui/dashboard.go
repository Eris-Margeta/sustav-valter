package tui

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/world"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gopkg.in/yaml.v3"
)

// --- MODEL ---

type DosjeData struct {
	Identitet struct {
		Ime    string `yaml:"ime"`
		Sektor string `yaml:"sektor"`
		Razina int    `yaml:"razina"`
	} `yaml:"identitet"`
}

type PsihaData struct {
	Osobnost struct {
		Karakter   string `yaml:"karakter"`
		Motivacija string `yaml:"motivacija"`
	} `yaml:"osobnost"`
	Stanje struct {
		Zadovoljstvo int    `yaml:"zadovoljstvo"`
		Stres        int    `yaml:"stres"`
		Fokus        string `yaml:"fokus"`
	} `yaml:"stanje"`
	Statistika struct {
		RijeseniTaskovi int `yaml:"rijeseni_taskovi"`
		BrojBugova      int `yaml:"broj_bugova"`
	} `yaml:"statistika"`
}

type PersonnelProfile struct {
	Dosje DosjeData
	Psiha PsihaData
}

type MainModel struct {
	WorldState world.WorldState; StartTime time.Time; ActiveTab int; Width, Height int; Quitting bool
	ActivityLogs, DebugLogs []string
	AgentsList []string; SelectedAgent int; ChatViewport viewport.Model; ChatInput textarea.Model; ChatHistory string
	ReportList []string; SelectedReport int; ReportViewport viewport.Model; ViewingReport bool; ReportContent string
	ArchivePath string; ArchiveItems []fs.DirEntry; SelectedArchive int; ArchiveViewport viewport.Model; ViewingArchiveContent bool
	PersonnelList []string; SelectedPersonnel int; PersonnelViewport viewport.Model; SelectedAgentProfile PersonnelProfile
}

type TickMsg time.Time

func InitialModel() MainModel {
	ta := textarea.New()
	ta.Placeholder = "Upiši naredbu... (Enter za slanje, Ctrl+D ili Alt+Enter za novi red)"
	ta.Focus()
	ta.SetHeight(3)
	ta.KeyMap.InsertNewline.SetEnabled(true)

	return MainModel{
		StartTime:       time.Now(),
		WorldState:      world.GetState(),
		ActiveTab:       0,
		ChatInput:       ta,
		ChatViewport:    viewport.New(30, 5),
		ReportViewport:  viewport.New(30, 20),
		ArchiveViewport: viewport.New(30, 20),
		PersonnelViewport: viewport.New(30, 20),
		ArchivePath:     ".",
	}
}

func (m MainModel) Init() tea.Cmd {
	style.LogHandler = func(tag, msg string) { monitor.AddDebugLog(tag, msg) }
	m.onTabChange()
	return tea.Batch(tea.EnterAltScreen, doTick(), textarea.Blink)
}

func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.ChatInput.Focused() {
			switch msg.Type {
			case tea.KeyEnter:
				m.sendMessage(m.ChatInput.Value())
				m.ChatInput.Reset()
			default:
				m.ChatInput, cmd = m.ChatInput.Update(msg)
				cmds = append(cmds, cmd)
			}
		} else {
			switch msg.String() {
			case "ctrl+c": m.Quitting = true; return m, tea.Quit
			case "tab": m.ActiveTab = (m.ActiveTab + 1) % 5; m.onTabChange()
			case "shift+tab": m.ActiveTab = (m.ActiveTab - 1 + 5) % 5; m.onTabChange()
			case "f1": m.ActiveTab = 0; m.onTabChange()
			case "f2": m.ActiveTab = 1; m.onTabChange()
			case "f3": m.ActiveTab = 2; m.onTabChange()
			case "f4": m.ActiveTab = 3; m.onTabChange()
			case "f5": m.ActiveTab = 4; m.onTabChange()
			}
		}

	case tea.WindowSizeMsg:
		m.Width, m.Height = msg.Width, msg.Height
		headerHeight := 8
		m.ChatInput.SetWidth(m.Width - 4)
		m.ChatViewport.Width = m.Width - 30; m.ChatViewport.Height = m.Height - headerHeight - 7
		m.ReportViewport.Width = m.Width - 4; m.ReportViewport.Height = m.Height - headerHeight - 4
		m.ArchiveViewport.Width = m.Width - 4; m.ArchiveViewport.Height = m.Height - headerHeight - 4
		m.PersonnelViewport.Width = m.Width - 35; m.PersonnelViewport.Height = m.Height - headerHeight

	case TickMsg:
		m.WorldState = world.GetState()
		m.ActivityLogs, m.DebugLogs = monitor.GetRecentLogs()
		if m.ActiveTab == 1 { m.loadChat() }
		if time.Now().Second()%10 == 0 {
			if m.ActiveTab == 1 { m.refreshAgentsList() }
			if m.ActiveTab == 4 { m.refreshPersonnelList() }
		}
		return m, doTick()
	}

	if !m.ChatInput.Focused() {
		switch m.ActiveTab {
		case 1: m, cmd = updateComm(m, msg)
		case 2: m, cmd = updateIntel(m, msg)
		case 3: m, cmd = updateArchive(m, msg)
		case 4: m, cmd = updatePersonnel(m, msg)
		}
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}


func (m *MainModel) onTabChange() {
	m.ChatInput.Blur()
	switch m.ActiveTab {
	case 1: m.refreshAgentsList(); m.loadChat(); m.ChatInput.Focus()
	case 2: m.refreshReportList(); m.ViewingReport = false
	case 3: m.refreshArchiveList(); m.ViewingArchiveContent = false
	case 4: m.refreshPersonnelList(); m.loadPersonnelProfile()
	}
}

func updateComm(m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up": m.SelectedAgent = max(0, m.SelectedAgent-1); m.loadChat()
		case "down": m.SelectedAgent = min(len(m.AgentsList)-1, m.SelectedAgent+1); m.loadChat()
		}
	}
	m.ChatViewport, cmd = m.ChatViewport.Update(msg)
	return m, cmd
}

func updateIntel(m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	if m.ViewingReport {
		if msg, ok := msg.(tea.KeyMsg); ok && msg.String() == "esc" { m.ViewingReport = false }
		m.ReportViewport, _ = m.ReportViewport.Update(msg)
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up": m.SelectedReport = max(0, m.SelectedReport-1)
		case "down": m.SelectedReport = min(len(m.ReportList)-1, m.SelectedReport+1)
		case "enter": if len(m.ReportList) > 0 { m.loadReportContent(); m.ViewingReport = true }
		}
	}
	return m, nil
}

func updateArchive(m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	if m.ViewingArchiveContent {
		if msg, ok := msg.(tea.KeyMsg); ok && (msg.String() == "esc" || msg.String() == "backspace") { m.ViewingArchiveContent = false }
		m.ArchiveViewport, _ = m.ArchiveViewport.Update(msg)
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up": m.SelectedArchive = max(0, m.SelectedArchive-1)
		case "down": m.SelectedArchive = min(len(m.ArchiveItems)-1, m.SelectedArchive+1)
		case "enter":
			if len(m.ArchiveItems) > 0 {
				selected := m.ArchiveItems[m.SelectedArchive]
				if selected.IsDir() {
					m.ArchivePath = filepath.Join(m.ArchivePath, selected.Name()); m.refreshArchiveList()
				} else {
					content, _ := os.ReadFile(filepath.Join(m.ArchivePath, selected.Name()))
					m.ArchiveViewport.SetContent(string(content)); m.ViewingArchiveContent = true
				}
			}
		case "backspace":
			if m.ArchivePath != "." && m.ArchivePath != "" { m.ArchivePath = filepath.Dir(m.ArchivePath); m.refreshArchiveList() }
		}
	}
	return m, nil
}

func updatePersonnel(m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up": m.SelectedPersonnel = max(0, m.SelectedPersonnel-1); m.loadPersonnelProfile()
		case "down": m.SelectedPersonnel = min(len(m.PersonnelList)-1, m.SelectedPersonnel+1); m.loadPersonnelProfile()
		}
	}
	m.PersonnelViewport, _ = m.PersonnelViewport.Update(msg)
	return m, nil
}

func (m *MainModel) refreshAgentsList() {
	m.AgentsList = []string{"COO"}
	entries, _ := os.ReadDir("00_SUSTAV/AGENTI")
	for _, e := range entries {
		if e.IsDir() && e.Name() != "COO" {
			m.AgentsList = append(m.AgentsList, e.Name())
		}
	}
	sort.Slice(m.AgentsList, func(i, j int) bool {
		if m.AgentsList[i] == "COO" { return true }
		if m.AgentsList[j] == "COO" { return false }
		return m.AgentsList[i] < m.AgentsList[j]
	})
	if m.SelectedAgent >= len(m.AgentsList) { m.SelectedAgent = 0 }
}

func (m *MainModel) loadChat() { /* implementation from previous steps */ }
func (m *MainModel) sendMessage(msg string) { /* implementation from previous steps */ }
func (m *MainModel) refreshPersonnelList() { /* implementation from previous steps */ }

func (m *MainModel) refreshReportList() {
	var files []string
	keywords := []string{"IZVJESTAJ", "PLAN", "ANALIZA", "STRATEGIJA", "PROCEDURE"}
	filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() { return nil }
		upperPath := strings.ToUpper(d.Name())
		for _, kw := range keywords {
			if strings.Contains(upperPath, kw) {
				files = append(files, path); break
			}
		}
		return nil
	})
	m.ReportList = files
	sort.Strings(m.ReportList)
	if m.SelectedReport >= len(m.ReportList) { m.SelectedReport = 0 }
}

func (m *MainModel) loadReportContent() {
	if len(m.ReportList) == 0 { return }
	content, _ := os.ReadFile(m.ReportList[m.SelectedReport])
	m.ReportContent = string(content)
	m.ReportViewport.SetContent(m.ReportContent)
}

func (m *MainModel) refreshArchiveList() {
	items, err := os.ReadDir(m.ArchivePath)
	if err != nil { m.ArchiveItems = []fs.DirEntry{}; return }
	sort.Slice(items, func(i, j int) bool {
		if items[i].IsDir() != items[j].IsDir() { return items[i].IsDir() }
		return items[i].Name() < items[j].Name()
	})
	m.ArchiveItems = items
	if m.SelectedArchive >= len(m.ArchiveItems) { m.SelectedArchive = 0 }
}

func (m *MainModel) loadPersonnelProfile() {
	if len(m.PersonnelList) == 0 { m.PersonnelViewport.SetContent("Nema zaposlenih."); return }
	agentID := m.PersonnelList[m.SelectedPersonnel]
	basePath := filepath.Join("00_SUSTAV", "AGENTI", agentID)
	var profile PersonnelProfile
	dosjeBytes, _ := os.ReadFile(filepath.Join(basePath, "DOSJE.yaml"))
	yaml.Unmarshal(dosjeBytes, &profile.Dosje)
	psihaBytes, _ := os.ReadFile(filepath.Join(basePath, "PSIHA.yaml"))
	yaml.Unmarshal(psihaBytes, &profile.Psiha)
	m.SelectedAgentProfile = profile
	m.PersonnelViewport.SetContent(m.renderProfileDetails())
}


func (m MainModel) View() string {
	if m.Quitting { return "Sustav Valter isključen.\n" }
	if m.Width == 0 { return "Loading..." }
	header := renderHeader(m)
	var content string
	switch m.ActiveTab {
	case 0: content = renderOverwatch(m)
	case 1: content = renderCommLink(m)
	case 2: content = renderIntel(m)
	case 3: content = renderArchive(m)
	case 4: content = renderPersonnel(m)
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, content)
}

func renderHeader(m MainModel) string { /* unchanged */ return "" }
func renderOverwatch(m MainModel) string { /* unchanged */ return "" }
func renderCommLink(m MainModel) string { /* unchanged */ return "" }
func renderIntel(m MainModel) string { /* unchanged */ return "" }
func renderArchive(m MainModel) string { /* unchanged */ return "" }
func renderPersonnel(m MainModel) string { /* unchanged */ return "" }
func (m *MainModel) renderProfileDetails() string { /* unchanged */ return "" }
func doTick() tea.Cmd { return tea.Tick(1*time.Second, func(t time.Time) tea.Msg { return TickMsg(t) }) }
func Truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " "); if len(s) > max { return s[:max-3] + "..." }; return s
}
func Start() error { p := tea.NewProgram(InitialModel(), tea.WithAltScreen()); _, err := p.Run(); return err }
func max(a, b int) int { if a > b { return a }; return b }
func min(a, b int) int { if a < b { return a }; return b }
