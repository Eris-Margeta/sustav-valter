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

	// --- 1. ZAGLAVLJE (Fiksna visina: cca 2-3 linije) ---
	uptime := time.Since(m.StartTime).Round(time.Second)
	title := TitleStyle.Render(" SUSTAV V.A.L.T.E.R. v2.1 ")
	stats := StatusBarStyle.Render(fmt.Sprintf("UPTIME: %s | AGENTS: %d", uptime, len(m.State.Agents)))
	
	// Spajamo horizontalno
	header := lipgloss.JoinHorizontal(lipgloss.Center, title, "  ", stats)
	// Centriramo cijeli header u širini ekrana
	headerBox := lipgloss.NewStyle().Width(m.Width).Align(lipgloss.Center).Render(header)

	headerHeight := lipgloss.Height(headerBox)

	// --- 2. AGENTI (Fiksna visina: 8 linija) ---
	var agentViews []string
	// Dinamička širina kućica
	cols := 3 
	boxWidth := (m.Width / cols) - 2 
	if boxWidth < 20 { boxWidth = 20 }
	
	// Fiksna visina agent boxa
	agentBoxHeight := 6

	for _, agent := range m.State.Agents {
		color := GetStatusColor(agent.Status)
		boxStyle := AgentBoxStyle.Copy().
			BorderForeground(color).
			Width(boxWidth).
			Height(agentBoxHeight) // Forsiramo visinu

		// Skraćujemo tekst akcije da ne razbije box
		actionText := Truncate(agent.Action, boxWidth*2) // *2 jer može ići u 2 reda

		content := fmt.Sprintf(
			"%s\n%s\n\nSTATUS: %s\n> %s",
			lipgloss.NewStyle().Bold(true).Foreground(color).Render(agent.Name),
			lipgloss.NewStyle().Faint(true).Foreground(ColorText).Render(agent.Role),
			lipgloss.NewStyle().Foreground(color).Render(agent.Status),
			actionText,
		)
		agentViews = append(agentViews, boxStyle.Render(content))
	}
	agentsRow := lipgloss.JoinHorizontal(lipgloss.Top, agentViews...)
	// Centriramo red s agentima
	agentsRowBox := lipgloss.NewStyle().Width(m.Width).Align(lipgloss.Center).Render(agentsRow)
	
	agentsRowHeight := lipgloss.Height(agentsRowBox)

	// --- 3. LOGOVI (Ostatak visine) ---
	// Izračun dostupnog prostora
	usedHeight := headerHeight + agentsRowHeight
	availableHeight := m.Height - usedHeight - 1 // -1 za marginu dolje
	
	if availableHeight < 10 {
		availableHeight = 10 // Minimum da se nešto vidi
	}

	halfWidth := (m.Width / 2) - 2

	// Renderiranje Panela s logovima
	// Funkcija helper koja uzima zadnjih N linija koje stanu u box
	renderLogPanel := func(title string, logs []string, style lipgloss.Style) string {
		// Visina sadržaja (bez bordera)
		contentHeight := availableHeight - 2 
		
		// Uzimamo zadnjih N poruka
		var lines []string
		
		// Ako imamo više logova nego mjesta, uzmi zadnje
		start := 0
		if len(logs) > contentHeight {
			start = len(logs) - contentHeight
		}
		
		lines = logs[start:]
		
		// Popuni prazninom ako fali (da box bude fiksne visine)
		for len(lines) < contentHeight {
			lines = append(lines, "")
		}

		body := strings.Join(lines, "\n")
		
		return style.
			Width(halfWidth).
			Height(availableHeight). // Forsiramo visinu okvira
			Render(fmt.Sprintf("%s\n%s", title, body))
	}

	// Lijevi Panel
	actHeader := lipgloss.NewStyle().Foreground(ColorCRTGreen).Bold(true).Render("[ DNEVNIK RADA ]")
	activityPanel := renderLogPanel(actHeader, m.ActivityLogs, ActivityLogStyle)

	// Desni Panel
	debugHeader := lipgloss.NewStyle().Foreground(ColorDim).Render("[ SYSTEM DEBUG ]")
	debugPanel := renderLogPanel(debugHeader, m.DebugLogs, DebugLogStyle)

	logsRow := lipgloss.JoinHorizontal(lipgloss.Top, activityPanel, debugPanel)

	// --- FINALNO SPAJANJE ---
	return lipgloss.JoinVertical(
		lipgloss.Left,
		headerBox,
		agentsRowBox,
		logsRow,
	)
}

func doTick() tea.Cmd {
	return tea.Tick(1*time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

// Truncate skraćuje string i dodaje ...
func Truncate(s string, max int) string {
	// Zamijeni nove redove razmacima da ne razbije layout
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
