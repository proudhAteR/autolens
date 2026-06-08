package models

import (
	"fmt"
	"strings"
	"time"
)

type ScraperKind string

const (
	// ScraperD2C covers dealers using the Dealer.com-style inventory markup.
	// Those pages expose listings as carBoxWrapper nodes under /used/search.html.
	ScraperD2C ScraperKind = "d2c"

	// ScraperSM360 covers dealers on the Solutions Medias 360 inventory platform.
	// Their pages use a different article-based layout, so sharing D2C selectors
	// would make both parsers fragile.
	ScraperSM360 ScraperKind = "sm360"
)

type CrawlTarget struct {
	Name    string
	URL     string
	Scraper ScraperKind
}

type Stats struct {
	TotalCars   int
	TotalBudget int
	DealerCount int
	LastScrape  time.Time
}

type ScrapeResult struct {
	Total    int
	InBudget int
	Err      string
}

// Vehicle is the normalized shape emitted by every scraper. Scrapers should
// fill what the listing page exposes and leave unknown fields empty; storage,
// reports, and the TUI all depend on this common vocabulary.
type Vehicle struct {
	Year         int
	Make         string
	Model        string
	Trim         string
	Price        float64
	KM           float64
	Transmission string
	Drivetrain   string
	Engine       string
	Fuel         string
	Color        string
	Stock        string
	VIN          string
	Features     string
	Category     string
	URL          string
	Financing    string
}

// DealerInfo contains metadata that belongs to the dealership/source rather
// than to an individual listing.
type DealerInfo struct {
	Name      string
	URL       string
	Group     string
	Location  string
	PriceNote string
}

// DealerReport is the unit produced by a scrape. TotalCount tracks the visible
// inventory count from the source, while Vehicles contains the budget-qualified
// subset that should be persisted and reported in detail.
type DealerReport struct {
	Dealer     DealerInfo
	Date       time.Time
	Budget     float64
	Vehicles   []Vehicle
	TotalCount int
}

type Dealer struct {
	ID          int
	Name        string
	DisplayName string
	URL         string
	ScraperType string
	GroupName   string
	Location    string
	PriceNote   string
}

// VehicleRecord is a persisted listing plus database/UI metadata. It
// intentionally differs from Vehicle, which is scraper output before dealer IDs,
// favorite state, and timestamps exist.
type VehicleRecord struct {
	ID           int
	DealerID     int
	VIN          string
	Make         string
	Model        string
	Year         int
	Trim         string
	Price        float64
	KM           float64
	Transmission string
	Drivetrain   string
	Engine       string
	Fuel         string
	Color        string
	Stock        string
	Features     string
	Financing    string
	VehicleURL   string
	IsFavorite   bool
	FirstSeen    time.Time
	LastSeen     time.Time
	DealerName   string
}

type PriceHistoryEntry struct {
	Price      float64
	KM         float64
	RecordedAt time.Time
}

func DisplayDealerName(raw string) string {
	parts := strings.Split(raw, "-")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			result = append(result, strings.ToUpper(p[:1])+p[1:])
		}
	}
	name := strings.Join(result, " ")
	return strings.ReplaceAll(name, "Sorel Tracy", "Sorel-Tracy")
}

func CleanTrim(trim string) string {
	if len(trim) <= 40 {
		return trim
	}
	words := strings.Fields(trim)
	if len(words) > 4 {
		words = words[:4]
	}
	return strings.Join(words, " ")
}

func VehicleDisplayName(v Vehicle) string {
	trim := CleanTrim(v.Trim)
	if trim != "" {
		return fmt.Sprintf("%d %s %s %s", v.Year, v.Make, v.Model, trim)
	}
	return fmt.Sprintf("%d %s %s", v.Year, v.Make, v.Model)
}
