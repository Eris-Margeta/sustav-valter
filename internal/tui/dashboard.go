package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/monitor"
	"github.com/Eris-Margeta/sustav-valter/internal/style"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	StartTime    time.Time
	State        monitor.SystemState
	ActivityLogs []string
	DebugLogs    []string
	Width        int
	Height       int
	Quitting     bool
}

type TickMsg time.Time

func InitialModel() Model {
	return Model{
		StartTime: time.Now(),
		State:     monitor.GetCurrentState(),
	}
}

func (m Model) Init() tea.Cmd {
	// Preusmjeravanje logova u Monitor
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
		m.State = monitor.GetCurrentState()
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

	// --- 1. ZAGLAVLJE ---
	uptime := time.Since(m.StartTime).Round(time.Second)
	title := TitleStyle.Render(" SUSTAV V.A.L.T.E.R. v2.1 ")
	stats := StatusBarStyle.Render(fmt.Sprintf("UPTIME: %s | AGENTS: %d", uptime, len(m.State.Agents)))
	
	header := lipgloss.JoinHorizontal(lipgloss.Center, title, "  ", stats)
	headerBox := lipgloss.NewStyle().Width(m.Width).Align(lipgloss.Center).Render(header)
	headerHeight := lipgloss.Height(headerBox)

	// --- 2. AGENTI (FLOW LAYOUT) ---
	// Ovdje radimo "prelamanje" redova
	var agentRows []string
	var currentRow []string
	
	// Dimenzije kućice
	boxWidth := 32 // Fiksna širina za urednost
	boxHeight := 6
	
	// Koliko stane u red?
	availableWidth := m.Width - 4 // Malo margine
	itemsPerRow := availableWidth / (boxWidth + 2)
	if itemsPerRow < 1 { itemsPerRow = 1 }

	for i, agent := range m.State.Agents {
		color := GetStatusColor(agent.Status)
		
		// Skraćivanje imena i uloge
		name := Truncate(agent.Name, 28)
		role := Truncate(agent.Role, 28)
		action := Truncate(agent.Action, 55) // Akcija u 2 reda

		boxStyle := AgentBoxStyle.Copy().
			BorderForeground(color).
			Width(boxWidth).
			Height(boxHeight)

		content := fmt.Sprintf(
			"%s\n%s\n\n%s\n> %s",
			lipgloss.NewStyle().Bold(true).Foreground(color).Render(name),
			lipgloss.NewStyle().Faint(true).Foreground(ColorText).Render(role),
			lipgloss.NewStyle().Foreground(color).Render(agent.Status),
			action,
		)
		
		currentRow = append(currentRow, boxStyle.Render(content))

		// Prelomi red ako je pun ili je zadnji
		if len(currentRow) >= itemsPerRow || i == len(m.State.Agents)-1 {
			rowStr := lipgloss.JoinHorizontal(lipgloss.Top, currentRow...)
			// Centriramo red
			centeredRow := lipgloss.NewStyle().Width(m.Width).Align(lipgloss.Center).Render(rowStr)
			agentRows = append(agentRows, centeredRow)
			currentRow = []string{}
		}
	}

	agentsBlock := lipgloss.JoinVertical(lipgloss.Top, agentRows...)
	agentsHeight := lipgloss.Height(agentsBlock)

	// --- 3. LOGOVI (OSTATAK VISINE) ---
	usedHeight := headerHeight + agentsHeight
	logAreaHeight := m.Height - usedHeight - 1 // -1 margina
	
	if logAreaHeight < 5 { logAreaHeight = 5 } // Minimum

	halfWidth := (m.Width / 2) - 2

	// Render funkcija za logove
	renderLogPanel := func(title string, logs []string, style lipgloss.Style, isDebug bool) string {
		contentHeight := logAreaHeight - 2 // Odbijamo border
		
		// Uzimamo zadnje poruke koje stanu
		var lines []string
		start := 0
		if len(logs) > contentHeight {
			start = len(logs) - contentHeight
		}
		
		// Čišćenje i formatiranje linija
		for _, l := range logs[start:] {
			// Odreži preduge linije da ne razbiju layout
			cleaned := Truncate(l, halfWidth-4)
			lines = append(lines, cleaned)
		}
		
		// Popuna prazninom
		for len(lines) < contentHeight {
			lines = append(lines, "")
		}

		body := strings.Join(lines, "\n")
		
		headerColor := ColorCRTGreen
		if isDebug { headerColor = ColorDim }

		headerTxt := lipgloss.NewStyle().Foreground(headerColor).Bold(true).Render(title)
		
		return style.
			Width(halfWidth).
			Height(logAreaHeight).
			Render(fmt.Sprintf("%s\n%s", headerTxt, body))
	}

	activityPanel := renderLogPanel("[ DNEVNIK RADA ]", m.ActivityLogs, ActivityLogStyle, false)
	debugPanel := renderLogPanel("[ SYSTEM DEBUG ]", m.DebugLogs, DebugLogStyle, true)

	logsRow := lipgloss.JoinHorizontal(lipgloss.Top, activityPanel, debugPanel)

	// --- FINAL ---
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

// Truncate pazi da string ne pređe max duljinu i miče nove redove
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
