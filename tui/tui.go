package tui

import tea "github.com/charmbracelet/bubbletea"

func (m model) Init() tea.Cmd {
	return tea.Batch(m.dashboard.spinner.Tick, loadStats(m.app, m.budget))
}

func (m model) View() string {
	switch m.state {
	case stateDashboard:
		return renderDashboard(m)
	case stateDealer:
		return renderDealer(m)
	case stateVehicle:
		return renderVehicle(m)
	case stateScrape:
		return renderScrape(m)
	case stateSearch:
		return renderSearch(m)
	default:
		return "unknown state"
	}
}
