package tui

import "github.com/charmbracelet/lipgloss"

// Boje Sustava (Retro-Terminal)
var (
	ColorGreen  = lipgloss.Color("#00FF00") // Iskra Zelena (Idle)
	ColorYellow = lipgloss.Color("#FFD700") // Upozorenje (Comm)
	ColorBlue   = lipgloss.Color("#00BFFF") // Rad (Processing)
	ColorRed    = lipgloss.Color("#FF0000") // Greška (Error)
	ColorGray   = lipgloss.Color("#666666") // Inactive
	ColorDark   = lipgloss.Color("#1a1a1a") // Pozadina
)

// Stilovi Okvira
var (
	// Glavni kontejner
	AppStyle = lipgloss.NewStyle().
		Padding(1, 2).
		Foreground(ColorGreen)

	// Zaglavlje
	HeaderStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(ColorGreen).
		Padding(0, 1).
		Bold(true)

	// Kutija Agenta (Osnovna)
	AgentBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorGray).
		Padding(0, 1).
		Width(30).
		Height(6)

	// Log Panel
	LogBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(ColorGray).
		Padding(0, 1).
		Width(94). // 3 agenta * 30 + margine
		Height(8)
)

// Helper za statusnu boju
func GetStatusColor(status string) lipgloss.Color {
	switch status {
	case "MIROVANJE":
		return ColorGreen
	case "KOMUNIKACIJA":
		return ColorYellow
	case "RAD":
		return ColorBlue
	case "GREŠKA":
		return ColorRed
	default:
		return ColorGray
	}
}
