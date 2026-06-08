package reports

import (
	"fmt"
	"os"
	"path/filepath"

	"market/models"
	"market/storage"
)

func GenerateFromStore(store *storage.Store, budget float64) (string, error) {
	// Reports are generated from the local database snapshot, not by scraping.
	// That keeps the command fast and makes report output reflect exactly what
	// the TUI is showing for the current budget.
	if err := os.MkdirAll(OutputDir, 0755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}

	dealers, err := store.Dealers()
	if err != nil {
		return "", err
	}

	reports := make([]models.DealerReport, 0, len(dealers))
	for _, dealer := range dealers {
		report, err := buildDealerReport(store, dealer, budget)
		if err != nil {
			return "", err
		}
		if _, err := GenerateReport(report); err != nil {
			return "", err
		}
		reports = append(reports, report)
	}

	if err := GenerateMaster(reports); err != nil {
		return "", err
	}
	return filepath.Join(OutputDir, "README.md"), nil
}

func buildDealerReport(store *storage.Store, dealer models.Dealer, budget float64) (models.DealerReport, error) {
	vehicles, err := store.Vehicles(dealer.ID, budget)
	if err != nil {
		return models.DealerReport{}, fmt.Errorf("load vehicles for %s: %w", dealer.Name, err)
	}

	total, err := store.DealerInventoryCount(dealer.ID)
	if err != nil {
		return models.DealerReport{}, fmt.Errorf("count vehicles for %s: %w", dealer.Name, err)
	}

	return models.DealerReport{
		Dealer: models.DealerInfo{
			Name:      dealer.Name,
			URL:       dealer.URL,
			Group:     dealer.GroupName,
			Location:  dealer.Location,
			PriceNote: dealer.PriceNote,
		},
		Date:       currentDate(),
		Budget:     budget,
		Vehicles:   toReportVehicles(vehicles),
		TotalCount: total,
	}, nil
}

func toReportVehicles(vehicles []models.VehicleRecord) []models.Vehicle {
	result := make([]models.Vehicle, 0, len(vehicles))
	for _, vehicle := range vehicles {
		result = append(result, models.Vehicle{
			Year:         vehicle.Year,
			Make:         vehicle.Make,
			Model:        vehicle.Model,
			Trim:         vehicle.Trim,
			Price:        vehicle.Price,
			KM:           vehicle.KM,
			Transmission: vehicle.Transmission,
			Drivetrain:   vehicle.Drivetrain,
			Engine:       vehicle.Engine,
			Fuel:         vehicle.Fuel,
			Color:        vehicle.Color,
			Stock:        vehicle.Stock,
			VIN:          vehicle.VIN,
			Features:     vehicle.Features,
			URL:          vehicle.VehicleURL,
			Financing:    vehicle.Financing,
		})
	}
	return result
}
