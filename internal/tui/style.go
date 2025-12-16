package tui

import "github.com/charmbracelet/lipgloss"

// --- PALETA BOJA (ISKRA DELTA 80s) ---
var (
	ColorCRTGreen   = lipgloss.Color("#33FF33") 
	ColorCRTAmber   = lipgloss.Color("#FFB000") 
	ColorCRTBlue    = lipgloss.Color("#00CCFF") 
	ColorCRTRed     = lipgloss.Color("#FF3333") 
	ColorDim        = lipgloss.Color("#444444") 
	ColorBackground = lipgloss.Color("#000000") 
	ColorText       = lipgloss.Color("#DDDDDD") 
)

// --- STILOVI OKVIRA ---

var (
	// Glavni naslov
	TitleStyle = lipgloss.NewStyle().
		Foreground(ColorBackground).
		Background(ColorCRTGreen).
		Bold(true).
		Padding(0, 1)

	// Statusna traka
	StatusBarStyle = lipgloss.NewStyle().
		Foreground(ColorCRTGreen).
		Padding(0, 1)
		
	// NOVO: Stil za Energy Bar
	EnergyLabelStyle = lipgloss.NewStyle().
		Foreground(ColorCRTAmber).
		Bold(true).
		MarginRight(1)

	AgentBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorDim).
		Padding(0, 1).
		MarginRight(1)

	ActivityLogStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(ColorCRTGreen). 
		Padding(0, 1)

	DebugLogStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(ColorDim). 
		Foreground(ColorDim).       
		Padding(0, 1)
)

func GetStatusColor(status string) lipgloss.Color {
	switch status {
	case "MIROVANJE":
		return ColorDim // Sada je mirovanje sivo (ne troši energiju)
	case "KOMUNIKACIJA":
		return ColorCRTAmber
	case "RAD", "UČENJE", "ANALIZA": // Aktivna stanja
		return ColorCRTBlue
	case "HIBERNACIJA":
		return ColorCRTRed
	default:
		return ColorCRTGreen
	}
}

// GetEnergyColor vraća boju ovisno o postotku energije
func GetEnergyColor(percent float64) lipgloss.Color {
	if percent > 0.5 {
		return ColorCRTGreen
	} else if percent > 0.2 {
		return ColorCRTAmber
	}
	return ColorCRTRed
}
