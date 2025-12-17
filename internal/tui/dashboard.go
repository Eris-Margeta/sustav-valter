package tui

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/tools"
	"github.com/Eris-Margeta/sustav-valter/internal/world"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gopkg.in/yaml.v3"
)

// --- MODEL --- (Strukture ostaju iste)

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
	ta.Placeholder = "Upiši naredbu... (Enter za slanje, Alt+Enter za novi red)"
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
		switch msg.String() {
		case "ctrl+c":
			m.Quitting = true
			return m, tea.Quit
		case "+":
			world.AddEnergy(100)
			return m, nil
		case "f1", "f2", "f3", "f4", "f5", "tab", "shift+tab":
			switch msg.String() {
			case "f1": m.ActiveTab = 0
			case "f2": m.ActiveTab = 1
			case "f3": m.ActiveTab = 2
			case "f4": m.ActiveTab = 3
			case "f5": m.ActiveTab = 4
			case "tab": m.ActiveTab = (m.ActiveTab + 1) % 5
			case "shift+tab": m.ActiveTab = (m.ActiveTab - 1 + 5) % 5
			}
			m.onTabChange()
			return m, nil 
		}

		if m.ActiveTab == 1 {
			switch msg.String() {
			case "ctrl+up", "ctrl+k":
				m.SelectedAgent = max(0, m.SelectedAgent-1)
				m.loadChat()
				return m, nil
			case "ctrl+down", "ctrl+j":
				m.SelectedAgent = min(len(m.AgentsList)-1, m.SelectedAgent+1)
				m.loadChat()
				return m, nil
			}
		}

		if m.ChatInput.Focused() {
			if msg.Type == tea.KeyEnter {
				m.sendMessage(m.ChatInput.Value())
				m.ChatInput.Reset()
			} else {
				m.ChatInput, cmd = m.ChatInput.Update(msg)
				cmds = append(cmds, cmd)
			}
		} else { 
			switch m.ActiveTab {
			case 1: m, cmd = updateComm(m, msg)
			case 2: m, cmd = updateIntel(m, msg)
			case 3: m, cmd = updateArchive(m, msg)
			case 4: m, cmd = updatePersonnel(m, msg)
			}
			cmds = append(cmds, cmd)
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
		if time.Now().Second()%5 == 0 {
			if m.ActiveTab == 0 || m.ActiveTab == 1 { m.refreshAgentsList() }
			if m.ActiveTab == 4 { m.refreshPersonnelList() }
		}
		return m, doTick()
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
	m.ChatViewport, _ = m.ChatViewport.Update(msg)
	return m, nil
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
	var agentIDs []string
	entries, _ := os.ReadDir("00_SUSTAV/AGENTI")
	for _, e := range entries { if e.IsDir() { agentIDs = append(agentIDs, e.Name()) } }
	sort.Slice(agentIDs, func(i, j int) bool {
		if agentIDs[i] == "COO" { return true }
		if agentIDs[j] == "COO" { return false }
		return agentIDs[i] < agentIDs[j]
	})
	m.AgentsList = agentIDs
	if m.SelectedAgent >= len(m.AgentsList) { m.SelectedAgent = 0 }
}

func (m *MainModel) loadChat() {
	if len(m.AgentsList) == 0 { return }
	agentID := m.AgentsList[m.SelectedAgent]
	path := findChannelPath(agentID)
	if path == "" { m.ChatViewport.SetContent("Kanal nije pronađen."); return }
	
	content, _ := os.ReadFile(path)
	strContent := string(content)
	
	if len(strContent) > 10000 {
		strContent = strContent[len(strContent)-10000:]
		strContent = "[...STARIJE PORUKE SKRIVENE...]\n" + strContent
	}

	if strContent != m.ChatHistory {
		m.ChatHistory = strContent
		// FIX: Koristimo Lipgloss za word-wrapping prije postavljanja u viewport
		wrappedContent := lipgloss.NewStyle().Width(m.ChatViewport.Width - 4).Render(strContent)
		wrappedContent = strings.ReplaceAll(wrappedContent, "---", strings.Repeat("─", m.ChatViewport.Width-4))
		m.ChatViewport.SetContent(wrappedContent)
		m.ChatViewport.GotoBottom()
	}
}

func (m *MainModel) sendMessage(msg string) {
	if len(m.AgentsList) == 0 || msg == "" { return }
	agentID := m.AgentsList[m.SelectedAgent]
	channelPath := findChannelPath(agentID)
	if channelPath == "" { return }
	tools.AppendMessageToChannel(channelPath, "DIREKTOR", "Generalni Direktor", agentID, "Naredba s komandnog mosta", msg)
	monitor.AddActivityLog(fmt.Sprintf("DIREKTOR -> %s: %s", agentID, msg))
}

// FIX: Stroži filter za izvješća
func (m *MainModel) refreshReportList() {
	var files []string
	
	// Gdje tražimo izvješća
	targetDirs := []string{
		"01_UPRAVA/STRATEGIJA",
		"01_UPRAVA/ODLUKE",
		"00_SUSTAV/LOGOVI", // Za dnevnik rada
		"99_ZNANJE",
	}

	for _, dir := range targetDirs {
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() { return nil }
			if strings.HasSuffix(d.Name(), ".md") || strings.HasSuffix(d.Name(), ".txt") {
				files = append(files, path)
			}
			return nil
		})
	}
	
	// Traži i eksplicitne "IZVJESTAJ" fajlove bilo gdje
	filepath.WalkDir("04_TEHNIKA", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() { return nil }
		if strings.Contains(strings.ToUpper(d.Name()), "IZVJESTAJ") {
			files = append(files, path)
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
	// I ovdje dodajemo wrapping za čitljivost
	wrapped := lipgloss.NewStyle().Width(m.ReportViewport.Width - 4).Render(m.ReportContent)
	m.ReportViewport.SetContent(wrapped)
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

func (m *MainModel) refreshPersonnelList() {
	var list []string
	entries, _ := os.ReadDir("00_SUSTAV/AGENTI")
	for _, e := range entries { if e.IsDir() { list = append(list, e.Name()) } }
	sort.Strings(list)
	m.PersonnelList = list
	if m.SelectedPersonnel >= len(m.PersonnelList) { m.SelectedPersonnel = 0 }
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

func findChannelPath(agentID string) string {
	dosjePath := filepath.Join("00_SUSTAV", "AGENTI", agentID, "DOSJE.yaml")
	data, err := os.ReadFile(dosjePath)
	if err != nil { return "" }
	var temp struct { Identitet struct { Sektor string `yaml:"sektor"` } `yaml:"identitet"`}
	yaml.Unmarshal(data, &temp)
	if temp.Identitet.Sektor == "" { return "" }
	return filepath.Join(temp.Identitet.Sektor, fmt.Sprintf("KANAL_%s.md", agentID))
}

func (m MainModel) View() string {
	if m.Quitting { return "Sustav Valter isključen.\n" }
	if m.Width == 0 || m.Height == 0 { return "Inicijalizacija..." }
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
	status := StatusBarStyle.Width(m.Width-2).Render(lipgloss.JoinHorizontal(lipgloss.Center, TitleStyle.Render(" V.A.L.T.E.R. v4.5.9 "), " ", lipgloss.NewStyle().Foreground(ColorCRTAmber).Render(energy), " ", lipgloss.NewStyle().Foreground(ColorCRTGreen).Render(phase)))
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
	
	for _, roleID := range m.AgentsList {
		var agentRuntime *world.AgentRuntime
		var agentName = roleID 

		if a, ok := m.WorldState.Agents[roleID]; ok {
			agentRuntime = a
			agentName = a.Name 
		} else {
			dosjePath := filepath.Join("00_SUSTAV", "AGENTI", roleID, "DOSJE.yaml")
			if data, err := os.ReadFile(dosjePath); err == nil {
				var dosje DosjeData
				if yaml.Unmarshal(data, &dosje) == nil {
					agentName = dosje.Identitet.Ime
				}
			}
			agentRuntime = &world.AgentRuntime{
				Name: agentName,
				Role: roleID,
				Status: "OFFLINE",
				CurrentGoal: "Nedostupan",
			}
		}

		color := GetStatusColor(agentRuntime.Status)
		icon := map[string]string{"RAD": "⚡", "KOMUNIKACIJA": "💬", "NADZOR": "👁️"}[agentRuntime.Status]
		if icon == "" { icon = "💤" }
		
		box := AgentCardStyle.Copy().BorderForeground(color).Width(32).Height(6).Render(
			fmt.Sprintf("%s %s\n%s\n[%s]\n> %s", 
				icon, 
				lipgloss.NewStyle().Bold(true).Foreground(color).Render(strings.ToUpper(agentRuntime.Role)), 
				Truncate(agentRuntime.Name, 28), 
				agentRuntime.Status, 
				Truncate(agentRuntime.CurrentGoal, 28)))
		
		agentBoxes = append(agentBoxes, box)
	}

	rows, currentRow, itemsPerRow := "", "", (m.Width/36); if itemsPerRow < 1 { itemsPerRow = 1 }
	for i, box := range agentBoxes {
		currentRow = lipgloss.JoinHorizontal(lipgloss.Top, currentRow, box)
		if (i+1)%itemsPerRow == 0 || i == len(agentBoxes)-1 {
			rows = lipgloss.JoinVertical(lipgloss.Top, rows, currentRow); currentRow = ""
		}
	}
	
	logHeight := m.Height - lipgloss.Height(rows) - 8 - 2; if logHeight < 6 { logHeight = 6 }
	halfWidth := (m.Width / 2) - 4; logContentHeight := logHeight - 2
	
	getLastNLogs := func(logs []string) string {
		start := 0; if len(logs) > logContentHeight { start = len(logs) - logContentHeight }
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
	rightPanel := ChatWindowStyle.Width(m.Width-35).Height(m.Height-14).Render(m.ChatViewport.View())
	return lipgloss.JoinVertical(lipgloss.Left, lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel), m.ChatInput.View())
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
	return lipgloss.JoinVertical(lipgloss.Left, lipgloss.NewStyle().Bold(true).Render("IZVJEŠĆA I PLANOVI (Enter za pregled)"), lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(m.Width-4).Height(m.Height-10).Render(strings.Join(items, "\n")))
}

func renderArchive(m MainModel) string {
	if m.ViewingArchiveContent {
		return lipgloss.JoinVertical(lipgloss.Left, lipgloss.NewStyle().Bold(true).Render("Pregled datoteke (ESC za izlaz)"), ChatWindowStyle.Width(m.Width-4).Height(m.Height-10).Render(m.ArchiveViewport.View()))
	}
	var items []string
	for i, item := range m.ArchiveItems {
		style := UnselectedAgentStyle
		if i == m.SelectedArchive { style = SelectedAgentStyle }
		icon := "📄"; if item.IsDir() { icon = "📁" }
		items = append(items, style.Render(fmt.Sprintf("%s %s", icon, item.Name())))
	}
	help := lipgloss.NewStyle().Faint(true).Render("[ENTER] Otvori [BACKSPACE] Nazad")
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
	rightPanel := ChatWindowStyle.Width(m.Width-35).Height(m.Height-10).Render(m.PersonnelViewport.View())
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
}

func (m *MainModel) renderProfileDetails() string {
	p := m.SelectedAgentProfile
	if p.Dosje.Identitet.Ime == "" { return "Učitavanje..." }
	var b strings.Builder
	b.WriteString(ProfileTitleStyle.Render(fmt.Sprintf("%s (%s)", p.Dosje.Identitet.Ime, m.PersonnelList[m.SelectedPersonnel])) + "\n")
	info := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Left, ProfileLabelStyle.Render("Sektor:"), ProfileValueStyle.Render(p.Dosje.Identitet.Sektor)),
		lipgloss.JoinHorizontal(lipgloss.Left, ProfileLabelStyle.Render("Razina:"), ProfileValueStyle.Render(fmt.Sprintf("%d", p.Dosje.Identitet.Razina))),
		lipgloss.JoinHorizontal(lipgloss.Left, ProfileLabelStyle.Render("Fokus:"), ProfileValueStyle.Render(p.Psiha.Stanje.Fokus)),
	)
	b.WriteString(info + "\n\n")
	b.WriteString(ProfileTitleStyle.Render("Psihološko Stanje") + "\n")
	stanje := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Left, ProfileLabelStyle.Render("Zadovoljstvo:"), ProfileValueStyle.Render(fmt.Sprintf("%d/100", p.Psiha.Stanje.Zadovoljstvo))),
		lipgloss.JoinHorizontal(lipgloss.Left, ProfileLabelStyle.Render("Stres:"), ProfileValueStyle.Foreground(GetEnergyColor(1-float64(p.Psiha.Stanje.Stres)/100)).Render(fmt.Sprintf("%d/100", p.Psiha.Stanje.Stres))),
	)
	b.WriteString(stanje + "\n\n")
	b.WriteString(ProfileTitleStyle.Render("Osobnost") + "\n")
	b.WriteString(ProfileStavoviStyle.Render(fmt.Sprintf("“%s”", p.Psiha.Osobnost.Karakter)) + "\n")
	return b.String()
}

func doTick() tea.Cmd { return tea.Tick(1*time.Second, func(t time.Time) tea.Msg { return TickMsg(t) }) }
func Truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " "); if len(s) > max { return s[:max-3] + "..." }; return s
}
func Start() error { p := tea.NewProgram(InitialModel(), tea.WithAltScreen()); _, err := p.Run(); return err }
func max(a, b int) int { if a > b { return a }; return b }
func min(a, b int) int { if a < b { return a }; return b }
