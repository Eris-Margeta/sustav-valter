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
)

// --- MODEL ---

type MainModel struct {
	// Globalno stanje
	WorldState   world.WorldState
	StartTime    time.Time
	ActiveTab    int // 0: NADZOR, 1: KOMUNIKACIJA, 2: IZVJEŠĆA
	Width        int
	Height       int
	Quitting     bool
	
	// Tab 0: Nadzor
	ActivityLogs []string
	DebugLogs    []string

	// Tab 1: Komunikacija
	AgentsList    []string // ID-evi agenata (Normalized Uppercase)
	SelectedAgent int      // Indeks u listi
	ChatViewport  viewport.Model
	ChatInput     textinput.Model
	ChatHistory   string   // Cache sadržaja

	// Tab 2: Izvješća
	ReportList     []string
	SelectedReport int
	ReportViewport viewport.Model
	ViewingReport  bool // Da li čitamo fajl ili gledamo listu?
	ReportContent  string
}

type TickMsg time.Time

func InitialModel() MainModel {
	// Inicijalizacija input polja
	ti := textinput.New()
	ti.Placeholder = "Upiši naredbu i pritisni Enter..."
	ti.Focus()
	ti.CharLimit = 200
	ti.Width = 50

	// Inicijalizacija viewporta (veličine će se podesiti u Update/WindowSize)
	vp := viewport.New(30, 5)
	rvp := viewport.New(30, 20)

	return MainModel{
		StartTime:    time.Now(),
		WorldState:   world.GetState(),
		ActiveTab:    0,
		ChatInput:    ti,
		ChatViewport: vp,
		ReportViewport: rvp,
	}
}

func (m MainModel) Init() tea.Cmd {
	// Preusmjeravanje logova u Monitor (Store)
	style.LogHandler = func(tag, msg string) {
		monitor.AddDebugLog(tag, msg)
	}
	return tea.Batch(tea.EnterAltScreen, doTick(), textinput.Blink)
}

// --- UPDATE ---

func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {

	// Globalne tipke
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.Quitting = true
			return m, tea.Quit
		case "tab":
			m.ActiveTab = (m.ActiveTab + 1) % 3
			// Refreshanje podataka kod promjene taba
			if m.ActiveTab == 1 { m.refreshAgentsList(); m.loadChat() }
			if m.ActiveTab == 2 { m.refreshReportList(); m.ViewingReport = false }
			return m, nil
		case "f1": m.ActiveTab = 0
		case "f2": m.ActiveTab = 1; m.refreshAgentsList(); m.loadChat()
		case "f3": m.ActiveTab = 2; m.refreshReportList(); m.ViewingReport = false
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		// Prilagodba viewporta
		headerHeight := 8
		m.ChatViewport.Width = m.Width - 30 // Sidebar je cca 25-30
		m.ChatViewport.Height = m.Height - headerHeight - 5
		m.ReportViewport.Width = m.Width - 4
		m.ReportViewport.Height = m.Height - headerHeight - 4

	case TickMsg:
		m.WorldState = world.GetState()
		m.ActivityLogs, m.DebugLogs = monitor.GetRecentLogs()
		
		// Ako smo u Comm tabu, osvježi chat u realnom vremenu
		if m.ActiveTab == 1 {
			// Provjeri je li se lista agenata promijenila (npr. novi hire)
			currentLen := len(m.AgentsList)
			m.refreshAgentsList()
			if len(m.AgentsList) != currentLen {
				// Reset ako se promijenilo
				m.loadChat()
			} else {
				// Samo reload sadržaja
				m.loadChat()
			}
		}
		
		return m, doTick()
	}

	// Delegiranje update-a ovisno o tabu
	switch m.ActiveTab {
	case 1: // KOMUNIKACIJA
		m, cmd = updateComm(m, msg)
		cmds = append(cmds, cmd)
	case 2: // IZVJEŠĆA
		m, cmd = updateIntel(m, msg)
		cmds = append(cmds, cmd)
	default: // NADZOR (Pasivan, samo global keys)
	}

	return m, tea.Batch(cmds...)
}

func updateComm(m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if m.SelectedAgent > 0 {
				m.SelectedAgent--
				m.loadChat()
				m.ChatViewport.GotoBottom()
			}
		case "down":
			if m.SelectedAgent < len(m.AgentsList)-1 {
				m.SelectedAgent++
				m.loadChat()
				m.ChatViewport.GotoBottom()
			}
		case "enter":
			// Slanje poruke
			if m.ChatInput.Value() != "" {
				m.sendMessage(m.ChatInput.Value())
				m.ChatInput.SetValue("")
				m.loadChat()
				m.ChatViewport.GotoBottom()
			}
		}
	}

	m.ChatInput, cmd = m.ChatInput.Update(msg)
	m.ChatViewport, _ = m.ChatViewport.Update(msg) // Scrollanje viewporta
	return m, cmd
}

func updateIntel(m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.ViewingReport {
			switch msg.String() {
			case "esc":
				m.ViewingReport = false
			default:
				var cmd tea.Cmd
				m.ReportViewport, cmd = m.ReportViewport.Update(msg)
				return m, cmd
			}
		} else {
			switch msg.String() {
			case "up":
				if m.SelectedReport > 0 { m.SelectedReport-- }
			case "down":
				if m.SelectedReport < len(m.ReportList)-1 { m.SelectedReport++ }
			case "enter":
				if len(m.ReportList) > 0 {
					m.loadReportContent()
					m.ViewingReport = true
				}
			}
		}
	}
	return m, nil
}

// --- LOGIKA I POMOĆNE FUNKCIJE ---

func (m *MainModel) refreshAgentsList() {
	// Koristimo mapu za deduplikaciju (Rješava problem "Branimir" vs "BRANIMIR")
	uniqueSet := make(map[string]bool)
	uniqueSet["BRANIMIR"] = true // On je uvijek tu

	for name := range m.WorldState.Agents {
		uniqueSet[strings.ToUpper(name)] = true
	}

	// Konverzija u slice
	var list []string
	for name := range uniqueSet {
		list = append(list, name)
	}

	// Sortiranje: Branimir prvi, ostali abecedno
	sort.Slice(list, func(i, j int) bool {
		if list[i] == "BRANIMIR" { return true }
		if list[j] == "BRANIMIR" { return false }
		return list[i] < list[j]
	})

	m.AgentsList = list
	
	// Safety check
	if m.SelectedAgent >= len(m.AgentsList) {
		m.SelectedAgent = 0
	}
}

func (m *MainModel) loadChat() {
	if len(m.AgentsList) == 0 { 
		m.ChatViewport.SetContent("Nema agenata.")
		return 
	}
	
	agentID := m.AgentsList[m.SelectedAgent]
	path := findChannelPath(agentID)

	if path == "" {
		m.ChatViewport.SetContent(fmt.Sprintf("Kanal nije pronađen za agenta: %s\nProvjeri postoji li mapa.", agentID))
		return
	}

	content, err := os.ReadFile(path)
	if err != nil {
		m.ChatViewport.SetContent("Greška pri čitanju kanala.")
		return
	}

	// Ako se sadržaj promijenio, ažuriraj
	strContent := string(content)
	if strContent != m.ChatHistory {
		m.ChatHistory = strContent
		// Formatiranje za ljepši prikaz
		display := strings.ReplaceAll(strContent, "---", "────────────────────")
		m.ChatViewport.SetContent(display)
		// Auto-scroll samo ako smo već bili na dnu ili je prvi load? 
		// Za sad uvijek na dno jer je chat.
		m.ChatViewport.GotoBottom()
	}
}

// findChannelPath je sada robusnija funkcija
func findChannelPath(agentID string) string {
	agentID = strings.ToUpper(agentID)
	
	// 1. Branimir Special Case
	if agentID == "BRANIMIR" {
		// Prvo provjeri hardcoded putanju
		if _, err := os.Stat("05_LJUDI"); err == nil {
			entries, _ := os.ReadDir("05_LJUDI")
			for _, e := range entries {
				if e.IsDir() {
					// Uzimamo prvi folder u ljudima (Direktor)
					return filepath.Join("05_LJUDI", e.Name(), "KOMUNIKACIJA", "KANAL_UPRAVA.md")
				}
			}
		}
		return "" 
	}

	// 2. Traženje po sustavu (Cache bi bio bolji, ali FS walk je brz na malim projektima)
	var foundPath string
	
	// Strategija: Tražimo datoteku koja sadrži ID agenta u imenu, unutar 00_SUSTAV ili sektora
	targetName := fmt.Sprintf("KANAL_%s.md", agentID)
	
	filepath.WalkDir(".", func(p string, d os.DirEntry, err error) error {
		if foundPath != "" { return filepath.SkipAll } // Našli smo, prekid
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" { return filepath.SkipDir }
			return nil
		}
		
		// Case insensitive comparison
		if strings.EqualFold(d.Name(), targetName) {
			foundPath = p
			return filepath.SkipAll
		}
		return nil
	})

	return foundPath
}

func (m *MainModel) sendMessage(msg string) {
	if len(m.AgentsList) == 0 { return }
	agentID := m.AgentsList[m.SelectedAgent]
	
	channelPath := findChannelPath(agentID)
	
	var recipientRole string
	if agentID == "BRANIMIR" {
		recipientRole = "Rukovoditelj Uprave"
	} else {
		recipientRole = agentID
	}

	if channelPath != "" {
		tools.AppendMessageToChannel(
			channelPath,
			"DIREKTOR",
			"Generalni Direktor",
			recipientRole,
			"Naredba s komandnog mosta",
			msg,
		)
		monitor.AddActivityLog(fmt.Sprintf("DIREKTOR -> %s: %s", agentID, msg))
	} else {
		monitor.AddDebugLog("ERROR", fmt.Sprintf("Ne mogu poslati poruku, kanal nepoznat: %s", agentID))
	}
}

func (m *MainModel) refreshReportList() {
	var files []string
	
	// Traži u TASK_LISTE (svim)
	candidates := []string{"04_TEHNIKA/TASK_LISTE", "01_UPRAVA/TASK_LISTE", "02_FINANCIJE/TASK_LISTE"}
	for _, dir := range candidates {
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
	content, err := os.ReadFile(path)
	if err != nil {
		m.ReportContent = "Greška pri čitanju datoteke."
	} else {
		m.ReportContent = string(content)
	}
	m.ReportViewport.SetContent(m.ReportContent)
}


// --- VIEW (RENDERING) ---

func (m MainModel) View() string {
	if m.Quitting { return "Sustav Valter isključen.\n" }
	if m.Width == 0 { return "Loading..." }

	// 1. ZAGLAVLJE
	header := renderHeader(m)

	// 2. TAB CONTENT
	var content string
	switch m.ActiveTab {
	case 0:
		content = renderOverwatch(m)
	case 1:
		content = renderCommLink(m)
	case 2:
		content = renderIntel(m)
	}

	return lipgloss.JoinVertical(lipgloss.Left, header, content)
}

func renderHeader(m MainModel) string {
	// Status Bar
	phase := fmt.Sprintf("⚙️ FAZA: %s", m.WorldState.Phase)
	energy := fmt.Sprintf("⚡ %d/%d AP", m.WorldState.Energy.CurrentAP, m.WorldState.Energy.MaxAP)
	
	status := StatusBarStyle.Width(m.Width - 2).Render(
		lipgloss.JoinHorizontal(lipgloss.Center, 
			TitleStyle.Render(" V.A.L.T.E.R. v4.0 "),
			"   ",
			lipgloss.NewStyle().Foreground(ColorCRTAmber).Render(energy),
			"   ",
			lipgloss.NewStyle().Foreground(ColorCRTGreen).Render(phase),
		),
	)

	// Tabs
	tabs := []string{"[ F1: NADZOR ]", "[ F2: KOMUNIKACIJA ]", "[ F3: IZVJEŠĆA ]"}
	var renderedTabs []string
	for i, t := range tabs {
		if m.ActiveTab == i {
			renderedTabs = append(renderedTabs, ActiveTabStyle.Render(t))
		} else {
			renderedTabs = append(renderedTabs, TabStyle.Render(t))
		}
	}
	tabRow := lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs...)

	return lipgloss.JoinVertical(lipgloss.Left, status, tabRow, "\n")
}

func renderOverwatch(m MainModel) string {
	// Grid agenata
	var agentBoxes []string
	
	// Sortiranje za konzistentnost
	// Pretvaramo mapu u slice i normaliziramo imena za prikaz
	var agents []*world.AgentRuntime
	for _, a := range m.WorldState.Agents { 
		// Hack: Ako u mapi imamo i "Branimir" i "BRANIMIR", preskačemo lowercase duplikat
		// Ali sada u refreshAgentsList koristimo ToUpper pa je ok.
		// Ovdje u WorldState mapi mogu postojati oba ključa.
		// Rješenje: Renderiraj sve, ali pokušaj spojiti vizualno.
		// Ili jednostavnije: Ignoriraj "Branimir" ako postoji "BRANIMIR".
		if a.Name == "Branimir" {
			if _, ok := m.WorldState.Agents["BRANIMIR"]; ok {
				continue // Preskoči lowercase duplikat
			}
		}
		agents = append(agents, a) 
	}
	
	sort.Slice(agents, func(i, j int) bool { 
		if strings.ToUpper(agents[i].Name) == "BRANIMIR" { return true }
		if strings.ToUpper(agents[j].Name) == "BRANIMIR" { return false }
		return agents[i].Name < agents[j].Name 
	})

	for _, a := range agents {
		color := GetStatusColor(a.Status)
		
		// Status icon
		icon := "💤"
		if a.Status == "RAD" { icon = "⚡" }
		if a.Status == "KOMUNIKACIJA" { icon = "💬" }
		
		box := AgentCardStyle.Copy().BorderForeground(color).Width(32).Height(6).Render(
			fmt.Sprintf("%s %s\n%s\n[%s]\n> %s", 
				icon,
				lipgloss.NewStyle().Bold(true).Foreground(color).Render(strings.ToUpper(a.Name)),
				Truncate(a.Role, 28),
				a.Status,
				Truncate(a.CurrentGoal, 28),
			),
		)
		agentBoxes = append(agentBoxes, box)
	}

	// Ručni wrap (jednostavni)
	rows := ""
	currentRow := ""
	itemsPerRow := (m.Width / 36) // Cca 34 width per box incl margin
	if itemsPerRow < 1 { itemsPerRow = 1 }

	for i, box := range agentBoxes {
		currentRow = lipgloss.JoinHorizontal(lipgloss.Top, currentRow, box)
		if (i+1)%itemsPerRow == 0 || i == len(agentBoxes)-1 {
			rows = lipgloss.JoinVertical(lipgloss.Top, rows, currentRow)
			currentRow = ""
		}
	}

	// Logovi (Split Screen)
	// Izračun visine: Ukupna - Header - Agenti
	rowsHeight := lipgloss.Height(rows)
	headerHeight := 8 // Cca
	logHeight := m.Height - rowsHeight - headerHeight - 2
	if logHeight < 6 { logHeight = 6 }

	halfWidth := (m.Width / 2) - 4
	
	// Activity Log
	actTitle := LogTitleStyle.Render("AKTIVNOSTI SUSTAVA")
	actContent := strings.Join(m.ActivityLogs, "\n")
	actBox := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorCRTGreen).Width(halfWidth).Height(logHeight).Render(
		actTitle + "\n" + actContent,
	)

	// Debug Log
	debTitle := LogTitleStyle.Foreground(ColorDim).Render("DEBUG KONZOLA")
	debContent := strings.Join(m.DebugLogs, "\n")
	debBox := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorDim).Width(halfWidth).Height(logHeight).Render(
		debTitle + "\n" + lipgloss.NewStyle().Foreground(ColorDim).Render(debContent),
	)

	logsArea := lipgloss.JoinHorizontal(lipgloss.Top, actBox, debBox)

	return lipgloss.JoinVertical(lipgloss.Left, rows, logsArea)
}

func renderCommLink(m MainModel) string {
	// Lijeva lista
	var names []string
	for i, name := range m.AgentsList {
		if i == m.SelectedAgent {
			names = append(names, SelectedAgentStyle.Render("> "+name))
		} else {
			names = append(names, UnselectedAgentStyle.Render(name))
		}
	}
	leftPanel := AgentListStyle.Height(m.Height - 12).Render(strings.Join(names, "\n"))

	// Desni chat viewport
	rightPanel := ChatWindowStyle.Width(m.Width - 35).Height(m.Height - 15).Render(m.ChatViewport.View())

	// Input dolje
	inputHelp := lipgloss.NewStyle().Faint(true).Render(" [ENTER] Pošalji  [UP/DOWN] Promijeni agenta")
	inputBox := InputBoxStyle.Width(m.Width - 4).Render(m.ChatInput.View())

	mainArea := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
	
	return lipgloss.JoinVertical(lipgloss.Left, mainArea, inputBox, inputHelp)
}

func renderIntel(m MainModel) string {
	if m.ViewingReport {
		return lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("PREGLED: %s (ESC za izlaz)", m.ReportList[m.SelectedReport])),
			ChatWindowStyle.Width(m.Width - 4).Height(m.Height - 10).Render(m.ReportViewport.View()),
		)
	}

	// Lista fajlova
	var items []string
	for i, f := range m.ReportList {
		cursor := "  "
		style := UnselectedAgentStyle
		if i == m.SelectedReport {
			cursor = "> "
			style = SelectedAgentStyle
		}
		items = append(items, style.Render(cursor + f))
	}
	
	if len(items) == 0 { items = append(items, "Nema pronađenih izvještaja.") }

	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Bold(true).Render("ARHIVA DOKUMENATA (Odaberi i pritisni ENTER)"),
		lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(m.Width-4).Height(m.Height-10).Render(strings.Join(items, "\n")),
	)
}

func doTick() tea.Cmd {
	return tea.Tick(1*time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

func Truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > max {
		return s[:max-3] + "..."
	}
	return s
}

func Start() error {
	p := tea.NewProgram(InitialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}
