package scrapers

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"market/models"

	"github.com/PuerkitoBio/goquery"
)

var sm360KmRegex = regexp.MustCompile(`([\d,]+)\s*KM`)

// scrapeSM360 handles the Solutions Medias 360 inventory template. These pages
// expose listings as inventory-list-layout-alpha articles instead of the D2C
// carBoxWrapper cards, which is why SM360 is a separate scraper kind.
func scrapeSM360(target models.CrawlTarget, budget float64) (models.DealerReport, error) {
	doc, err := fetchDocument(target)
	if err != nil {
		return newSM360Report(target, budget, time.Now()), err
	}
	return parseSM360Document(doc, target, budget, time.Now()), nil
}

func newSM360Report(target models.CrawlTarget, budget float64, now time.Time) models.DealerReport {
	return models.DealerReport{
		Dealer: models.DealerInfo{
			Name:      target.Name,
			URL:       target.URL,
			Group:     "Groupe Paillé",
			Location:  "Sorel-Tracy, QC",
			PriceNote: "Pre-tax; Quebec TVQ + TPS ≈ 14.975% adds ~$1,200–$2,200",
		},
		Date:   now,
		Budget: budget,
	}
}

func parseSM360Document(doc *goquery.Document, target models.CrawlTarget, budget float64, now time.Time) models.DealerReport {
	report := newSM360Report(target, budget, now)
	baseOrigin := origin(target.URL)
	vehicleSeen := make(map[string]bool)

	doc.Find("article.inventory-list-layout-alpha").Each(func(_ int, article *goquery.Selection) {
		v := models.Vehicle{}

		article.Find(".inventory-list-layout-alpha__preview-name").Each(func(_ int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			if href, exists := listingHref(s); exists {
				v.URL = resolveURL(baseOrigin, href)
			}
			parts := strings.Fields(text)
			if len(parts) >= 2 {
				yr, err := strconv.Atoi(parts[0])
				if err == nil {
					v.Year = yr
				}
				v.Make = strings.Join(parts[1:], " ")
			}
		})
		article.Find(".inventory-list-layout-alpha__model-trim").Each(func(_ int, s *goquery.Selection) {
			v.Model = strings.TrimSpace(s.Text())
		})

		article.Find(".vehicle-cash-purchase-selling-price__value").Each(func(_ int, s *goquery.Selection) {
			priceStr := strings.ReplaceAll(strings.TrimSpace(s.Text()), ",", "")
			priceStr = strings.ReplaceAll(priceStr, "$", "")
			price, err := strconv.ParseFloat(priceStr, 64)
			if err == nil {
				v.Price = price
			}
		})

		article.Find(".inventory-list-layout-alpha__vin span:last-child").Each(func(_ int, s *goquery.Selection) {
			v.VIN = strings.TrimSpace(s.Text())
		})

		articleText := article.Text()
		if m := sm360KmRegex.FindStringSubmatch(articleText); len(m) > 1 {
			kmStr := strings.ReplaceAll(m[1], ",", "")
			km, err := strconv.ParseFloat(kmStr, 64)
			if err == nil {
				v.KM = km
			}
		}

		v.Drivetrain = extractSM360Drivetrain(articleText)
		v.Fuel = extractSM360Fuel(articleText)
		v.Transmission = "Automatic"

		report.TotalCount++
		key := v.VIN
		if key == "" {
			key = strings.TrimSpace(article.Text())
		}
		if vehicleSeen[key] {
			return
		}
		vehicleSeen[key] = true

		if v.Price > 0 && v.Price <= budget {
			report.Vehicles = append(report.Vehicles, v)
		}
	})

	return report
}

func listingHref(s *goquery.Selection) (string, bool) {
	if href, exists := s.Attr("href"); exists {
		return href, true
	}
	return s.Find("a").Attr("href")
}

func extractSM360Drivetrain(text string) string {
	lower := strings.ToLower(text)
	if strings.Contains(lower, "4x4") || strings.Contains(lower, "all wheel drive") || strings.Contains(lower, "awd") {
		return "AWD"
	}
	if strings.Contains(lower, "four-wheel drive") || strings.Contains(lower, "4wd") {
		return "4WD"
	}
	if strings.Contains(lower, "front wheel drive") || strings.Contains(lower, "fwd") {
		return "FWD"
	}
	if strings.Contains(lower, "rear wheel drive") || strings.Contains(lower, "rwd") {
		return "RWD"
	}
	return ""
}

func extractSM360Fuel(text string) string {
	lower := strings.ToLower(text)
	if strings.Contains(lower, "plug-in hybrid") || strings.Contains(lower, "phev") {
		return "PHEV"
	}
	if strings.Contains(lower, "electric") {
		return "Electric"
	}
	if strings.Contains(lower, "hybrid") {
		return "Hybrid"
	}
	if strings.Contains(lower, "diesel") {
		return "Diesel"
	}
	if strings.Contains(lower, "gasoline") || strings.Contains(lower, "gas") {
		return "Gas"
	}
	return ""
}
