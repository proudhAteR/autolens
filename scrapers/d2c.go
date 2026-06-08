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

var kmRegex = regexp.MustCompile(`([\d,]+)\s*KM`)

// scrapeD2C parses the Dealer.com-style inventory pages used by most targets.
// The selectors are platform-specific, not dealer-specific; that keeps adding
// another D2C dealer to a config change as long as the platform markup holds.
func scrapeD2C(target models.CrawlTarget, budget float64) models.DealerReport {
	baseURL, _ := url.Parse(target.URL)
	baseOrigin := ""
	if baseURL != nil {
		baseOrigin = fmt.Sprintf("%s://%s", baseURL.Scheme, baseURL.Host)
	}

	report := models.DealerReport{
		Dealer: models.DealerInfo{
			Name:      target.Name,
			URL:       target.URL,
			Group:     inferGroup(target.Name),
			Location:  inferLocation(target.Name),
			PriceNote: "Pre-tax; Quebec TVQ + TPS ≈ 14.975% adds ~$1,200–$2,200",
		},
		Date:   time.Now(),
		Budget: budget,
	}

	var mu sync.Mutex
	vehicleIDs := make(map[string]bool)

	c := colly.NewCollector(
		colly.AllowedDomains(allowedDomains([]models.CrawlTarget{target})...),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"),
	)

	c.OnHTML("li.carBoxWrapper", func(e *colly.HTMLElement) {
		carID, exists := e.DOM.Attr("data-carid")
		if !exists || carID == "" {
			return
		}

		mu.Lock()
		if vehicleIDs[carID] {
			mu.Unlock()
			return
		}
		vehicleIDs[carID] = true
		report.TotalCount++
		mu.Unlock()

		v := models.Vehicle{}

		e.DOM.Find("a.carTitle").Each(func(_ int, s *goquery.Selection) {
			if href, exists := s.Attr("href"); exists {
				v.URL = resolveURL(baseOrigin, href)
			}
		})

		e.DOM.Find("span.divMake").Each(func(_ int, s *goquery.Selection) {
			v.Make = strings.TrimSpace(s.Text())
		})
		e.DOM.Find("span.divModelYear").Each(func(_ int, s *goquery.Selection) {
			parts := strings.Fields(strings.TrimSpace(s.Text()))
			if len(parts) >= 2 {
				yr, err := strconv.Atoi(parts[0])
				if err == nil {
					v.Year = yr
				}
				v.Model = strings.Join(parts[1:], " ")
			}
		})
		e.DOM.Find("span.divTrim").Each(func(_ int, s *goquery.Selection) {
			v.Trim = strings.TrimSpace(s.Text())
		})

		e.DOM.Find("span.dollarsigned.p-base").Each(func(_ int, s *goquery.Selection) {
			priceStr := strings.ReplaceAll(strings.TrimSpace(s.Text()), ",", "")
			price, err := strconv.ParseFloat(priceStr, 64)
			if err == nil {
				v.Price = price
			}
		})

		e.DOM.Find("span.s-desc").Each(func(_ int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			if m := kmRegex.FindStringSubmatch(text); len(m) > 1 {
				kmStr := strings.ReplaceAll(m[1], ",", "")
				km, err := strconv.ParseFloat(kmStr, 64)
				if err == nil {
					v.KM = km
				}
			}
			v.Transmission = detectTransmission(text)
			v.Color = extractColor(text)
		})

		tooltipID := fmt.Sprintf("info-tooltip-%s", carID)
		e.DOM.Find("#" + tooltipID).Each(func(_ int, tip *goquery.Selection) {
			tip.Find("div.box-lc").Each(func(_ int, row *goquery.Selection) {
				label := strings.TrimSpace(row.Find("span:first-child").Text())
				value := strings.TrimSpace(row.Find("span:last-child").Text())
				switch {
				case strings.Contains(label, "Stock"):
					v.Stock = value
				case label == "Engine:":
					v.Engine = value
				case strings.Contains(label, "Drive train"):
					v.Drivetrain = value
				case strings.Contains(label, "Fuel"):
					v.Fuel = value
				case strings.Contains(label, "Category"):
					v.Category = value
				case strings.Contains(label, "Transmission"):
					if v.Transmission == "" {
						v.Transmission = value
					}
				}
			})
		})

		e.DOM.Find("input[name=vehicledata]").Each(func(_ int, inp *goquery.Selection) {
			if vin, exists := inp.Attr("data-vin"); exists {
				v.VIN = vin
			}
			if stock, exists := inp.Attr("data-stock-number"); exists && v.Stock == "" {
				v.Stock = stock
			}
			if trim, exists := inp.Attr("data-trim"); exists && v.Trim == "" {
				v.Trim = trim
			}
		})

		e.DOM.Find("a[href*='calculator']").Each(func(_ int, s *goquery.Selection) {
			v.Financing = strings.TrimSpace(s.Text())
		})

		if v.Price > 0 && v.Price <= budget {
			mu.Lock()
			report.Vehicles = append(report.Vehicles, v)
			mu.Unlock()
		}
	})

	c.OnRequest(func(r *colly.Request) {
		log.Printf("Visiting: %s", r.URL.String())
	})

	if err := c.Visit(target.URL); err != nil {
		log.Printf("Error visiting %s: %v", target.URL, err)
		return report
	}
	c.Wait()

	return report
}

func detectTransmission(s string) string {
	lower := strings.ToLower(s)
	if strings.Contains(lower, "auto.") || strings.Contains(lower, "automatique") {
		return "Automatic"
	}
	if strings.Contains(lower, "cvt") {
		return "CVT"
	}
	if strings.Contains(lower, "manual") || strings.Contains(lower, "manuelle") {
		return "Manual"
	}
	return ""
}

func extractColor(s string) string {
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "Ext:") {
			return strings.TrimSpace(part[4:])
		}
	}
	return ""
}

func inferGroup(name string) string {
	groups := map[string]string{
		"honda":           "Groupe RM",
		"nissan":          "Groupe RM",
		"ford":            "Groupe RM",
		"volkswagen":      "Groupe RM",
		"mitsubishi":      "Groupe RM",
		"olivier":         "Groupe Olivier",
		"pierre-lefebvre": "",
		"paille":          "Groupe Paillé",
	}
	for key, group := range groups {
		if strings.Contains(strings.ToLower(name), key) {
			return group
		}
	}
	return ""
}

func inferLocation(name string) string {
	if strings.Contains(strings.ToLower(name), "sorel") {
		return "Sorel-Tracy, QC"
	}
	return ""
}

func resolveURL(baseOrigin, href string) string {
	if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
		return href
	}
	if strings.HasPrefix(href, "/") {
		return baseOrigin + href
	}
	return baseOrigin + "/" + href
}
