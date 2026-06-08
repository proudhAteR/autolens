package tests

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"market/models"
	"market/reportgen"
)

func TestReportgenWriteMasterSnapshot(t *testing.T) {
	var buf bytes.Buffer
	reports := []models.DealerReport{
		{
			Dealer:     models.DealerInfo{Name: "fixture-dealer"},
			Date:       time.Date(2026, 6, 8, 0, 0, 0, 0, time.UTC),
			Budget:     15000,
			Vehicles:   []models.Vehicle{{VIN: "VIN1"}},
			TotalCount: 3,
		},
	}

	if err := reportgen.WriteMaster(&buf, reports, time.Date(2026, 6, 8, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("write master: %v", err)
	}

	want := `# Used Car Inventory Report

**Generated:** 08 Jun 2026

**Budget:** ≤ $15,000 CAD

## Dealerships

| Dealership | Vehicles in Budget | Total Inventory | Report |
|------------|-------------------:|----------------:|--------|
| Fixture Dealer | **1** | 3 | [View](fixture-dealer.report.md) |

| **Total** | **1** | 3 | |

---

Each dealership report contains full details — price brackets, feature lists, VINs, and summary statistics.
`
	if buf.String() != want {
		t.Fatalf("master output mismatch\nwant:\n%s\ngot:\n%s", want, buf.String())
	}
}

func TestReportgenWriteReportEscapesMarkdownTableCells(t *testing.T) {
	var buf bytes.Buffer
	report := models.DealerReport{
		Dealer: models.DealerInfo{Name: "fixture-dealer", URL: "https://dealer.test"},
		Date:   time.Date(2026, 6, 8, 0, 0, 0, 0, time.UTC),
		Budget: 15000,
		Vehicles: []models.Vehicle{
			{
				Year:         2020,
				Make:         "Honda|Acura",
				Model:        "Civic",
				Trim:         "LX",
				Price:        12000,
				KM:           50000,
				Transmission: "Auto|Manual",
				Drivetrain:   "FWD|AWD",
				Engine:       "2.0L|Turbo",
				VIN:          "VIN1",
			},
		},
		TotalCount: 1,
	}

	if err := reportgen.WriteReport(&buf, report); err != nil {
		t.Fatalf("write report: %v", err)
	}

	body := buf.String()
	for _, want := range []string{
		`**2020 Honda\|Acura Civic LX**`,
		`FWD\|AWD`,
		`Auto\|Manual, 2.0L\|Turbo`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("report output does not contain escaped value %q:\n%s", want, body)
		}
	}
}
