package tui

import (
	"fmt"
	"strings"
	"time"

	"market/models"

	"github.com/charmbracelet/lipgloss"
)

func renderDashboard(m model) string {
	w := contentWidth(m.width)
	if m.dashboard.loading {
		loading := lipgloss.NewStyle().
			Align(lipgloss.Center).
			Width(w).
			Height(maxInt(8, m.height-4)).
			Render(m.dashboard.spinner.View() + " Loading inventory")
		return pageStyle.Width(w).Render(loading)
	}

	sections := []string{
		renderHeader("CAR INVENTORY", budgetTag.Render("Budget "+formatPrice(m.budget)), time.Now().Format("Mon 02 Jan 2006"), w),
	}

	if m.dashboard.err != "" {
		sections = append(sections, panelStyle.Width(w).Render(errText.Render("Error: "+m.dashboard.err)))
	}

	sections = append(sections, renderStats(m, w))
	if m.dashboard.showFav {
		inner := maxInt(24, w-6)
		sub := fmt.Sprintf("%d vehicles", len(m.dashboard.favoriteVehicles))
		sections = append(sections, panelStyle.Width(w).Render(sectionTitle("Favorites", sub, inner)))
		if len(m.dashboard.favoriteVehicles) > 0 {
			sections = append(sections, renderVehicleTable(m.dashboard.favoriteVehicles, m.dashboard.favCursor, w, true))
		} else {
			sections = append(sections, panelStyle.Width(w).Render(dimText.Render("No favorites yet — mark vehicles with [f]")))
		}
	} else if len(m.dashboard.dealers) > 0 {
		sections = append(sections, renderDashboardDealers(m.dashboard.dealers, w))
	}
	if m.status != "" {
		sections = append(sections, renderStatus(m.status, w))
	}
	sections = append(sections, renderFooter("[1-9] select  |  [s] scrape  |  [/] search  |  [r] reports  |  [F] favs  |  [q] quit", w))

	return pageStyle.Render(strings.Join(sections, "\n\n"))
}

func renderStats(m model, width int) string {
	lastVal := m.dashboard.lastScrape
	if lastVal == "" {
		lastVal = "never"
	}

	metrics := []struct {
		label  string
		value  string
		note   string
		accent lipgloss.Color
	}{
		{"In budget", fmt.Sprintf("%d", m.dashboard.totalBudget), "vehicles ready to inspect", amber},
		{"Inventory", fmt.Sprintf("%d", m.dashboard.totalCars), "stored local listings", cyan},
		{"Dealers", fmt.Sprintf("%d", m.dashboard.dealerCount), "active sources", green},
		{"Last scrape", lastVal, "latest inventory update", violet},
	}

	cols := 4
	if width < 100 {
		cols = 2
	}
	if width < 54 {
		cols = 1
	}

	inner := maxInt(24, width-6)
	gap := 3
	metricW := maxInt(18, (inner-gap*(cols-1))/cols)
	rows := []string{sectionTitle("Overview", "current budget and scrape coverage", inner)}

	if width < 90 {
		var compact []string
		for _, metric := range metrics {
			compact = append(compact, metricLabel.Foreground(metric.accent).Render(metric.label)+" "+metricValue.Render(metric.value))
		}
		rows = append(rows, truncateText(strings.Join(compact, "  |  "), inner))
		return panelStyle.Width(width).Render(strings.Join(rows, "\n"))
	}

	for i := 0; i < len(metrics); i += cols {
		blocks := make([]string, 0, cols)
		for j := i; j < minInt(i+cols, len(metrics)); j++ {
			metric := metrics[j]
			block := lipgloss.NewStyle().Width(metricW).Render(lipgloss.JoinVertical(lipgloss.Left,
				metricLabel.Foreground(metric.accent).Render(metric.label),
				metricValue.Render(truncateText(metric.value, metricW)),
				metricNote.Render(truncateText(metric.note, metricW)),
			))
			blocks = append(blocks, block)
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, blocks...))
	}

	return panelStyle.Width(width).Render(strings.Join(rows, "\n"))
}

func renderDashboardDealers(dealers []Dealer, width int) string {
	inner := maxInt(24, width-6)
	rows := []string{
		sectionTitle("Dealerships", "number keys open a source", inner),
		dimText.Render(repeatLine("-", inner)),
	}

	showMeta := width >= 92
	metaW := clampInt(inner/3, 12, 30)
	rowW := maxInt(12, inner)

	for i, d := range dealers {
		badge := numberBadge.Render(fmt.Sprintf("%d", i+1))
		nameW := maxInt(8, rowW-lipgloss.Width(badge)-2)
		line := badge + "  " + truncateText(dealerName(d), nameW)
		if showMeta {
			meta := dealerMeta(d)
			if meta == "" {
				meta = "inventory source"
			}
			nameW = maxInt(8, rowW-lipgloss.Width(badge)-metaW-4)
			left := badge + "  " + truncateText(dealerName(d), nameW)
			right := dimText.Render(truncateText(meta, metaW))
			line = spread(left, right, rowW)
		}
		rows = append(rows, normalRow.Width(rowW).Render(truncateText(line, rowW)))
	}

	return panelStyle.Width(width).Render(strings.Join(rows, "\n"))
}

func renderDealer(m model) string {
	w := contentWidth(m.width)
	title := backStyle.Render("<") + " " + dealerName(m.dealer.dealer)
	meta := dealerMeta(m.dealer.dealer)
	if m.dealer.showFav {
		meta = strings.TrimSpace(meta + "  " + softTag.Render("favorites only"))
	}

	vehicles := filteredDealerVehicles(m.dealer)
	sections := []string{renderHeader(title, "", meta, w)}
	if len(vehicles) == 0 {
		empty := "No vehicles within budget."
		if m.dealer.showFav {
			empty = "No favorites yet. Press [F] to show all."
		}
		sections = append(sections, panelStyle.Width(w).Render(dimText.Render(empty)))
	} else {
		sections = append(sections, renderVehicleTable(vehicles, m.dealer.cursor, w, false))
	}

	if m.status != "" {
		sections = append(sections, renderStatus(m.status, w))
	}
	sections = append(sections, renderFooter("[up/down] nav  |  [enter] details  |  [f] fav  |  [F] filter  |  [/] search  |  [r] reports  |  [esc] back", w))
	return pageStyle.Render(strings.Join(sections, "\n\n"))
}

func renderVehicleContent(v Vehicle, history []PriceHistoryEntry, width int, status string) string {
	w := minInt(maxInt(48, contentWidth(width)), 116)
	fav := favInactive.Render("*")
	if v.IsFavorite {
		fav = favActive.Render("*")
	}
	headerRight := fav
	if v.VehicleURL != "" {
		headerRight = lipgloss.JoinHorizontal(lipgloss.Center, softTag.Render("o open"), " ", fav)
	}

	title := truncateText(vehicleName(v), w-18)
	sections := []string{
		renderHeader(title, budgetTag.Render(formatPrice(v.Price)), headerRight, w),
	}

	detailRows := vehicleDetailRows(v)
	sections = append(sections, panelStyle.Width(w).Render(strings.Join(detailRows, "\n")))

	if v.Features != "" {
		sections = append(sections, panelStyle.Width(w).Render(lipgloss.JoinVertical(lipgloss.Left,
			subtitle.Render("Features"),
			valueStyle.Render(v.Features),
		)))
	}
	if len(history) > 0 {
		sections = append(sections, renderPriceHistory(history, w))
	}
	if status != "" {
		sections = append(sections, dimText.Render(status))
	}

	footer := "[f] favorite  |  [esc] back"
	if v.VehicleURL != "" {
		footer = "[o] open listing  |  " + footer
	}
	sections = append(sections, renderFooter(footer, w))

	return pageStyle.Render(strings.Join(sections, "\n\n"))
}

func renderVehicle(m model) string {
	if !m.vehicle.ready {
		loading := lipgloss.NewStyle().
			Align(lipgloss.Center).
			Width(m.width).
			Height(maxInt(8, m.height-4)).
			Render("Loading vehicle details")
		return pageStyle.Render(loading)
	}
	return m.vehicle.viewport.View()
}

func renderScrape(m model) string {
	w := contentWidth(m.width)
	inner := maxInt(24, w-6)
	doneCount := 0
	for _, s := range m.scrape.statuses {
		if s.status == "done" {
			doneCount++
		}
	}

	rows := []string{
		sectionTitle("Scraping Dealerships", fmt.Sprintf("%d/%d complete", doneCount, len(m.scrape.statuses)), inner),
		dimText.Render(repeatLine("-", inner)),
	}

	for _, s := range m.scrape.statuses {
		rows = append(rows, renderScrapeRow(s, inner))
	}
	rows = append(rows, "")
	if m.scrape.done {
		rows = append(rows, okText.Render("All complete")+"  "+dimText.Render("Press any key to continue."))
	} else {
		rows = append(rows, helpBar.Render("[q] cancel"))
	}

	return pageStyle.Render(panelStyle.Width(w).Render(strings.Join(rows, "\n")))
}

func renderSearch(m model) string {
	w := contentWidth(m.width)
	sections := []string{
		renderHeader("Search Vehicles", "", "type 2+ characters", w),
		panelStyle.Width(w).Render(m.search.input.View()),
	}

	switch {
	case len(m.search.results) > 0:
		sections = append(sections, renderVehicleTable(m.search.results, m.search.cursor, w, true))
	case len(m.search.input.Value()) >= 2:
		sections = append(sections, panelStyle.Width(w).Render(dimText.Render("No results match your search.")))
	default:
		sections = append(sections, panelStyle.Width(w).Render(dimText.Render("Type at least 2 characters to search across all dealers.")))
	}

	sections = append(sections, renderFooter("[up/down] nav  |  [enter] details  |  [esc] back", w))
	return pageStyle.Render(strings.Join(sections, "\n\n"))
}

func vehicleDetailRows(v Vehicle) []string {
	pairs := [][2]string{
		{"KM", formatKM(v.KM)},
		{"Transmission", v.Transmission},
		{"Drivetrain", v.Drivetrain},
		{"Engine", v.Engine},
		{"Fuel", v.Fuel},
		{"Color", v.Color},
		{"Stock", v.Stock},
		{"VIN", v.VIN},
		{"Dealer", v.DealerName},
	}

	rows := make([]string, 0, len(pairs)+1)
	for _, p := range pairs {
		if p[1] != "" {
			rows = append(rows, fmt.Sprintf("%s  %s", labelStyle.Render(p[0]), valueStyle.Render(p[1])))
		}
	}
	if v.VehicleURL != "" {
		rows = append(rows, fmt.Sprintf("%s  %s", labelStyle.Render("Listing"), formatHyperlink(v.VehicleURL, "Open listing")))
	}
	return rows
}

func renderPriceHistory(history []PriceHistoryEntry, width int) string {
	rows := []string{
		subtitle.Render("Price History"),
		dimText.Render(repeatLine("-", maxInt(12, width-6))),
	}
	for _, h := range history {
		rows = append(rows, fmt.Sprintf("%s  %s  %s",
			dimText.Render(h.RecordedAt.Format("02 Jan 2006")),
			formatPrice(h.Price),
			formatKM(h.KM),
		))
	}
	return panelStyle.Width(width).Render(strings.Join(rows, "\n"))
}

func renderScrapeRow(s scrapeStatus, width int) string {
	var mark, info string
	switch s.status {
	case "waiting":
		mark = dimText.Render("o")
		info = dimText.Render("waiting")
	case "scraping":
		mark = accentText("o")
		info = dimText.Render("scraping")
	case "done":
		if s.err != "" {
			mark = errText.Render("x")
			info = errText.Render(s.err)
		} else {
			mark = okText.Render("✓")
			info = fmt.Sprintf("%s  %s",
				okText.Render(fmt.Sprintf("%d in budget", s.budget)),
				dimText.Render(fmt.Sprintf("%d total", s.total)))
		}
	}

	nameW := clampInt(width-28, 16, 34)
	return truncateText(fmt.Sprintf("%s  %-*s  %s", mark, nameW, models.DisplayDealerName(s.name), info), width)
}
