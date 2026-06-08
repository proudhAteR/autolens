package reportgen

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"market/models"
	"market/storage"
)

const OutputDir = "reports"

func currentDate() time.Time {
	return time.Now()
}

func formatDate(t time.Time) string {
	return t.Format("02 Jan 2006")
}

func formatPrice(p float64) string {
	return fmt.Sprintf("$%s", commaFormat(int(math.Round(p))))
}

func commaFormat(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for i := len(s); i > 0; i -= 3 {
		start := max(i-3, 0)
		parts = append([]string{s[start:i]}, parts...)
	}
	return strings.Join(parts, ",")
}

func formatKM(km float64) string {
	return fmt.Sprintf("%s km", commaFormat(int(math.Round(km))))
}

func GenerateFromStore(store *storage.Store, budget float64) (string, error) {
	dealers, err := store.Dealers()
	if err != nil {
		return "", fmt.Errorf("get dealers: %w", err)
	}

	var reports []models.DealerReport
	for _, d := range dealers {
		vehicles, err := store.Vehicles(d.ID, budget)
		if err != nil {
			return "", fmt.Errorf("get vehicles for %s: %w", d.Name, err)
		}

		total, err := store.DealerInventoryCount(d.ID)
		if err != nil {
			total = len(vehicles)
		}

		var vList []models.Vehicle
		for _, vr := range vehicles {
			vList = append(vList, models.Vehicle{
				Year:         vr.Year,
				Make:         vr.Make,
				Model:        vr.Model,
				Trim:         vr.Trim,
				Price:        vr.Price,
				KM:           vr.KM,
				Transmission: vr.Transmission,
				Drivetrain:   vr.Drivetrain,
				Engine:       vr.Engine,
				Fuel:         vr.Fuel,
				Color:        vr.Color,
				Stock:        vr.Stock,
				VIN:          vr.VIN,
				Features:     vr.Features,
				URL:          vr.VehicleURL,
				Financing:    vr.Financing,
			})
		}

		dealerInfo := models.DealerInfo{
			Name:      d.Name,
			URL:       d.URL,
			Group:     d.GroupName,
			Location:  d.Location,
			PriceNote: d.PriceNote,
		}

		r := models.DealerReport{
			Dealer:     dealerInfo,
			Date:       currentDate(),
			Budget:     budget,
			Vehicles:   vList,
			TotalCount: total,
		}

		if _, err := GenerateReport(r); err != nil {
			return "", fmt.Errorf("generate report for %s: %w", d.Name, err)
		}

		reports = append(reports, r)
	}

	if err := GenerateMaster(reports); err != nil {
		return "", fmt.Errorf("generate master: %w", err)
	}

	return filepath.Join(OutputDir, "README.md"), nil
}

func GenerateReport(report models.DealerReport) (string, error) {
	if err := os.MkdirAll(OutputDir, 0755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}

	name := strings.NewReplacer(" ", "-", "_", "-", "--", "-").Replace(strings.ToLower(report.Dealer.Name))
	filename := filepath.Join(OutputDir, name+".report.md")

	f, err := os.Create(filename)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	writeReport(f, report)
	return filename, nil
}

func GenerateMaster(reports []models.DealerReport) error {
	f, err := os.Create(filepath.Join(OutputDir, "README.md"))
	if err != nil {
		return fmt.Errorf("create master report: %w", err)
	}
	defer f.Close()

	fmt.Fprintf(f, "# Used Car Inventory Report\n\n")
	fmt.Fprintf(f, "**Generated:** %s\n\n", formatDate(currentDate()))

	if len(reports) > 0 {
		fmt.Fprintf(f, "**Budget:** ≤ %s CAD\n\n", formatPrice(reports[0].Budget))
	}

	fmt.Fprintf(f, "## Dealerships\n\n")
	fmt.Fprintf(f, "| Dealership | Vehicles in Budget | Total Inventory | Report |\n")
	fmt.Fprintf(f, "|------------|-------------------:|----------------:|--------|\n")

	totalInBudget := 0
	totalInventory := 0
	for _, r := range reports {
		title := models.DisplayDealerName(r.Dealer.Name)
		link := strings.NewReplacer(" ", "-", "_", "-", "--", "-").Replace(strings.ToLower(r.Dealer.Name)) + ".report.md"
		fmt.Fprintf(f, "| %s | **%d** | %d | [View](%s) |\n",
			title, len(r.Vehicles), r.TotalCount, link)
		totalInBudget += len(r.Vehicles)
		totalInventory += r.TotalCount
	}

	fmt.Fprintf(f, "\n")
	fmt.Fprintf(f, "| **Total** | **%d** | %d | |\n", totalInBudget, totalInventory)

	fmt.Fprintf(f, "\n---\n\n")
	fmt.Fprintf(f, "Each dealership report contains full details — price brackets, feature lists, VINs, and summary statistics.\n")

	return nil
}

func writeReport(f *os.File, r models.DealerReport) {
	title := models.DisplayDealerName(r.Dealer.Name)
	fmt.Fprintf(f, "# %s — Used Car Inventory Report\n", title)
	fmt.Fprintf(f, "**Date:** %s | **Budget:** ≤ %s CAD\n\n", formatDate(r.Date), formatPrice(r.Budget))

	fmt.Fprintf(f, "## Dealership Info\n")
	fmt.Fprintf(f, "- **Site:** %s\n", r.Dealer.URL)
	if r.Dealer.Location != "" {
		fmt.Fprintf(f, "- **Location:** %s\n", r.Dealer.Location)
	}
	if r.Dealer.Group != "" {
		fmt.Fprintf(f, "- **Group:** %s\n", r.Dealer.Group)
	}
	if r.Dealer.PriceNote != "" {
		fmt.Fprintf(f, "- **Price note:** %s\n", r.Dealer.PriceNote)
	}
	fmt.Fprintf(f, "\n---\n\n")

	sort.Slice(r.Vehicles, func(i, j int) bool {
		return r.Vehicles[i].Price < r.Vehicles[j].Price
	})

	if len(r.Vehicles) == 0 {
		fmt.Fprintf(f, "## Result: ❌ No Vehicles Under %s\n\n", formatPrice(r.Budget))
		fmt.Fprintf(f, "No vehicles found within the budget of %s at this dealership.\n\n", formatPrice(r.Budget))
		fmt.Fprintf(f, "---\n\n")
		writeSummary(f, r)
		return
	}

	fmt.Fprintf(f, "## Vehicles Within Budget (%d found)\n\n", len(r.Vehicles))

	brackets := priceBrackets(r.Vehicles)
	for _, bracket := range brackets {
		fmt.Fprintf(f, "### %s – %s\n", formatPrice(float64(bracket.Min)), formatPrice(float64(bracket.Max)))
		fmt.Fprintf(f, "| Vehicle | Price | KM | Drivetrain | Highlights |\n")
		fmt.Fprintf(f, "|---------|-------|----|------------|------------|\n")

		for _, v := range bracket.Vehicles {
			highlights := buildHighlights(v)
			vehicleLink := fmt.Sprintf("**%s**", models.VehicleDisplayName(v))
			fmt.Fprintf(f, "| %s | %s | %s | %s | %s |\n",
				vehicleLink,
				formatPrice(v.Price),
				formatKM(v.KM),
				v.Drivetrain,
				highlights,
			)
		}
		fmt.Fprintf(f, "\n")
	}

	fmt.Fprintf(f, "---\n\n")

	fmt.Fprintf(f, "## Full Feature Details\n\n")
	for _, v := range r.Vehicles {
		title := fmt.Sprintf("%s — %s", models.VehicleDisplayName(v), formatPrice(v.Price))
		fmt.Fprintf(f, "### %s\n", title)

		details := []string{}
		details = append(details, fmt.Sprintf("- **KM:** %s", formatKM(v.KM)))
		if v.Transmission != "" {
			details = append(details, fmt.Sprintf("**Trans:** %s", v.Transmission))
		}
		if v.Drivetrain != "" {
			details = append(details, "**Drivetrain:** "+v.Drivetrain)
		}
		fmt.Fprintf(f, "%s\n", strings.Join(details, " | "))

		if v.Engine != "" {
			fmt.Fprintf(f, "- **Engine:** %s\n", v.Engine)
		}
		if v.Fuel != "" {
			fmt.Fprintf(f, "- **Fuel:** %s\n", v.Fuel)
		}
		if v.Color != "" {
			fmt.Fprintf(f, "- **Color:** %s\n", v.Color)
		}
		if v.Stock != "" {
			fmt.Fprintf(f, "- **Stock:** %s\n", v.Stock)
		}
		if v.VIN != "" {
			fmt.Fprintf(f, "- **VIN:** %s\n", v.VIN)
		}
		if v.Features != "" {
			fmt.Fprintf(f, "- **Features:** %s\n", v.Features)
		}
		if v.Financing != "" {
			fmt.Fprintf(f, "- **Financing:** %s\n", v.Financing)
		}
		fmt.Fprintf(f, "\n")
	}

	fmt.Fprintf(f, "---\n\n")
	writeSummary(f, r)
}

func writeSummary(f *os.File, r models.DealerReport) {
	fmt.Fprintf(f, "## Summary\n")
	fmt.Fprintf(f, "| Stat | Value |\n")
	fmt.Fprintf(f, "|------|-------|\n")
	fmt.Fprintf(f, "| Total used inventory | %d vehicles |\n", r.TotalCount)
	fmt.Fprintf(f, "| Pass filter (≤%s) | **%d vehicles** |\n", formatPrice(r.Budget), len(r.Vehicles))

	if len(r.Vehicles) > 0 {
		minPrice, maxPrice := r.Vehicles[0].Price, r.Vehicles[0].Price
		bestKM := r.Vehicles[0].KM
		for _, v := range r.Vehicles {
			if v.Price < minPrice {
				minPrice = v.Price
			}
			if v.Price > maxPrice {
				maxPrice = v.Price
			}
			if v.KM < bestKM {
				bestKM = v.KM
			}
		}
		if maxPrice > minPrice {
			fmt.Fprintf(f, "| Price range of qualified | %s – %s |\n", formatPrice(minPrice), formatPrice(maxPrice))
		} else {
			fmt.Fprintf(f, "| Price of qualified | %s |\n", formatPrice(minPrice))
		}
		fmt.Fprintf(f, "| Best km in budget | %s |\n", formatKM(bestKM))
		fmt.Fprintf(f, "| Best price | %s |\n", formatPrice(minPrice))
	}
}

type priceBracket struct {
	Min      int
	Max      int
	Vehicles []models.Vehicle
}

func priceBrackets(vehicles []models.Vehicle) []priceBracket {
	if len(vehicles) == 0 {
		return nil
	}

	bracketSize := 2000
	bracketsMap := make(map[int][]models.Vehicle)
	for _, v := range vehicles {
		b := int(v.Price) / bracketSize * bracketSize
		bracketsMap[b] = append(bracketsMap[b], v)
	}

	var brackets []priceBracket
	for b, vs := range bracketsMap {
		brackets = append(brackets, priceBracket{
			Min:      b,
			Max:      b + bracketSize,
			Vehicles: vs,
		})
	}

	sort.Slice(brackets, func(i, j int) bool {
		return brackets[i].Min < brackets[j].Min
	})

	return brackets
}

func buildHighlights(v models.Vehicle) string {
	var parts []string
	if v.Transmission != "" {
		parts = append(parts, v.Transmission)
	}
	if v.Engine != "" {
		parts = append(parts, v.Engine)
	}
	return strings.Join(parts, ", ")
}
