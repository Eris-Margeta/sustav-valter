package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- MODEL PODATAKA ---

type Agent struct {
	Name   string
	Role   string
	Status string // MIROVANJE, KOMUNIKACIJA, RAD, GREŠKA
	Action string // Kratki opis što radi
}

type Model struct {
	StartTime time.Time
	Agents    []Agent
	Logs      []string
	Quitting  bool
}

// TickMsg je poruka koju šalje tajmer svake sekunde
type TickMsg time.Time

// InitialModel definira početno stanje
func InitialModel() Model {
	return Model{
		StartTime: time.Now(),
		Agents: []Agent{
			{Name: "BRANIMIR", Role: "UPRAVA", Status: "MIROVANJE", Action: "Čeka izvještaje..."},
			{Name: "MILKA", Role: "FINANCIJE", Status: "MIROVANJE", Action: "Sustav spreman."},
			{Name: "INŽENJER", Role: "TEHNIKA", Status: "MIROVANJE", Action: "Sustav spreman."},
		},
		Logs: []string{
			"[SYSTEM] Pokretanje sučelja...",
			"[SYSTEM] Agenti učitani.",
			"[SYSTEM] Veza s TFS uspostavljena.",
		},
	}
}

// --- BUBBLETEA METODE ---

func (m Model) Init() tea.Cmd {
	// Pokreće 'otkucaje srca' (svaku sekundu)
	return doTick()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	
	// Izlaz na Ctrl+C
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			m.Quitting = true
			return m, tea.Quit
		}

	// Otkucaj sata (Ovdje ćemo kasnije staviti provjeru datoteka!)
	case TickMsg:
		// Simulacija aktivnosti (DEMO MODE) - Maknuti kasnije
		// Ovo služi samo da vidiš kako boje rade
		seconds := time.Since(m.StartTime).Seconds()
		if int(seconds)%10 == 0 {
			m.Agents[0].Status = "RAD"
			m.Agents[0].Action = "Analiza tržišta..."
			m.Logs = append(m.Logs, fmt.Sprintf("[%s] Branimir započinje analizu.", time.Now().Format("15:04:05")))
		} else if int(seconds)%10 == 5 {
			m.Agents[0].Status = "MIROVANJE"
			m.Agents[0].Action = "Čeka izvještaje..."
		}

		// Održavanje veličine loga
		if len(m.Logs) > 7 {
			m.Logs = m.Logs[1:]
		}

		return m, doTick()
	}

	return m, nil
}

func (m Model) View() string {
	if m.Quitting {
		return "Sustav Valter isključen.\n"
	}

	// 1. HEADER (Naslov + Uptime)
	uptime := time.Since(m.StartTime).Round(time.Second)
	header := HeaderStyle.Render(fmt.Sprintf(" SUSTAV V.A.L.T.E.R. - OPERATIVNI MOD | UPTIME: %s ", uptime.String()))

	// 2. AGENT GRID
	var agentBoxes []string
	for _, agent := range m.Agents {
		// Odredi boju okvira ovisno o statusu
		color := GetStatusColor(agent.Status)
		style := AgentBoxStyle.Copy().BorderForeground(color)

		content := fmt.Sprintf(
			"\n%s\n%s\n\nSTATUS: %s\n> %s",
			lipgloss.NewStyle().Bold(true).Foreground(color).Render(agent.Name),
			lipgloss.NewStyle().Faint(true).Render(agent.Role),
			lipgloss.NewStyle().Foreground(color).Render(agent.Status),
			Truncate(agent.Action, 25),
		)
		agentBoxes = append(agentBoxes, style.Render(content))
	}
	
	// Spoji agente horizontalno
	agentsRow := lipgloss.JoinHorizontal(lipgloss.Top, agentBoxes...)

	// 3. LOG PANEL
	logContent := strings.Join(m.Logs, "\n")
	logPanel := LogBoxStyle.Render(fmt.Sprintf("SISTEMSKI DNEVNIK:\n%s", logContent))

	// 4. FOOTER
	footer := lipgloss.NewStyle().Faint(true).Render(" Pritisni 'q' ili 'ctrl+c' za gašenje servisa.")

	// FINAL LAYOUT
	return AppStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			header,
			"\n",
			agentsRow,
			"\n",
			logPanel,
			"\n",
			footer,
		),
	)
}

// --- Helpers ---

func doTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

func Truncate(s string, max int) string {
	if len(s) > max {
		return s[:max-3] + "..."
	}
	return s
}

// Start pokreće TUI
func Start() error {
	p := tea.NewProgram(InitialModel())
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}
