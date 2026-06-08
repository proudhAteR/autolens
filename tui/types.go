package tui

import "market/models"

// App is the boundary between the terminal UI and the rest of the program.
// Keeping it callback-based avoids an import cycle with package main and makes
// each UI action explicit: load data, mutate favorites, scrape, or report.
type App struct {
	Targets          []CrawlTarget
	Stats            func(budget float64) (Stats, error)
	Dealers          func() ([]Dealer, error)
	DealerVehicles   func(dealerID int, budget float64) ([]Vehicle, error)
	VehicleDetail    func(vehicleID int) (Vehicle, []PriceHistoryEntry, error)
	Search           func(query string, budget float64) ([]Vehicle, error)
	ToggleFavorite   func(vehicleID int) error
	FavoriteVehicles func(budget float64) ([]Vehicle, error)
	Scrape           func(target CrawlTarget, budget float64) ScrapeResult
	GenerateReports  func(budget float64) (string, error)
}

type Stats = models.Stats
type CrawlTarget = models.CrawlTarget
type ScrapeResult = models.ScrapeResult
type Dealer = models.Dealer
type Vehicle = models.VehicleRecord
type PriceHistoryEntry = models.PriceHistoryEntry
