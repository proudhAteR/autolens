package scrapers

import "market/models"

// DefaultTargets is intentionally configuration-only. If a new dealer uses an
// existing platform, adding it should mean adding a row here rather than editing
// parser logic. Add a new ScraperKind only when the dealer's inventory HTML is
// from a different platform.
var DefaultTargets = []models.CrawlTarget{
	{Name: "olivier-hyundai", URL: "https://www.olivierhyundaisoreltracy.com/used/search.html", Scraper: models.ScraperD2C},
	{Name: "olivier-kia", URL: "https://www.olivierkiasoreltracy.com/used/search.html", Scraper: models.ScraperD2C},
	{Name: "pierre-lefebvre-toyota", URL: "https://www.lefebvre-toyota.ca/used/search.html", Scraper: models.ScraperD2C},
	{Name: "volkswagen-sorel-tracy", URL: "https://www.vwsoreltracy.ca/used/search.html", Scraper: models.ScraperD2C},
	{Name: "sorel-tracy-mitsubishi", URL: "https://www.soreltracymitsubishi.ca/used/search.html", Scraper: models.ScraperD2C},
	{Name: "sorel-tracy-nissan", URL: "https://www.soreltracynissan.ca/used/search.html", Scraper: models.ScraperD2C},
	{Name: "sorel-tracy-ford", URL: "https://www.sorel-tracyford.ca/used/search.html", Scraper: models.ScraperD2C},
	{Name: "honda-sorel-tracy", URL: "https://www.hondasoreltracy.com/used/search.html", Scraper: models.ScraperD2C},
	{Name: "paille-chrysler", URL: "https://www.paillejeepdodge.com/en/used-inventory", Scraper: models.ScraperSM360},
	{Name: "paille-gm", URL: "https://www.gmpaillesorel.com/en/used-inventory", Scraper: models.ScraperSM360},
}
