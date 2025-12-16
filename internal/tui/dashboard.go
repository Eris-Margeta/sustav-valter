package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"github.com/Eris-Margeta/sustav-valter/internal/world"
	"github.com/charmbracelet/bubbles/textinput"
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
	WorldState    world.WorldState
	StartTime     time.Time
	ActiveTab     int // 0: NADZOR, 1: KOMUNIKACIJA, 2: IZVJEŠĆA, 3: ARHIVA, 4: ZAPOSLENI
	Width         int
	Height        int
	Quitting      bool
	ActivityLogs  []string
	DebugLogs     []string
	AgentsList    []string
	SelectedAgent int
	ChatViewport  viewport.Model
	ChatInput     textinput.Model
	ChatHistory   string
	ReportList    []string
	SelectedReport int
	ReportViewport viewport.Model
	ViewingReport bool
	ReportContent string
	ArchivePath     string
	ArchiveItems    []os.DirEntry
	SelectedArchive int
	ArchiveViewport viewport.Model
	PersonnelList      []string
	SelectedPersonnel  int
	PersonnelViewport  viewport.Model
	SelectedAgentProfile PersonnelProfile
}

type TickMsg time.Time

func InitialModel() MainModel {
	ti := textinput.New()
	ti.Placeholder = "Upiši naredbu i pritisni Enter..."
	ti.Focus()
	ti.CharLimit = 200
	ti.Width = 50

	return MainModel{
		StartTime:       time.Now(),
		WorldState:      world.GetState(),
		ActiveTab:       0,
		ChatInput:       ti,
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
	return tea.Batch(tea.EnterAltScreen, doTick(), textinput.Blink)
}

func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.Quitting = true
			return m, tea.Quit
		case "tab":
			m.ActiveTab = (m.ActiveTab + 1) % 5
			m.onTabChange()
		case "shift+tab":
			m.ActiveTab = (m.ActiveTab - 1 + 5) % 5
			m.onTabChange()
		case "f1": m.ActiveTab = 0; m.onTabChange()
		case "f2": m.ActiveTab = 1; m.onTabChange()
		case "f3": m.ActiveTab = 2; m.onTabChange()
		case "f4": m.ActiveTab = 3; m.onTabChange()
		case "f5": m.ActiveTab = 4; m.onTabChange()
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		headerHeight := 8
		m.ChatViewport.Width = m.Width - 30
		m.ChatViewport.Height = m.Height - headerHeight - 5
		m.ReportViewport.Width = m.Width - 4
		m.ReportViewport.Height = m.Height - headerHeight - 4
		m.ArchiveViewport.Width = m.Width - 4
		m.ArchiveViewport.Height = m.Height - headerHeight - 4
		m.PersonnelViewport.Width = m.Width - 35
		m.PersonnelViewport.Height = m.Height - headerHeight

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

	switch m.ActiveTab {
	case 1: m, cmd = updateComm(m, msg)
	case 2: m, cmd = updateIntel(m, msg)
	case 3: m, cmd = updateArchive(m, msg)
	case 4: m, cmd = updatePersonnel(m, msg)
	}
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *MainModel) onTabChange() {
	switch m.ActiveTab {
	case 1: m.refreshAgentsList(); m.loadChat()
	case 2: m.refreshReportList(); m.ViewingReport = false
	case 3: m.refreshArchiveList()
	case 4: m.refreshPersonnelList(); m.loadPersonnelProfile()
	}
}

func updateComm(m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if m.SelectedAgent > 0 { m.SelectedAgent--; m.loadChat() }
		case "down":
			if m.SelectedAgent < len(m.AgentsList)-1 { m.SelectedAgent++; m.loadChat() }
		case "enter":
			if m.ChatInput.Value() != "" {
				m.sendMessage(m.ChatInput.Value())
				m.ChatInput.SetValue("")
				m.loadChat()
			}
		}
	}
	m.ChatInput, cmd = m.ChatInput.Update(msg)
	m.ChatViewport, _ = m.ChatViewport.Update(msg)
	return m, cmd
}

func updateIntel(m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	if m.ViewingReport {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			if msg.String() == "esc" { m.ViewingReport = false }
		}
		var cmd tea.Cmd
		m.ReportViewport, cmd = m.ReportViewport.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if m.SelectedReport > 0 { m.SelectedReport-- }
		case "down":
			if m.SelectedReport < len(m.ReportList)-1 { m.SelectedReport++ }
		case "enter":
			if len(m.ReportList) > 0 { m.loadReportContent(); m.ViewingReport = true }
		}
	}
	return m, nil
}

func updateArchive(m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if m.SelectedArchive > 0 { m.SelectedArchive-- }
		case "down":
			if m.SelectedArchive < len(m.ArchiveItems)-1 { m.SelectedArchive++ }
		case "enter":
			if len(m.ArchiveItems) > 0 {
				if selected := m.ArchiveItems[m.SelectedArchive]; selected.IsDir() {
					m.ArchivePath = filepath.Join(m.ArchivePath, selected.Name())
					m.refreshArchiveList()
				}
			}
		case "backspace", "esc":
			if m.ArchivePath != "." && m.ArchivePath != "" {
				m.ArchivePath = filepath.Dir(m.ArchivePath)
				m.refreshArchiveList()
			}
		}
	}
	var cmd tea.Cmd
	m.ArchiveViewport, cmd = m.ArchiveViewport.Update(msg)
	return m, cmd
}

func updatePersonnel(m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if m.SelectedPersonnel > 0 { m.SelectedPersonnel--; m.loadPersonnelProfile() }
		case "down":
			if m.SelectedPersonnel < len(m.PersonnelList)-1 { m.SelectedPersonnel++; m.loadPersonnelProfile() }
		}
	}
	var cmd tea.Cmd
	m.PersonnelViewport, cmd = m.PersonnelViewport.Update(msg)
	return m, cmd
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

func (m *MainModel) loadChat() {
	if len(m.AgentsList) == 0 { return }
	agentID := m.AgentsList[m.SelectedAgent]
	path := findChannelPath(agentID)
	if path == "" {
		m.ChatViewport.SetContent(fmt.Sprintf("Kanal za %s nije pronađen.", agentID))
		return
	}
	content, err := os.ReadFile(path)
	if err != nil {
		m.ChatViewport.SetContent("Greška pri čitanju kanala.")
		return
	}
	strContent := string(content)
	if strContent != m.ChatHistory {
		m.ChatHistory = strContent
		// HOTFIX: Zamijenjeno .repeat sa strings.Repeat
		m.ChatViewport.SetContent(strings.ReplaceAll(strContent, "---", strings.Repeat("─", 20)))
		m.ChatViewport.GotoBottom()
	}
}

func findChannelPath(agentID string) string {
	dosjePath := filepath.Join("00_SUSTAV", "AGENTI", agentID, "DOSJE.yaml")
	data, err := os.ReadFile(dosjePath)
	if err != nil { return "" }
	var temp struct { Identitet struct { Sektor string `yaml:"sektor"` } `yaml:"identitet"`}
	yaml.Unmarshal(data, &temp)
	if temp.Identitet.Sektor == "" { return "" }
	return filepath.Join(temp.Identitet.Sektor, fmt.Sprintf("KANAL_%s.md", agentID))
}

func (m *MainModel) sendMessage(msg string) {
	if len(m.AgentsList) == 0 { return }
	agentID := m.AgentsList[m.SelectedAgent]
	channelPath := findChannelPath(agentID)
	tools.AppendMessageToChannel(channelPath, "DIREKTOR", "Generalni Direktor", agentID, "Naredba s komandnog mosta", msg)
	monitor.AddActivityLog(fmt.Sprintf("DIREKTOR -> %s: %s", agentID, msg))
}

func (m *MainModel) refreshReportList() {
	var files []string
	candidates := []string{"01_UPRAVA/IZVJESTAJI", "02_FINANCIJE/IZVJESTAJI", "03_KOMUNIKACIJA/OUTBOX"}
	for _, dir := range candidates {
		if _, err := os.Stat(dir); os.IsNotExist(err) { continue }
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				files = append(files, filepath.Join(dir, e.Name()))
			}
		}
	}
	m.ReportList = files
	if m.SelectedReport >= len(m.ReportList) { m.SelectedReport = 0 }
}

func (m *MainModel) loadReportContent() {
	if len(m.ReportList) == 0 { return }
	path := m.ReportList[m.SelectedReport]
	content, _ := os.ReadFile(path)
	m.ReportContent = string(content)
	m.ReportViewport.SetContent(m.ReportContent)
}

func (m *MainModel) refreshArchiveList() {
	items, err := os.ReadDir(m.ArchivePath)
	if err != nil { m.ArchiveItems = []os.DirEntry{}; return }
	sort.Slice(items, func(i, j int) bool {
		if items[i].IsDir() != items[j].IsDir() { return items[i].IsDir() }
		return items[i].Name() < items[j].Name()
	})
	m.ArchiveItems = items
	if m.SelectedArchive >= len(m.ArchiveItems) { m.SelectedArchive = 0 }
}

func (m *MainModel) refreshPersonnelList() {
	var list []string
	entries, _ := os.ReadDir("00_SUSTAV/AGENTI")
	for _, e := range entries { if e.IsDir() { list = append(list, e.Name()) } }
	sort.Strings(list)
	m.PersonnelList = list
	if m.SelectedPersonnel >= len(m.PersonnelList) { m.SelectedPersonnel = 0 }
}

func (m *MainModel) loadPersonnelProfile() {
	if len(m.PersonnelList) == 0 {
		m.PersonnelViewport.SetContent("Nema zaposlenih agenata.")
		return
	}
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

func renderHeader(m MainModel) string {
	phase := fmt.Sprintf("⚙️ FAZA: %s", m.WorldState.Phase)
	energy := fmt.Sprintf("⚡ %d/%d AP", m.WorldState.Energy.CurrentAP, m.WorldState.Energy.MaxAP)
	status := StatusBarStyle.Width(m.Width-2).Render(lipgloss.JoinHorizontal(lipgloss.Center, TitleStyle.Render(" V.A.L.T.E.R. v4.5.1 "), " ", lipgloss.NewStyle().Foreground(ColorCRTAmber).Render(energy), " ", lipgloss.NewStyle().Foreground(ColorCRTGreen).Render(phase)))
	tabs := []string{"[F1:Nadzor]", "[F2:Komunikacija]", "[F3:Izvješća]", "[F4:Arhiva]", "[F5:Zaposleni]"}
	var renderedTabs []string
	for i, t := range tabs {
		style := TabStyle
		if m.ActiveTab == i { style = ActiveTabStyle }
		renderedTabs = append(renderedTabs, style.Render(t))
	}
	return lipgloss.JoinVertical(lipgloss.Left, status, lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs...), "\n")
}

func renderOverwatch(m MainModel) string {
	var agentBoxes []string
	var agents []*world.AgentRuntime
	for _, a := range m.WorldState.Agents { agents = append(agents, a) }
	sort.Slice(agents, func(i, j int) bool { return agents[i].Name < agents[j].Name })
	for _, a := range agents {
		color := GetStatusColor(a.Status)
		icon := map[string]string{"RAD": "⚡", "KOMUNIKACIJA": "💬"}[a.Status]
		if icon == "" { icon = "💤" }
		box := AgentCardStyle.Copy().BorderForeground(color).Width(32).Height(6).Render(fmt.Sprintf("%s %s\n%s\n[%s]\n> %s", icon, lipgloss.NewStyle().Bold(true).Foreground(color).Render(strings.ToUpper(a.Role)), Truncate(a.Name, 28), a.Status, Truncate(a.CurrentGoal, 28)))
		agentBoxes = append(agentBoxes, box)
	}
	rows, currentRow, itemsPerRow := "", "", (m.Width/36)
	if itemsPerRow < 1 { itemsPerRow = 1 }
	for i, box := range agentBoxes {
		currentRow = lipgloss.JoinHorizontal(lipgloss.Top, currentRow, box)
		if (i+1)%itemsPerRow == 0 || i == len(agentBoxes)-1 {
			rows = lipgloss.JoinVertical(lipgloss.Top, rows, currentRow)
			currentRow = ""
		}
	}
	logHeight := m.Height - lipgloss.Height(rows) - 8 - 2
	if logHeight < 6 { logHeight = 6 }
	halfWidth := (m.Width / 2) - 4
	logContentHeight := logHeight - 2
	getLastNLogs := func(logs []string) string {
		start := 0
		if len(logs) > logContentHeight { start = len(logs) - logContentHeight }
		var clipped []string
		for _, l := range logs[start:] { clipped = append(clipped, Truncate(l, halfWidth-4)) }
		return strings.Join(clipped, "\n")
	}
	actBox := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorCRTGreen).Width(halfWidth).Height(logHeight).Render(LogTitleStyle.Render("AKTIVNOSTI SUSTAVA") + "\n" + getLastNLogs(m.ActivityLogs))
	debBox := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorDim).Width(halfWidth).Height(logHeight).Render(LogTitleStyle.Foreground(ColorDim).Render("DEBUG KONZOLA") + "\n" + lipgloss.NewStyle().Foreground(ColorDim).Render(getLastNLogs(m.DebugLogs)))
	return lipgloss.JoinVertical(lipgloss.Left, rows, lipgloss.JoinHorizontal(lipgloss.Top, actBox, debBox))
}

func renderCommLink(m MainModel) string {
	var names []string
	for i, name := range m.AgentsList {
		style := UnselectedAgentStyle
		if i == m.SelectedAgent { style = SelectedAgentStyle }
		names = append(names, style.Render(name))
	}
	leftPanel := AgentListStyle.Height(m.Height - 12).Render(strings.Join(names, "\n"))
	rightPanel := ChatWindowStyle.Width(m.Width - 35).Height(m.Height - 15).Render(m.ChatViewport.View())
	inputHelp := lipgloss.NewStyle().Faint(true).Render(" [ENTER] Pošalji  [UP/DOWN] Promijeni agenta")
	inputBox := InputBoxStyle.Width(m.Width - 4).Render(m.ChatInput.View())
	return lipgloss.JoinVertical(lipgloss.Left, lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel), inputBox, inputHelp)
}

func renderIntel(m MainModel) string {
	if m.ViewingReport {
		return lipgloss.JoinVertical(lipgloss.Left, lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("PREGLED: %s (ESC za izlaz)", m.ReportList[m.SelectedReport])), ChatWindowStyle.Width(m.Width-4).Height(m.Height-10).Render(m.ReportViewport.View()))
	}
	var items []string
	for i, f := range m.ReportList {
		style := UnselectedAgentStyle
		if i == m.SelectedReport { style = SelectedAgentStyle }
		items = append(items, style.Render(f))
	}
	if len(items) == 0 { items = append(items, "Nema pronađenih izvještaja.") }
	return lipgloss.JoinVertical(lipgloss.Left, lipgloss.NewStyle().Bold(true).Render("ARHIVA DOKUMENATA (Odaberi i pritisni ENTER)"), lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(m.Width-4).Height(m.Height-10).Render(strings.Join(items, "\n")))
}

func renderArchive(m MainModel) string {
	var items []string
	for i, item := range m.ArchiveItems {
		style := UnselectedAgentStyle
		if i == m.SelectedArchive { style = SelectedAgentStyle }
		icon := "📄"
		if item.IsDir() { icon = "📁" }
		items = append(items, style.Render(fmt.Sprintf("%s %s", icon, item.Name())))
	}
	if len(items) == 0 { items = append(items, "Prazan direktorij.") }
	help := lipgloss.NewStyle().Faint(true).Render(" [ENTER] Otvori  [BACKSPACE] Nazad")
	list := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(m.Width-4).Height(m.Height-12).Render(strings.Join(items, "\n"))
	return lipgloss.JoinVertical(lipgloss.Left, lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("ARHIVA: %s", m.ArchivePath)), list, help)
}

func renderPersonnel(m MainModel) string {
	var names []string
	for i, name := range m.PersonnelList {
		style := UnselectedAgentStyle
		if i == m.SelectedPersonnel { style = SelectedAgentStyle }
		names = append(names, style.Render(name))
	}
	leftPanel := AgentListStyle.Height(m.Height - 10).Render(strings.Join(names, "\n"))
	rightPanel := ChatWindowStyle.Width(m.Width - 35).Height(m.Height - 10).Render(m.PersonnelViewport.View())
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
}

func (m *MainModel) renderProfileDetails() string {
	p := m.SelectedAgentProfile
	if p.Dosje.Identitet.Ime == "" { return "Učitavanje podataka..." }
	var b strings.Builder
	b.WriteString(ProfileTitleStyle.Render(fmt.Sprintf("%s (%s)", p.Dosje.Identitet.Ime, m.PersonnelList[m.SelectedPersonnel])) + "\n")
	info := lipgloss.JoinVertical(lipgloss.Left, lipgloss.JoinHorizontal(lipgloss.Left, ProfileLabelStyle.Render("Sektor:"), ProfileValueStyle.Render(p.Dosje.Identitet.Sektor)), lipgloss.JoinHorizontal(lipgloss.Left, ProfileLabelStyle.Render("Razina:"), ProfileValueStyle.Render(fmt.Sprintf("%d", p.Dosje.Identitet.Razina))), lipgloss.JoinHorizontal(lipgloss.Left, ProfileLabelStyle.Render("Fokus:"), ProfileValueStyle.Render(p.Psiha.Stanje.Fokus)))
	b.WriteString(info + "\n\n")
	b.WriteString(ProfileTitleStyle.Render("Psihološko Stanje") + "\n")
	stanje := lipgloss.JoinVertical(lipgloss.Left, lipgloss.JoinHorizontal(lipgloss.Left, ProfileLabelStyle.Render("Zadovoljstvo:"), ProfileValueStyle.Render(fmt.Sprintf("%d / 100", p.Psiha.Stanje.Zadovoljstvo))), lipgloss.JoinHorizontal(lipgloss.Left, ProfileLabelStyle.Render("Stres:"), ProfileValueStyle.Foreground(GetEnergyColor(1-float64(p.Psiha.Stanje.Stres)/100)).Render(fmt.Sprintf("%d / 100", p.Psiha.Stanje.Stres))))
	b.WriteString(stanje + "\n\n")
	b.WriteString(ProfileTitleStyle.Render("Osobnost") + "\n")
	b.WriteString(ProfileStavoviStyle.Render(fmt.Sprintf("“%s”", p.Psiha.Osobnost.Karakter)) + "\n")
	return b.String()
}

func doTick() tea.Cmd {
	return tea.Tick(1*time.Second, func(t time.Time) tea.Msg { return TickMsg(t) })
}

func Truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > max { return s[:max-3] + "..." }
	return s
}

func Start() error {
	p := tea.NewProgram(InitialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil { return err }
	return nil
}
