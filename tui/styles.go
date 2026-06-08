package tui

import "github.com/charmbracelet/lipgloss"

var (
	ink       = lipgloss.Color("#F8FAFC")
	muted     = lipgloss.Color("#A7B4C8")
	faint     = lipgloss.Color("#6E7D96")
	panelBg   = lipgloss.Color("#101722")
	panelBgHi = lipgloss.Color("#1A2534")
	border    = lipgloss.Color("#2B3749")
	teal      = lipgloss.Color("#2DD4BF")
	cyan      = lipgloss.Color("#38BDF8")
	green     = lipgloss.Color("#22C55E")
	red       = lipgloss.Color("#F87171")
	amber     = lipgloss.Color("#F59E0B")
	violet    = lipgloss.Color("#A78BFA")
)

var (
	pageStyle = lipgloss.NewStyle().
			Padding(1, 2)

	appTitle = lipgloss.NewStyle().
			Background(teal).
			Foreground(lipgloss.Color("#061318")).
			Bold(true).
			Padding(0, 1)

	topLine = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(border)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(border).
			Background(panelBg).
			Padding(1, 2)

	metricLabel = lipgloss.NewStyle().
			Foreground(muted).
			Bold(true)

	metricValue = lipgloss.NewStyle().
			Foreground(ink).
			Bold(true)

	metricNote = lipgloss.NewStyle().
			Foreground(faint)

	colHdr = lipgloss.NewStyle().
		Foreground(teal).
		Bold(true)

	selectedRow = lipgloss.NewStyle().
			Background(panelBgHi).
			Foreground(ink).
			Bold(true)

	normalRow = lipgloss.NewStyle().
			Foreground(ink)

	dimText = lipgloss.NewStyle().
		Foreground(faint)

	errText = lipgloss.NewStyle().
		Foreground(red).
		Bold(true)

	okText = lipgloss.NewStyle().
		Foreground(green).
		Bold(true)

	labelStyle = lipgloss.NewStyle().
			Foreground(muted).
			Width(14)

	valueStyle = lipgloss.NewStyle().
			Foreground(ink)

	subtitle = lipgloss.NewStyle().
			Foreground(teal).
			Bold(true)

	favActive   = lipgloss.NewStyle().Foreground(amber)
	favInactive = lipgloss.NewStyle().Foreground(faint)

	backStyle = lipgloss.NewStyle().
			Foreground(teal).
			Bold(true)

	budgetTag = lipgloss.NewStyle().
			Background(amber).
			Foreground(lipgloss.Color("#1A1200")).
			Bold(true).
			Padding(0, 1)

	softTag = lipgloss.NewStyle().
		Background(panelBgHi).
		Foreground(muted).
		Padding(0, 1)

	numberBadge = lipgloss.NewStyle().
			Background(border).
			Foreground(ink).
			Bold(true).
			Padding(0, 1)

	helpBar = lipgloss.NewStyle().
		Foreground(faint)
)
