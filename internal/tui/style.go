package tui

import "github.com/charmbracelet/lipgloss"

// --- PALETA BOJA (ISKRA DELTA 80s) ---
var (
	ColorCRTGreen   = lipgloss.Color("#33FF33") // Glavna boja (Terminal Zelena)
	ColorCRTAmber   = lipgloss.Color("#FFB000") // Upozorenja (Jantarna)
	ColorCRTBlue    = lipgloss.Color("#00CCFF") // Procesiranje (Cijan)
	ColorCRTRed     = lipgloss.Color("#FF3333") // Greške/Alarm
	ColorDim        = lipgloss.Color("#444444") // Neaktivno/Sivo
	ColorBackground = lipgloss.Color("#000000") // Crna pozadina
	ColorText       = lipgloss.Color("#DDDDDD") // Običan tekst
)

// --- STILOVI OKVIRA ---

var (
	// Glavni naslov (Invertirane boje)
	TitleStyle = lipgloss.NewStyle().
		Foreground(ColorBackground).
		Background(ColorCRTGreen).
		Bold(true).
		Padding(0, 1)

	// Statusna traka (Uptime)
	StatusBarStyle = lipgloss.NewStyle().
		Foreground(ColorCRTGreen).
		Padding(0, 1)

	// Okvir za Agente (Gornji red)
	AgentBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorDim).
		Padding(0, 1).
		MarginRight(1) // Razmak između kućica

	// Okvir za "Dnevnik Rada" (Javni logovi - Lijevo dolje)
	ActivityLogStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(ColorCRTGreen). // Svijetli okvir jer je bitno
		Padding(0, 1)

	// Okvir za "Debug Konzolu" (Sirovi logovi - Desno dolje)
	DebugLogStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(ColorDim). // Tamniji okvir
		Foreground(ColorDim).       // Tamniji tekst da ne smeta
		Padding(0, 1)
)

// Helper za statusne boje
func GetStatusColor(status string) lipgloss.Color {
	switch status {
	case "MIROVANJE":
		return ColorCRTGreen
	case "KOMUNIKACIJA":
		return ColorCRTAmber
	case "RAD":
		return ColorCRTBlue
	case "GREŠKA", "ALARM":
		return ColorCRTRed
	default:
		return ColorDim
	}
}
