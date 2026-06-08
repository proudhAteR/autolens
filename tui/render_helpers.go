package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"market/models"
)

func contentWidth(width int) int {
	if width <= 0 {
		return 88
	}
	return maxInt(34, width-12)
}

func renderHeader(title, middle, right string, width int) string {
	left := appTitle.Render(truncateText(title, maxInt(8, width-8)))
	if middle != "" {
		left = lipgloss.JoinHorizontal(lipgloss.Center, left, " ", middle)
	}
	return topLine.Width(width).Render(spread(left, dimText.Render(right), width))
}

func renderFooter(text string, width int) string {
	return helpBar.Width(width).Render(truncateText(text, width))
}

func renderStatus(text string, width int) string {
	return softTag.Render(truncateText(text, maxInt(8, width-4)))
}

func sectionTitle(left, right string, width int) string {
	return spread(colHdr.Render(left), dimText.Render(right), width)
}

func renderVehicleTable(vehicles []Vehicle, cursor, width int, includeDealer bool) string {
	inner := maxInt(30, width-6)
	rowW := maxInt(24, inner)
	idxW := 3
	priceW := 11
	kmW := 10
	dealerW := clampInt(rowW/5, 10, 18)
	transW := 8
	favW := 3

	var rows []string
	if includeDealer {
		nameW := maxInt(8, rowW-(idxW+dealerW+priceW+kmW+favW+10))
		rows = append(rows, tableLine(rowW, []int{idxW, nameW, dealerW, priceW, kmW, favW}, "#", "Vehicle", "Dealer", "Price", "KM", "Fav"))
		rows = append(rows, dimText.Render(repeatLine("-", rowW)))
		for i, v := range vehicles {
			line := tableLine(rowW, []int{idxW, nameW, dealerW, priceW, kmW, favW},
				fmt.Sprintf("%d", i+1),
				vehicleName(v),
				v.DealerName,
				formatPrice(v.Price),
				shortKM(v.KM),
				favoriteMarker(v),
			)
			rows = append(rows, renderTableRow(line, rowW, i == cursor))
		}
	} else {
		nameW := maxInt(8, rowW-(idxW+priceW+kmW+transW+favW+10))
		rows = append(rows, tableLine(rowW, []int{idxW, nameW, priceW, kmW, transW, favW}, "#", "Vehicle", "Price", "KM", "Trans", "Fav"))
		rows = append(rows, dimText.Render(repeatLine("-", rowW)))
		for i, v := range vehicles {
			line := tableLine(rowW, []int{idxW, nameW, priceW, kmW, transW, favW},
				fmt.Sprintf("%d", i+1),
				vehicleName(v),
				formatPrice(v.Price),
				shortKM(v.KM),
				shortTrans(v.Transmission),
				favoriteMarker(v),
			)
			rows = append(rows, renderTableRow(line, rowW, i == cursor))
		}
	}

	return panelStyle.Width(width).Render(strings.Join(rows, "\n"))
}

func tableLine(width int, colWidths []int, values ...string) string {
	parts := make([]string, 0, len(values))
	for i, value := range values {
		if i >= len(colWidths) {
			parts = append(parts, value)
			continue
		}
		parts = append(parts, fmt.Sprintf("%-*s", colWidths[i], truncateText(value, colWidths[i])))
	}

	return truncateText(strings.Join(parts, "  "), width)
}

func renderTableRow(line string, width int, selected bool) string {
	style := normalRow
	if selected {
		style = selectedRow
	}
	return style.Width(width).Render(truncateText(line, width))
}

func favoriteMarker(v Vehicle) string {
	if v.IsFavorite {
		return favActive.Render("*")
	}
	return favInactive.Render("*")
}

func dealerName(d Dealer) string {
	if d.DisplayName != "" {
		return d.DisplayName
	}
	return models.DisplayDealerName(d.Name)
}

func dealerMeta(d Dealer) string {
	parts := make([]string, 0, 3)
	if d.Location != "" {
		parts = append(parts, d.Location)
	}
	if d.GroupName != "" {
		parts = append(parts, d.GroupName)
	}
	if d.ScraperType != "" {
		parts = append(parts, strings.ToUpper(d.ScraperType))
	}
	return strings.Join(parts, "  |  ")
}

func vehicleName(v Vehicle) string {
	parts := []string{fmt.Sprintf("%d", v.Year), v.Make, v.Model}
	if v.Trim != "" {
		parts = append(parts, v.Trim)
	}
	return strings.Join(parts, " ")
}

func spread(left, right string, width int) string {
	if right == "" {
		return truncateText(left, width)
	}
	if lipgloss.Width(left)+lipgloss.Width(right)+1 > width {
		availableRight := maxInt(0, width-lipgloss.Width(left)-1)
		right = truncateText(right, availableRight)
	}
	if lipgloss.Width(left)+lipgloss.Width(right)+1 > width {
		left = truncateText(left, maxInt(0, width-lipgloss.Width(right)-1))
	}

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

func truncateText(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	if width <= 3 {
		return strings.Repeat(".", width)
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r)) > width-3 {
		r = r[:len(r)-1]
	}
	return string(r) + "..."
}

func repeatLine(s string, width int) string {
	return strings.Repeat(s, maxInt(0, width))
}

func clampInt(v, low, high int) int {
	return minInt(maxInt(v, low), high)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func accentText(s string) string {
	return lipgloss.NewStyle().Foreground(teal).Bold(true).Render(s)
}

func shortPrice(p float64) string {
	if p >= 1000 {
		return fmt.Sprintf("$%.0fk", p/1000)
	}
	return formatPrice(p)
}

func formatPrice(p float64) string {
	return fmt.Sprintf("$%s", commaFormat(int(math.Round(p))))
}

func shortKM(km float64) string {
	if km >= 1000 {
		return fmt.Sprintf("%.0fk km", km/1000)
	}
	return formatKM(km)
}

func formatKM(km float64) string {
	return fmt.Sprintf("%s km", commaFormat(int(math.Round(km))))
}

func commaFormat(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}

	parts := make([]string, 0, len(s)/3+1)
	for i := len(s); i > 0; i -= 3 {
		start := maxInt(i-3, 0)
		parts = append([]string{s[start:i]}, parts...)
	}
	return strings.Join(parts, ",")
}

func shortTrans(t string) string {
	t = strings.ToLower(t)
	switch {
	case strings.HasPrefix(t, "auto"):
		return "Auto"
	case strings.HasPrefix(t, "man"):
		return "Manual"
	case t == "cvt":
		return "CVT"
	}
	return t
}

func formatHyperlink(url, text string) string {
	return fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", url, text)
}
