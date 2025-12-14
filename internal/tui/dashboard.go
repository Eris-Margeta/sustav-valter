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
	// KLJUČNO: Preusmjeravamo fmt.Println iz cijelog sustava u naš monitor
	style.LogHandler = func(tag, msg string) {
		monitor.AddDebugLog(tag, msg)
	}

	return tea.Batch(
		tea.EnterAltScreen, // Ulazak u full-screen mod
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
		// Osvježavanje podataka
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

	// 1. ZAGLAVLJE
	uptime := time.Since(m.StartTime).Round(time.Second)
	title := TitleStyle.Render(" SUSTAV V.A.L.T.E.R. v2.0 ")
	stats := StatusBarStyle.Render(fmt.Sprintf("UPTIME: %s | AGENTS: %d", uptime, len(m.State.Agents)))
	header := lipgloss.JoinHorizontal(lipgloss.Center, title, stats)

	// 2. AGENTI (Gornji dio)
	var agentViews []string
	// Izračunaj širinu kućica da popune ekran
	boxWidth := (m.Width / 3) - 2 
	if boxWidth < 20 { boxWidth = 20 }

	for _, agent := range m.State.Agents {
		color := GetStatusColor(agent.Status)
		boxStyle := AgentBoxStyle.Copy().
			BorderForeground(color).
			Width(boxWidth).
			Height(6)

		content := fmt.Sprintf(
			"%s\n%s\n\nSTATUS: %s\n> %s",
			lipgloss.NewStyle().Bold(true).Foreground(color).Render(agent.Name),
			lipgloss.NewStyle().Faint(true).Foreground(ColorText).Render(agent.Role),
			lipgloss.NewStyle().Foreground(color).Render(agent.Status),
			Truncate(agent.Action, boxWidth-4),
		)
		agentViews = append(agentViews, boxStyle.Render(content))
	}
	agentsRow := lipgloss.JoinHorizontal(lipgloss.Top, agentViews...)

	// 3. LOGOVI (Donji dio - Split Screen)
	headerHeight := lipgloss.Height(header)
	agentsHeight := lipgloss.Height(agentsRow)
	remainingHeight := m.Height - headerHeight - agentsHeight - 2 // -2 za margine
	
	if remainingHeight < 5 { remainingHeight = 5 }

	halfWidth := (m.Width / 2) - 2

	// Lijevi Panel: Dnevnik Rada
	activityContent := "Nema novih aktivnosti."
	if len(m.ActivityLogs) > 0 {
		// Uzmi zadnjih N logova koji stanu
		maxLines := remainingHeight - 3 // -3 zbog naslova panela
		start := len(m.ActivityLogs) - maxLines
		if start < 0 { start = 0 }
		activityContent = strings.Join(m.ActivityLogs[start:], "\n")
	}
	
	// Ručno dodajemo naslov panela (podebljano zeleno)
	activityHeader := lipgloss.NewStyle().Foreground(ColorCRTGreen).Bold(true).Render("[ DNEVNIK RADA ]")
	finalActivityText := fmt.Sprintf("%s\n%s", activityHeader, activityContent)

	activityPanel := ActivityLogStyle.Copy().
		Width(halfWidth).
		Height(remainingHeight).
		Render(finalActivityText)

	// Desni Panel: Debug (Sirovo)
	debugContent := ""
	if len(m.DebugLogs) > 0 {
		maxLines := remainingHeight - 3
		start := len(m.DebugLogs) - maxLines
		if start < 0 { start = 0 }
		debugContent = strings.Join(m.DebugLogs[start:], "\n")
	}

	// Ručno dodajemo naslov panela (dimmed)
	debugHeader := lipgloss.NewStyle().Foreground(ColorDim).Render("[ SYSTEM DEBUG ]")
	finalDebugText := fmt.Sprintf("%s\n%s", debugHeader, debugContent)

	debugPanel := DebugLogStyle.Copy().
		Width(halfWidth).
		Height(remainingHeight).
		Render(finalDebugText)

	logsRow := lipgloss.JoinHorizontal(lipgloss.Top, activityPanel, debugPanel)

	// FINAL LAYOUT
	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		"\n",
		agentsRow,
		"\n",
		logsRow,
	)
}

func doTick() tea.Cmd {
	return tea.Tick(1*time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

func Truncate(s string, max int) string {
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
