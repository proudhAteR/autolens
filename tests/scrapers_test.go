package tests

import (
	"strings"
	"testing"

	"market/models"
	"market/scrapers"
)

func TestScrapersScrapeHTMLD2C(t *testing.T) {
	target := models.CrawlTarget{
		Name:    "honda-sorel-tracy",
		URL:     "https://dealer.test/used/search.html",
		Scraper: models.ScraperD2C,
	}
	report, err := scrapers.ScrapeHTML(target, 15000, `
		<ul>
			<li class="carBoxWrapper" data-carid="abc123">
				<a class="carTitle" href="/vehicle/abc123">Details</a>
				<span class="divMake">Honda</span>
				<span class="divModelYear">2018 Civic</span>
				<span class="divTrim">LX Sedan</span>
				<span class="dollarsigned p-base">12,995</span>
				<span class="s-desc">Auto., Ext: Blue, 88,001 KM</span>
				<div id="info-tooltip-abc123">
					<div class="box-lc"><span>Stock:</span><span>STK123</span></div>
					<div class="box-lc"><span>Engine:</span><span>2.0L I4</span></div>
					<div class="box-lc"><span>Drive train:</span><span>FWD</span></div>
					<div class="box-lc"><span>Fuel:</span><span>Gas</span></div>
				</div>
				<input name="vehicledata" data-vin="VIN123" data-stock-number="IGNORED" data-trim="LX" />
				<a href="/payment/calculator">Finance from $80</a>
			</li>
			<li class="carBoxWrapper" data-carid="abc123">
				<span class="dollarsigned p-base">9,000</span>
			</li>
			<li class="carBoxWrapper" data-carid="over-budget">
				<span class="divMake">Honda</span>
				<span class="divModelYear">2021 Accord</span>
				<span class="dollarsigned p-base">22,000</span>
			</li>
		</ul>
	`)
	if err != nil {
		t.Fatalf("scrape html: %v", err)
	}
	if report.TotalCount != 2 {
		t.Fatalf("TotalCount = %d, want 2", report.TotalCount)
	}
	if len(report.Vehicles) != 1 {
		t.Fatalf("len(Vehicles) = %d, want 1", len(report.Vehicles))
	}

	v := report.Vehicles[0]
	if v.VIN != "VIN123" || v.Stock != "STK123" {
		t.Fatalf("identity fields = VIN %q stock %q", v.VIN, v.Stock)
	}
	if v.Make != "Honda" || v.Model != "Civic" || v.Trim != "LX Sedan" || v.Year != 2018 {
		t.Fatalf("vehicle name fields not parsed: %+v", v)
	}
	if v.Price != 12995 || v.KM != 88001 {
		t.Fatalf("price/km = %.0f/%.0f, want 12995/88001", v.Price, v.KM)
	}
	if v.Transmission != "Automatic" || v.Color != "Blue" || v.Drivetrain != "FWD" {
		t.Fatalf("detail fields not parsed: %+v", v)
	}
	if v.URL != "https://dealer.test/vehicle/abc123" {
		t.Fatalf("URL = %q", v.URL)
	}
}

func TestScrapersScrapeHTMLSM360(t *testing.T) {
	target := models.CrawlTarget{
		Name:    "paille-chrysler",
		URL:     "https://dealer.test/en/used-inventory",
		Scraper: models.ScraperSM360,
	}
	report, err := scrapers.ScrapeHTML(target, 15000, `
		<article class="inventory-list-layout-alpha">
			<a class="inventory-list-layout-alpha__preview-name" href="/inventory/one">2022 Jeep Wrangler</a>
			<div class="inventory-list-layout-alpha__model-trim">4xe Unlimited</div>
			<div class="vehicle-cash-purchase-selling-price__value">$13,500</div>
			<div class="inventory-list-layout-alpha__vin"><span>VIN</span><span>VINSM360</span></div>
			<div>12,300 KM Plug-in Hybrid AWD</div>
		</article>
	`)
	if err != nil {
		t.Fatalf("scrape html: %v", err)
	}
	if report.TotalCount != 1 {
		t.Fatalf("TotalCount = %d, want 1", report.TotalCount)
	}
	if len(report.Vehicles) != 1 {
		t.Fatalf("len(Vehicles) = %d, want 1", len(report.Vehicles))
	}

	v := report.Vehicles[0]
	if v.VIN != "VINSM360" || v.URL != "https://dealer.test/inventory/one" {
		t.Fatalf("identity fields not parsed: %+v", v)
	}
	if v.Fuel != "PHEV" {
		t.Fatalf("Fuel = %q, want PHEV", v.Fuel)
	}
	if v.Drivetrain != "AWD" || v.KM != 12300 || v.Price != 13500 {
		t.Fatalf("detail fields not parsed: %+v", v)
	}
}

func TestScrapersScrapeReturnsVisitError(t *testing.T) {
	_, err := scrapers.Scrape(models.CrawlTarget{
		Name:    "broken",
		URL:     "not a valid url",
		Scraper: models.ScraperD2C,
	}, 15000)
	if err == nil {
		t.Fatal("Scrape returned nil error for invalid URL")
	}
	if !strings.Contains(err.Error(), "visit") {
		t.Fatalf("error = %q, want visit error", err.Error())
	}
}
