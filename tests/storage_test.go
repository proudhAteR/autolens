package tests

import (
	"path/filepath"
	"strings"
	"testing"

	"market/models"
	"market/storage"
)

func newTestStore(t *testing.T) *storage.Store {
	t.Helper()
	store, err := storage.Open(filepath.Join(t.TempDir(), "market.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Fatalf("close store: %v", err)
		}
	})
	return store
}

func TestSaveScrapeGeneratesDistinctKeysForVehiclesWithoutVIN(t *testing.T) {
	store := newTestStore(t)

	err := store.SaveScrape(models.DealerReport{
		Dealer: models.DealerInfo{Name: "fixture-dealer", URL: "https://dealer.test"},
		Budget: 15000,
		Vehicles: []models.Vehicle{
			{Year: 2019, Make: "Honda", Model: "Fit", Price: 10000, URL: "https://dealer.test/fit"},
			{Year: 2020, Make: "Toyota", Model: "Yaris", Price: 11000, URL: "https://dealer.test/yaris"},
		},
	}, models.ScraperD2C)
	if err != nil {
		t.Fatalf("save scrape: %v", err)
	}

	dealers, err := store.Dealers()
	if err != nil {
		t.Fatalf("dealers: %v", err)
	}
	vehicles, err := store.Vehicles(dealers[0].ID, 15000)
	if err != nil {
		t.Fatalf("vehicles: %v", err)
	}
	if len(vehicles) != 2 {
		t.Fatalf("len(vehicles) = %d, want 2", len(vehicles))
	}
	if vehicles[0].VIN == vehicles[1].VIN {
		t.Fatalf("generated VINs should be distinct: %q", vehicles[0].VIN)
	}
	for _, v := range vehicles {
		if !strings.HasPrefix(v.VIN, "generated-") {
			t.Fatalf("VIN %q does not use generated prefix", v.VIN)
		}
	}
}

func TestSaveScrapePriceHistoryOnlyRecordsChanges(t *testing.T) {
	store := newTestStore(t)

	report := models.DealerReport{
		Dealer: models.DealerInfo{Name: "fixture-dealer", URL: "https://dealer.test"},
		Budget: 15000,
		Vehicles: []models.Vehicle{
			{VIN: "VIN1", Year: 2019, Make: "Honda", Model: "Fit", Price: 10000, KM: 50000},
		},
	}
	if err := store.SaveScrape(report, models.ScraperD2C); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if err := store.SaveScrape(report, models.ScraperD2C); err != nil {
		t.Fatalf("second save: %v", err)
	}

	dealers, err := store.Dealers()
	if err != nil {
		t.Fatalf("dealers: %v", err)
	}
	vehicles, err := store.Vehicles(dealers[0].ID, 15000)
	if err != nil {
		t.Fatalf("vehicles: %v", err)
	}
	history, err := store.PriceHistory(vehicles[0].ID)
	if err != nil {
		t.Fatalf("price history: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("history length after duplicate scrape = %d, want 1", len(history))
	}

	report.Vehicles[0].Price = 9500
	if err := store.SaveScrape(report, models.ScraperD2C); err != nil {
		t.Fatalf("changed save: %v", err)
	}
	history, err = store.PriceHistory(vehicles[0].ID)
	if err != nil {
		t.Fatalf("price history after change: %v", err)
	}
	if len(history) != 2 {
		t.Fatalf("history length after price change = %d, want 2", len(history))
	}
}

func TestToggleFavoriteMissingVehicleReturnsError(t *testing.T) {
	store := newTestStore(t)
	if err := store.ToggleFavorite(999); err == nil {
		t.Fatal("ToggleFavorite returned nil for missing vehicle")
	}
}
