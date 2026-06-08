package tui

import (
	"os/exec"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
)

func loadStats(app App, budget float64) tea.Cmd {
	return func() tea.Msg {
		stats, err := app.Stats(budget)
		if err != nil {
			return errorMsg{err: err.Error()}
		}
		dealers, err := app.Dealers()
		if err != nil {
			return errorMsg{err: err.Error()}
		}

		lastStr := "never"
		if !stats.LastScrape.IsZero() {
			lastStr = stats.LastScrape.Format("02 Jan 2006")
		}

		return statsUpdateMsg{
			totalCars:   stats.TotalCars,
			totalBudget: stats.TotalBudget,
			dealerCount: stats.DealerCount,
			lastScrape:  lastStr,
			dealers:     dealers,
		}
	}
}

func runScrapeOne(app App, index int, target CrawlTarget, budget float64) tea.Cmd {
	return func() tea.Msg {
		result := app.Scrape(target, budget)

		return scrapeProgressMsg{
			index:      index,
			dealerName: target.Name,
			total:      result.Total,
			inBudget:   result.InBudget,
			err:        result.Err,
		}
	}
}

func loadDealerVehicles(app App, dealerID int, budget float64) tea.Cmd {
	return func() tea.Msg {
		vehicles, err := app.DealerVehicles(dealerID, budget)
		if err != nil {
			return errorMsg{err: err.Error()}
		}
		return vehiclesMsg{vehicles: vehicles}
	}
}

func loadVehicleDetail(app App, vehicleID int) tea.Cmd {
	return func() tea.Msg {
		v, history, err := app.VehicleDetail(vehicleID)
		if err != nil {
			return errorMsg{err: err.Error()}
		}
		return vehicleDetailMsg{vehicle: v, history: history}
	}
}

func performSearch(app App, query string, budget float64) tea.Cmd {
	return func() tea.Msg {
		results, err := app.Search(query, budget)
		if err != nil {
			return errorMsg{err: err.Error()}
		}
		return searchResultsMsg{query: query, results: results}
	}
}

func generateReports(app App, budget float64) tea.Cmd {
	return func() tea.Msg {
		if app.GenerateReports == nil {
			return reportsMsg{err: "reports are not configured"}
		}
		path, err := app.GenerateReports(budget)
		if err != nil {
			return reportsMsg{err: err.Error()}
		}
		return reportsMsg{path: path}
	}
}

func openListing(rawURL string) tea.Cmd {
	return tea.ExecProcess(openURLCommand(rawURL), func(err error) tea.Msg {
		if err != nil {
			return listingOpenMsg{err: err.Error()}
		}
		return listingOpenMsg{}
	})
}

func loadFavoriteVehicles(app App, budget float64) tea.Cmd {
	return func() tea.Msg {
		vehicles, err := app.FavoriteVehicles(budget)
		if err != nil {
			return errorMsg{err: err.Error()}
		}
		return favoriteVehiclesMsg{vehicles: vehicles}
	}
}

func openURLCommand(rawURL string) *exec.Cmd {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", rawURL)
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL)
	default:
		return exec.Command("xdg-open", rawURL)
	}
}
