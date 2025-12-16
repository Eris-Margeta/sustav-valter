package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	"github.com/Eris-Margeta/sustav-valter/internal/world"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	StartTime    time.Time
	WorldState   world.WorldState
	ActivityLogs []string
	DebugLogs    []string
	Width        int
	Height       int
	Quitting     bool
}

type TickMsg time.Time

func InitialModel() Model {
	return Model{
		StartTime:  time.Now(),
		WorldState: world.GetState(),
	}
}

func (m Model) Init() tea.Cmd {
	// Preusmjeravanje logova u Monitor (Store)
	style.LogHandler = func(tag, msg string) {
		monitor.AddDebugLog(tag, msg)
	}

	return tea.Batch(
		tea.EnterAltScreen,
		doTick(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			m.Quitting = true
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height

	case TickMsg:
		// Osvježavamo stanje iz World-a
		m.WorldState = world.GetState()
		m.ActivityLogs, m.DebugLogs = monitor.GetRecentLogs()
		return m, doTick()
	}

	return m, nil
}

func (m Model) View() string {
	if m.Quitting {
		return "Sustav Valter isključen.\n"
	}

	if m.Width == 0 || m.Height == 0 {
		return "Inicijalizacija prikaza..."
	}

	// --- 1. ZAGLAVLJE & ENERGIJA ---
	uptime := time.Since(m.StartTime).Round(time.Second)

	// Energy Bar Calculation
	currentAP := m.WorldState.Energy.CurrentAP
	maxAP := m.WorldState.Energy.MaxAP
	if maxAP == 0 {
		maxAP = 1000
	} // Safety

	energyPercent := float64(currentAP) / float64(maxAP)
	barWidth := 40
	filledWidth := int(energyPercent * float64(barWidth))
	if filledWidth > barWidth {
		filledWidth = barWidth
	}
	if filledWidth < 0 {
		filledWidth = 0
	}

	barColor := GetEnergyColor(energyPercent)
	filledChar := "█"
	emptyChar := "░"

	bar := strings.Repeat(filledChar, filledWidth) + strings.Repeat(emptyChar, barWidth-filledWidth)
	barRender := lipgloss.NewStyle().Foreground(barColor).Render(bar)

	energyText := fmt.Sprintf("ENERGIJA: %d/%d AP", currentAP, maxAP)
	energyBlock := lipgloss.JoinHorizontal(lipgloss.Center, EnergyLabelStyle.Render(energyText), " ", barRender)

	title := TitleStyle.Render(" V.A.L.T.E.R. v3.0 ")
	stats := StatusBarStyle.Render(fmt.Sprintf("UPTIME: %s | AGENTS: %d", uptime, len(m.WorldState.Agents)))

	headerTop := lipgloss.JoinHorizontal(lipgloss.Center, title, "  ", stats)
	headerFull := lipgloss.JoinVertical(lipgloss.Center, headerTop, "", energyBlock) // Prazan red između

	headerBox := lipgloss.NewStyle().Width(m.Width).Align(lipgloss.Center).PaddingBottom(1).Render(headerFull)
	headerHeight := lipgloss.Height(headerBox)

	// --- 2. AGENTI (GRID LAYOUT) ---
	var agentBoxes []string

	// Sortiranje agenata (Branimir prvi)
	var agents []*world.AgentRuntime
	for _, a := range m.WorldState.Agents {
		agents = append(agents, a)
	}
	sort.Slice(agents, func(i, j int) bool {
		if agents[i].Name == "BRANIMIR" {
			return true
		}
		if agents[j].Name == "BRANIMIR" {
			return false
		}
		return agents[i].Name < agents[j].Name
	})

	boxWidth := 30
	boxHeight := 7 // Malo viši za goal

	for _, agent := range agents {
		color := GetStatusColor(agent.Status)

		name := Truncate(agent.Name, 26)
		role := Truncate(agent.Role, 26)
		// Goal prelamamo u više redova ako treba
		goal := Truncate(agent.CurrentGoal, 55)

		boxStyle := AgentBoxStyle.Copy().
			BorderForeground(color).
			Width(boxWidth).
			Height(boxHeight)

		content := fmt.Sprintf(
			"%s\n%s\n\n[%s]\n> %s",
			lipgloss.NewStyle().Bold(true).Foreground(color).Render(name),
			lipgloss.NewStyle().Faint(true).Foreground(ColorText).Render(role),
			lipgloss.NewStyle().Foreground(color).Render(agent.Status),
			lipgloss.NewStyle().Italic(true).Render(goal),
		)

		agentBoxes = append(agentBoxes, boxStyle.Render(content))
	}

	// Grid Rendering (Automatski prelom)
	var agentRows []string
	var currentRow []string
	availableWidth := m.Width - 4
	itemsPerRow := availableWidth / (boxWidth + 2)
	if itemsPerRow < 1 {
		itemsPerRow = 1
	}

	for i, box := range agentBoxes {
		currentRow = append(currentRow, box)
		if len(currentRow) >= itemsPerRow || i == len(agentBoxes)-1 {
			rowStr := lipgloss.JoinHorizontal(lipgloss.Top, currentRow...)
			centeredRow := lipgloss.NewStyle().Width(m.Width).Align(lipgloss.Center).Render(rowStr)
			agentRows = append(agentRows, centeredRow)
			currentRow = []string{}
		}
	}

	agentsBlock := lipgloss.JoinVertical(lipgloss.Top, agentRows...)
	agentsHeight := lipgloss.Height(agentsBlock)

	// --- 3. LOGOVI ---
	usedHeight := headerHeight + agentsHeight
	logAreaHeight := m.Height - usedHeight - 1
	if logAreaHeight < 6 {
		logAreaHeight = 6
	}

	halfWidth := (m.Width / 2) - 2

	renderLogPanel := func(title string, logs []string, style lipgloss.Style) string {
		contentHeight := logAreaHeight - 2
		var lines []string

		start := 0
		if len(logs) > contentHeight {
			start = len(logs) - contentHeight
		}

		for _, l := range logs[start:] {
			lines = append(lines, Truncate(l, halfWidth-4))
		}

		// Fill empty
		for len(lines) < contentHeight {
			lines = append(lines, "")
		}

		body := strings.Join(lines, "\n")
		return style.
			Width(halfWidth).
			Height(logAreaHeight).
			Render(fmt.Sprintf("%s\n%s", title, body))
	}

	activityPanel := renderLogPanel("[ DNEVNIK RADA ]", m.ActivityLogs, ActivityLogStyle)
	debugPanel := renderLogPanel("[ SYSTEM DEBUG ]", m.DebugLogs, DebugLogStyle)

	logsRow := lipgloss.JoinHorizontal(lipgloss.Top, activityPanel, debugPanel)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		headerBox,
		agentsBlock,
		logsRow,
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
