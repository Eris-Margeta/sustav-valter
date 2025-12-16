package tui

import "github.com/charmbracelet/lipgloss"

// --- PALETA BOJA (V4.5 COMMAND CENTER) ---
var (
	ColorCRTGreen   = lipgloss.Color("#33FF33")
	ColorCRTAmber   = lipgloss.Color("#FFB000")
	ColorCRTBlue    = lipgloss.Color("#00CCFF")
	ColorCRTRed     = lipgloss.Color("#FF3333")
	ColorMagenta    = lipgloss.Color("#FF00FF")
	ColorDim        = lipgloss.Color("#444444")
	ColorDarkGray   = lipgloss.Color("#1a1a1a")
	ColorBackground = lipgloss.Color("#000000")
	ColorText       = lipgloss.Color("#DDDDDD")
	ColorHighlight  = lipgloss.Color("#EEEEEE")
)

// --- STILOVI OKVIRA I TABOVA ---

var (
	// Glavni naslov
	TitleStyle = lipgloss.NewStyle().
		Foreground(ColorBackground).
		Background(ColorCRTBlue).
		Bold(true).
		Padding(0, 1)

	// Statusna traka (Faza i Energija)
	StatusBarStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(ColorDim).
		Padding(0, 1)

	// Tabovi (Navigacija)
	TabStyle = lipgloss.NewStyle().
		Foreground(ColorDim).
		Padding(0, 1)

	ActiveTabStyle = lipgloss.NewStyle().
		Foreground(ColorBackground).
		Background(ColorCRTGreen).
		Bold(true).
		Padding(0, 1)

	// --- KOMUNIKACIJA (CHAT) ---

	// Lijevi panel (Lista agenata)
	AgentListStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorDim).
		Width(25).
		MarginRight(1)

	SelectedAgentStyle = lipgloss.NewStyle().
		Foreground(ColorCRTGreen).
		Bold(true).
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(ColorCRTGreen).
		PaddingLeft(1)

	UnselectedAgentStyle = lipgloss.NewStyle().
		Foreground(ColorText).
		PaddingLeft(2)

	// Desni panel (Sadržaj chata)
	ChatWindowStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorDim).
		Padding(0, 1)

	// Input polje
	InputBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorCRTBlue).
		Padding(0, 1).
		MarginTop(0)

	// --- NADZORNA PLOČA (OVERWATCH) ---

	AgentCardStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		MarginRight(1).
		MarginBottom(1)

	LogTitleStyle = lipgloss.NewStyle().
		Foreground(ColorCRTAmber).
		Bold(true).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(ColorDim).
		MarginBottom(1)

	// --- NOVO (V4.5): KADROVSKA SLUŽBA (F5) ---

	ProfileTitleStyle = lipgloss.NewStyle().
		Foreground(ColorMagenta).
		Bold(true).
		Underline(true).
		MarginBottom(1)

	ProfileLabelStyle = lipgloss.NewStyle().
		Foreground(ColorText).
		Bold(true).
		Width(15) // Fiksna širina za poravnanje

	ProfileValueStyle = lipgloss.NewStyle().
		Foreground(ColorCRTGreen)

	ProfileStavoviStyle = lipgloss.NewStyle().
		Foreground(ColorCRTAmber).
		Italic(true).
		PaddingLeft(2)
)

// Helperi za boje
func GetStatusColor(status string) lipgloss.Color {
	switch status {
	case "MIROVANJE", "ČEKANJE":
		return ColorDim
	case "KOMUNIKACIJA":
		return ColorCRTAmber
	case "RAD":
		return ColorCRTBlue
	case "HIBERNACIJA":
		return ColorCRTRed
	case "REVIZIJA":
		return ColorMagenta
	default:
		return ColorCRTGreen
	}
}

func GetEnergyColor(percent float64) lipgloss.Color {
	if percent > 0.5 {
		return ColorCRTGreen
	} else if percent > 0.2 {
		return ColorCRTAmber
	}
	return ColorCRTRed
}
