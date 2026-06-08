package scrapers

import (
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"market/models"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly"
)

var sm360KmRegex = regexp.MustCompile(`([\d,]+)\s*KM`)

// scrapeSM360 handles the Solutions Medias 360 inventory template. These pages
// expose listings as inventory-list-layout-alpha articles instead of the D2C
// carBoxWrapper cards, which is why SM360 is a separate scraper kind.
func scrapeSM360(target models.CrawlTarget, budget float64) models.DealerReport {
	baseURL, _ := url.Parse(target.URL)
	baseOrigin := ""
	if baseURL != nil {
		baseOrigin = fmt.Sprintf("%s://%s", baseURL.Scheme, baseURL.Host)
	}

	report := models.DealerReport{
		Dealer: models.DealerInfo{
			Name:      target.Name,
			URL:       target.URL,
			Group:     "Groupe Paillé",
			Location:  "Sorel-Tracy, QC",
			PriceNote: "Pre-tax; Quebec TVQ + TPS ≈ 14.975% adds ~$1,200–$2,200",
		},
		Date:   time.Now(),
		Budget: budget,
	}

	var mu sync.Mutex
	vehicleSeen := make(map[string]bool)

	c := colly.NewCollector(
		colly.AllowedDomains(allowedDomains([]models.CrawlTarget{target})...),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"),
	)

	c.OnHTML("article.inventory-list-layout-alpha", func(e *colly.HTMLElement) {
		v := models.Vehicle{}

		e.DOM.Find(".inventory-list-layout-alpha__preview-name").Each(func(_ int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			if href, exists := s.Attr("href"); exists {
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
		e.DOM.Find(".inventory-list-layout-alpha__model-trim").Each(func(_ int, s *goquery.Selection) {
			v.Model = strings.TrimSpace(s.Text())
		})

		e.DOM.Find(".vehicle-cash-purchase-selling-price__value").Each(func(_ int, s *goquery.Selection) {
			priceStr := strings.ReplaceAll(strings.TrimSpace(s.Text()), ",", "")
			priceStr = strings.ReplaceAll(priceStr, "$", "")
			price, err := strconv.ParseFloat(priceStr, 64)
			if err == nil {
				v.Price = price
			}
		})

		e.DOM.Find(".inventory-list-layout-alpha__vin span:last-child").Each(func(_ int, s *goquery.Selection) {
			v.VIN = strings.TrimSpace(s.Text())
		})

		articleText := e.DOM.Text()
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

		mu.Lock()
		report.TotalCount++
		key := v.VIN
		if key == "" {
			key = strings.TrimSpace(e.DOM.Text())
		}
		if vehicleSeen[key] {
			mu.Unlock()
			return
		}
		vehicleSeen[key] = true

		if v.Price > 0 && v.Price <= budget {
			report.Vehicles = append(report.Vehicles, v)
		}
		mu.Unlock()
	})

	c.OnRequest(func(r *colly.Request) {
		log.Printf("Visiting SM360: %s", r.URL.String())
	})

	if err := c.Visit(target.URL); err != nil {
		log.Printf("Error visiting %s: %v", target.URL, err)
		return report
	}
	c.Wait()

	return report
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
	if strings.Contains(lower, "gasoline") || strings.Contains(lower, "gas") {
		return "Gas"
	}
	if strings.Contains(lower, "diesel") {
		return "Diesel"
	}
	if strings.Contains(lower, "hybrid") {
		return "Hybrid"
	}
	if strings.Contains(lower, "electric") {
		return "Electric"
	}
	if strings.Contains(lower, "plug-in hybrid") || strings.Contains(lower, "phev") {
		return "PHEV"
	}
	return ""
}
