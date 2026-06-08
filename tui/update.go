package tui

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width
		m.search.input.Width = clampInt(msg.Width-16, 24, 64)
		if m.state == stateVehicle && m.vehicle.ready {
			m.vehicle.viewport.Width = maxInt(24, msg.Width-4)
			m.vehicle.viewport.Height = maxInt(8, msg.Height-10)
		}

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keymap.quit):
			return m, tea.Quit
		case key.Matches(msg, m.keymap.help):
			m.help.ShowAll = !m.help.ShowAll
		}

		switch m.state {
		case stateDashboard:
			return updateDashboard(m, msg)
		case stateDealer:
			return updateDealer(m, msg)
		case stateVehicle:
			return updateVehicle(m, msg)
		case stateScrape:
			return updateScrape(m, msg)
		case stateSearch:
			return updateSearch(m, msg)
		}

	case statsUpdateMsg:
		m.dashboard.totalCars = msg.totalCars
		m.dashboard.totalBudget = msg.totalBudget
		m.dashboard.dealerCount = msg.dealerCount
		m.dashboard.lastScrape = msg.lastScrape
		m.dashboard.dealers = msg.dealers
		if m.dashboard.dealerCursor >= len(msg.dealers) {
			m.dashboard.dealerCursor = maxInt(0, len(msg.dealers)-1)
		}
		m.dashboard.loading = false

	case scrapeProgressMsg:
		if m.state != stateScrape {
			return m, nil
		}
		return handleScrapeProgress(m, msg)

	case scrapeDoneMsg:
		m.state = stateDashboard
		m.dashboard.loading = true
		cmds = append(cmds, loadStats(m.app, m.budget))

	case vehiclesMsg:
		m.dealer.vehicles = msg.vehicles
		m.dealer.cursor = 0

	case favoriteVehiclesMsg:
		m.dashboard.favoriteVehicles = msg.vehicles
		if m.dashboard.favCursor >= len(msg.vehicles) {
			m.dashboard.favCursor = maxInt(0, len(msg.vehicles)-1)
		}

	case vehicleDetailMsg:
		m.vehicle.vehicle = msg.vehicle
		m.vehicle.history = msg.history
		m.vehicle.status = ""
		vp := viewport.New(maxInt(24, m.width-4), maxInt(8, m.height-10))
		vp.SetContent(renderVehicleContent(msg.vehicle, msg.history, m.width, m.vehicle.status))
		m.vehicle.viewport = vp
		m.vehicle.ready = true

	case searchResultsMsg:
		if m.state != stateSearch || msg.query != m.search.input.Value() {
			return m, nil
		}
		m.search.results = msg.results
		if m.search.cursor >= len(m.search.results) {
			m.search.cursor = maxInt(0, len(m.search.results)-1)
		}

	case listingOpenMsg:
		if msg.err != "" {
			m.vehicle.status = "Could not open listing: " + msg.err
		} else {
			m.vehicle.status = "Listing opened in your browser."
		}
		refreshVehicleViewport(&m)

	case reportsMsg:
		if msg.err != "" {
			m.status = "Could not generate reports: " + msg.err
		} else {
			m.status = "Reports written to " + msg.path
		}

	case errorMsg:
		m.dashboard.err = msg.err
		m.dashboard.loading = false

	case spinner.TickMsg:
		if m.state == stateDashboard {
			var cmd tea.Cmd
			m.dashboard.spinner, cmd = m.dashboard.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

func updateDashboard(m model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keymap.scrape):
		if len(m.app.Targets) == 0 {
			return m, nil
		}
		m.state = stateScrape
		m.scrape = scrapeModel{
			statuses: make([]scrapeStatus, len(m.app.Targets)),
		}
		cmds := make([]tea.Cmd, 0, len(m.app.Targets))
		for i, t := range m.app.Targets {
			m.scrape.statuses[i] = scrapeStatus{name: t.Name, status: "scraping"}
			cmds = append(cmds, runScrapeOne(m.app, i, t, m.budget))
		}
		return m, tea.Batch(cmds...)

	case key.Matches(msg, m.keymap.search):
		return startSearch(m, stateDashboard)

	case key.Matches(msg, m.keymap.filterFav):
		m.dashboard.showFav = !m.dashboard.showFav
		m.dashboard.favCursor = 0
		if m.dashboard.showFav {
			return m, loadFavoriteVehicles(m.app, m.budget)
		}
		m.dashboard.favoriteVehicles = nil

	case key.Matches(msg, m.keymap.reports):
		m.status = "Generating reports..."
		return m, generateReports(m.app, m.budget)

	case key.Matches(msg, m.keymap.enter):
		if m.dashboard.showFav {
			if len(m.dashboard.favoriteVehicles) > 0 {
				idx := m.dashboard.favCursor
				if idx >= len(m.dashboard.favoriteVehicles) {
					idx = len(m.dashboard.favoriteVehicles) - 1
				}
				v := m.dashboard.favoriteVehicles[idx]
				m.state = stateVehicle
				m.vehicle = vehicleModel{vehicle: v, returnState: stateDashboard}
				return m, loadVehicleDetail(m.app, v.ID)
			}
		} else if len(m.dashboard.dealers) > 0 {
			idx := m.dashboard.dealerCursor
			if idx >= len(m.dashboard.dealers) {
				idx = len(m.dashboard.dealers) - 1
			}
			return selectDealer(m, m.dashboard.dealers[idx])
		}

	case key.Matches(msg, m.keymap.favorite):
		if m.dashboard.showFav && len(m.dashboard.favoriteVehicles) > 0 {
			idx := m.dashboard.favCursor
			if idx >= len(m.dashboard.favoriteVehicles) {
				idx = len(m.dashboard.favoriteVehicles) - 1
			}
			v := m.dashboard.favoriteVehicles[idx]
			if err := m.app.ToggleFavorite(v.ID); err == nil {
				return m, loadFavoriteVehicles(m.app, m.budget)
			}
		}

	default:
		key := msg.String()
		if m.dashboard.showFav {
			switch key {
			case "up", "k":
				if m.dashboard.favCursor > 0 {
					m.dashboard.favCursor--
				}
			case "down", "j":
				if m.dashboard.favCursor < len(m.dashboard.favoriteVehicles)-1 {
					m.dashboard.favCursor++
				}
			}
		} else {
			switch key {
			case "up", "k":
				if m.dashboard.dealerCursor > 0 {
					m.dashboard.dealerCursor--
				}
			case "down", "j":
				if m.dashboard.dealerCursor < len(m.dashboard.dealers)-1 {
					m.dashboard.dealerCursor++
				}
			}
		}
	}

	return m, nil
}

func selectDealer(m model, dealer Dealer) (tea.Model, tea.Cmd) {
	m.state = stateDealer
	m.dealer = dealerModel{dealer: dealer, cursor: 0}
	return m, loadDealerVehicles(m.app, dealer.ID, m.budget)
}

func startSearch(m model, returnState viewState) (tea.Model, tea.Cmd) {
	m.state = stateSearch
	m.search.active = true
	m.search.returnState = returnState
	m.search.input.Focus()
	m.search.input.SetValue("")
	m.search.results = nil
	m.search.cursor = 0
	return m, textinput.Blink
}

func updateDealer(m model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keymap.back):
		m.state = stateDashboard
		return m, loadStats(m.app, m.budget)

	case key.Matches(msg, m.keymap.favorite):
		vehicles := filteredDealerVehicles(m.dealer)
		if len(vehicles) > 0 {
			v := vehicles[m.dealer.cursor]
			if err := m.app.ToggleFavorite(v.ID); err == nil {
				return m, loadDealerVehicles(m.app, m.dealer.dealer.ID, m.budget)
			}
		}

	case key.Matches(msg, m.keymap.filterFav):
		m.dealer.showFav = !m.dealer.showFav
		m.dealer.cursor = 0

	case key.Matches(msg, m.keymap.search):
		return startSearch(m, stateDealer)

	case key.Matches(msg, m.keymap.reports):
		m.status = "Generating reports..."
		return m, generateReports(m.app, m.budget)

	case msg.String() == "up" || msg.String() == "k":
		if m.dealer.cursor > 0 {
			m.dealer.cursor--
		}

	case msg.String() == "down" || msg.String() == "j":
		if m.dealer.cursor < len(filteredDealerVehicles(m.dealer))-1 {
			m.dealer.cursor++
		}

	case key.Matches(msg, m.keymap.enter):
		vehicles := filteredDealerVehicles(m.dealer)
		if len(vehicles) == 0 {
			return m, nil
		}
		v := vehicles[m.dealer.cursor]
		m.state = stateVehicle
		m.vehicle = vehicleModel{vehicle: v, returnState: stateDealer}
		return m, loadVehicleDetail(m.app, v.ID)
	}

	return m, nil
}

func updateVehicle(m model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keymap.back):
		switch m.vehicle.returnState {
		case stateSearch:
			m.state = stateSearch
			m.search.active = true
			m.search.input.Focus()
			return m, textinput.Blink
		case stateDashboard:
			m.state = stateDashboard
			if m.dashboard.showFav {
				return m, loadFavoriteVehicles(m.app, m.budget)
			}
			return m, loadStats(m.app, m.budget)
		default:
			m.state = stateDealer
			return m, loadDealerVehicles(m.app, m.dealer.dealer.ID, m.budget)
		}

	case key.Matches(msg, m.keymap.favorite):
		if err := m.app.ToggleFavorite(m.vehicle.vehicle.ID); err == nil {
			return m, loadVehicleDetail(m.app, m.vehicle.vehicle.ID)
		}

	case key.Matches(msg, m.keymap.open):
		if m.vehicle.vehicle.VehicleURL == "" {
			m.vehicle.status = "No listing URL for this vehicle."
			refreshVehicleViewport(&m)
			return m, nil
		}
		m.vehicle.status = "Opening listing in your browser..."
		refreshVehicleViewport(&m)
		return m, openListing(m.vehicle.vehicle.VehicleURL)
	}

	var cmd tea.Cmd
	m.vehicle.viewport, cmd = m.vehicle.viewport.Update(msg)
	return m, cmd
}

func updateScrape(m model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keymap.quit) || key.Matches(msg, m.keymap.back) {
		m.state = stateDashboard
		return m, loadStats(m.app, m.budget)
	}
	return m, nil
}

func updateSearch(m model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keymap.back):
		m.search.active = false
		m.search.input.Blur()
		switch m.search.returnState {
		case stateDealer:
			m.state = stateDealer
			return m, nil
		default:
			m.state = stateDashboard
			return m, loadStats(m.app, m.budget)
		}

	case key.Matches(msg, m.keymap.enter):
		if len(m.search.results) > 0 {
			v := m.search.results[m.search.cursor]
			m.state = stateVehicle
			m.search.active = false
			m.search.input.Blur()
			m.vehicle = vehicleModel{vehicle: v, returnState: stateSearch}
			return m, loadVehicleDetail(m.app, v.ID)
		}

	case msg.String() == "up":
		if m.search.cursor > 0 {
			m.search.cursor--
		}
		return m, nil

	case msg.String() == "down":
		if m.search.cursor < len(m.search.results)-1 {
			m.search.cursor++
		}
		return m, nil
	}

	before := m.search.input.Value()
	var cmd tea.Cmd
	m.search.input, cmd = m.search.input.Update(msg)
	after := m.search.input.Value()
	if before == after {
		return m, cmd
	}
	m.search.cursor = 0
	if len(after) < 2 {
		m.search.results = nil
		return m, cmd
	}
	return m, tea.Batch(cmd, performSearch(m.app, after, m.budget))
}

func handleScrapeProgress(m model, msg scrapeProgressMsg) (tea.Model, tea.Cmd) {
	if msg.index < 0 || msg.index >= len(m.scrape.statuses) {
		return m, nil
	}

	s := m.scrape.statuses[msg.index]
	if s.status == "done" {
		return m, nil
	}
	s.status = "done"
	s.total = msg.total
	s.budget = msg.inBudget
	s.err = msg.err
	m.scrape.statuses[msg.index] = s

	m.scrape.completed++
	if m.scrape.completed >= len(m.scrape.statuses) {
		m.scrape.done = true
		return m, func() tea.Msg { return scrapeDoneMsg{} }
	}

	return m, nil
}

func refreshVehicleViewport(m *model) {
	if !m.vehicle.ready {
		return
	}
	m.vehicle.viewport.SetContent(renderVehicleContent(m.vehicle.vehicle, m.vehicle.history, m.width, m.vehicle.status))
}

func filteredDealerVehicles(dealer dealerModel) []Vehicle {
	if !dealer.showFav {
		return dealer.vehicles
	}
	favs := make([]Vehicle, 0, len(dealer.vehicles))
	for _, v := range dealer.vehicles {
		if v.IsFavorite {
			favs = append(favs, v)
		}
	}
	return favs
}
