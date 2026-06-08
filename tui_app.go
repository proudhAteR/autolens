package main

import (
	"market/reportgen"
	"market/scrapers"
	"market/storage"
	"market/tui"
)

func initApp(store *storage.Store) tui.App {
	return tui.App{
		Targets:          scrapers.DefaultTargets,
		Stats:            store.DashboardStats,
		Dealers:          store.Dealers,
		DealerVehicles:   store.Vehicles,
		Search:           store.SearchVehicles,
		ToggleFavorite:   store.ToggleFavorite,
		FavoriteVehicles: store.FavoriteVehicles,
		VehicleDetail: func(vehicleID int) (tui.Vehicle, []tui.PriceHistoryEntry, error) {
			vehicle, err := store.VehicleByID(vehicleID)
			if err != nil {
				return tui.Vehicle{}, nil, err
			}
			history, err := store.PriceHistory(vehicleID)
			if err != nil {
				return tui.Vehicle{}, nil, err
			}
			return *vehicle, history, nil
		},
		Scrape: func(target tui.CrawlTarget, budget float64) tui.ScrapeResult {
			report, err := scrapers.Scrape(target, budget)
			if err != nil {
				return tui.ScrapeResult{Err: err.Error()}
			}

			errStr := ""
			if err := store.SaveScrape(report, target.Scraper); err != nil {
				errStr = err.Error()
			}
			return tui.ScrapeResult{
				Total:    report.TotalCount,
				InBudget: len(report.Vehicles),
				Err:      errStr,
			}
		},
		GenerateReports: func(budget float64) (string, error) {
			return reportgen.GenerateFromStore(store, budget)
		},
	}
}
