package reportgen

import (
	"fmt"
	"io"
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
	return GenerateFromStoreAt(store, budget, currentDate)
}

func GenerateFromStoreAt(store *storage.Store, budget float64, now func() time.Time) (string, error) {
	if now == nil {
		now = currentDate
	}
	generatedAt := now()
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
			Date:       generatedAt,
			Budget:     budget,
			Vehicles:   vList,
			TotalCount: total,
		}

		if _, err := GenerateReport(r); err != nil {
			return "", fmt.Errorf("generate report for %s: %w", d.Name, err)
		}

		reports = append(reports, r)
	}

	if err := GenerateMasterAt(reports, generatedAt); err != nil {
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

	if err := WriteReport(f, report); err != nil {
		return "", fmt.Errorf("write report: %w", err)
	}
	return filename, nil
}

func GenerateMaster(reports []models.DealerReport) error {
	return GenerateMasterAt(reports, currentDate())
}

func GenerateMasterAt(reports []models.DealerReport, generatedAt time.Time) error {
	if err := os.MkdirAll(OutputDir, 0755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	f, err := os.Create(filepath.Join(OutputDir, "README.md"))
	if err != nil {
		return fmt.Errorf("create master report: %w", err)
	}
	defer f.Close()

	if err := WriteMaster(f, reports, generatedAt); err != nil {
		return fmt.Errorf("write master report: %w", err)
	}
	return nil
}

type markdownWriter struct {
	w   io.Writer
	err error
}

func (w *markdownWriter) printf(format string, args ...any) {
	if w.err != nil {
		return
	}
	_, w.err = fmt.Fprintf(w.w, format, args...)
}

func WriteMaster(out io.Writer, reports []models.DealerReport, generatedAt time.Time) error {
	w := markdownWriter{w: out}

	w.printf("# Used Car Inventory Report\n\n")
	w.printf("**Generated:** %s\n\n", formatDate(generatedAt))

	if len(reports) > 0 {
		w.printf("**Budget:** ≤ %s CAD\n\n", formatPrice(reports[0].Budget))
	}

	w.printf("## Dealerships\n\n")
	w.printf("| Dealership | Vehicles in Budget | Total Inventory | Report |\n")
	w.printf("|------------|-------------------:|----------------:|--------|\n")

	totalInBudget := 0
	totalInventory := 0
	for _, r := range reports {
		title := markdownCell(models.DisplayDealerName(r.Dealer.Name))
		link := strings.NewReplacer(" ", "-", "_", "-", "--", "-").Replace(strings.ToLower(r.Dealer.Name)) + ".report.md"
		w.printf("| %s | **%d** | %d | [View](%s) |\n",
			title, len(r.Vehicles), r.TotalCount, link)
		totalInBudget += len(r.Vehicles)
		totalInventory += r.TotalCount
	}

	w.printf("\n")
	w.printf("| **Total** | **%d** | %d | |\n", totalInBudget, totalInventory)

	w.printf("\n---\n\n")
	w.printf("Each dealership report contains full details — price brackets, feature lists, VINs, and summary statistics.\n")

	return w.err
}

func WriteReport(out io.Writer, r models.DealerReport) error {
	w := markdownWriter{w: out}
	title := models.DisplayDealerName(r.Dealer.Name)
	w.printf("# %s — Used Car Inventory Report\n", title)
	w.printf("**Date:** %s | **Budget:** ≤ %s CAD\n\n", formatDate(r.Date), formatPrice(r.Budget))

	w.printf("## Dealership Info\n")
	w.printf("- **Site:** %s\n", r.Dealer.URL)
	if r.Dealer.Location != "" {
		w.printf("- **Location:** %s\n", r.Dealer.Location)
	}
	if r.Dealer.Group != "" {
		w.printf("- **Group:** %s\n", r.Dealer.Group)
	}
	if r.Dealer.PriceNote != "" {
		w.printf("- **Price note:** %s\n", r.Dealer.PriceNote)
	}
	w.printf("\n---\n\n")

	sort.Slice(r.Vehicles, func(i, j int) bool {
		return r.Vehicles[i].Price < r.Vehicles[j].Price
	})

	if len(r.Vehicles) == 0 {
		w.printf("## Result: ❌ No Vehicles Under %s\n\n", formatPrice(r.Budget))
		w.printf("No vehicles found within the budget of %s at this dealership.\n\n", formatPrice(r.Budget))
		w.printf("---\n\n")
		writeSummary(&w, r)
		return w.err
	}

	w.printf("## Vehicles Within Budget (%d found)\n\n", len(r.Vehicles))

	brackets := priceBrackets(r.Vehicles)
	for _, bracket := range brackets {
		w.printf("### %s – %s\n", formatPrice(float64(bracket.Min)), formatPrice(float64(bracket.Max)))
		w.printf("| Vehicle | Price | KM | Drivetrain | Highlights |\n")
		w.printf("|---------|-------|----|------------|------------|\n")

		for _, v := range bracket.Vehicles {
			highlights := buildHighlights(v)
			vehicleLink := fmt.Sprintf("**%s**", markdownCell(models.VehicleDisplayName(v)))
			w.printf("| %s | %s | %s | %s | %s |\n",
				vehicleLink,
				formatPrice(v.Price),
				formatKM(v.KM),
				markdownCell(v.Drivetrain),
				markdownCell(highlights),
			)
		}
		w.printf("\n")
	}

	w.printf("---\n\n")

	w.printf("## Full Feature Details\n\n")
	for _, v := range r.Vehicles {
		title := fmt.Sprintf("%s — %s", models.VehicleDisplayName(v), formatPrice(v.Price))
		w.printf("### %s\n", title)

		details := []string{}
		details = append(details, fmt.Sprintf("- **KM:** %s", formatKM(v.KM)))
		if v.Transmission != "" {
			details = append(details, fmt.Sprintf("**Trans:** %s", v.Transmission))
		}
		if v.Drivetrain != "" {
			details = append(details, "**Drivetrain:** "+v.Drivetrain)
		}
		w.printf("%s\n", strings.Join(details, " | "))

		if v.Engine != "" {
			w.printf("- **Engine:** %s\n", v.Engine)
		}
		if v.Fuel != "" {
			w.printf("- **Fuel:** %s\n", v.Fuel)
		}
		if v.Color != "" {
			w.printf("- **Color:** %s\n", v.Color)
		}
		if v.Stock != "" {
			w.printf("- **Stock:** %s\n", v.Stock)
		}
		if v.VIN != "" {
			w.printf("- **VIN:** %s\n", v.VIN)
		}
		if v.Features != "" {
			w.printf("- **Features:** %s\n", v.Features)
		}
		if v.Financing != "" {
			w.printf("- **Financing:** %s\n", v.Financing)
		}
		w.printf("\n")
	}

	w.printf("---\n\n")
	writeSummary(&w, r)
	return w.err
}

func writeSummary(w *markdownWriter, r models.DealerReport) {
	w.printf("## Summary\n")
	w.printf("| Stat | Value |\n")
	w.printf("|------|-------|\n")
	w.printf("| Total used inventory | %d vehicles |\n", r.TotalCount)
	w.printf("| Pass filter (≤%s) | **%d vehicles** |\n", formatPrice(r.Budget), len(r.Vehicles))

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
			w.printf("| Price range of qualified | %s – %s |\n", formatPrice(minPrice), formatPrice(maxPrice))
		} else {
			w.printf("| Price of qualified | %s |\n", formatPrice(minPrice))
		}
		w.printf("| Best km in budget | %s |\n", formatKM(bestKM))
		w.printf("| Best price | %s |\n", formatPrice(minPrice))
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

func markdownCell(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.TrimSpace(s)
}
