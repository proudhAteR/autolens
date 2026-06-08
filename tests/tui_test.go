package tests

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"market/tui"
)

func runeKey(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func initTUIDashboard(t *testing.T, app tui.App) tea.Model {
	t.Helper()
	m := tui.New(app, 15000)
	cmd := m.Init()
	if cmd == nil {
		t.Fatal("init command is nil")
	}
	msg := commandMsg(t, cmd)
	updated, _ := m.Update(msg)
	return updated
}

func commandMsg(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	if cmd == nil {
		t.Fatal("command is nil")
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		if len(batch) == 0 {
			t.Fatal("batch command is empty")
		}
		return commandMsg(t, batch[len(batch)-1])
	}
	return msg
}

func commandBatch(t *testing.T, cmd tea.Cmd) tea.BatchMsg {
	t.Helper()
	if cmd == nil {
		t.Fatal("command is nil")
	}
	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		t.Fatalf("command returned %T, want tea.BatchMsg", msg)
	}
	return batch
}

func testTUIApp(dealers []tui.Dealer, selectedDealerID *int) tui.App {
	return tui.App{
		Stats: func(float64) (tui.Stats, error) {
			return tui.Stats{DealerCount: len(dealers)}, nil
		},
		Dealers: func() ([]tui.Dealer, error) {
			return dealers, nil
		},
		DealerVehicles: func(dealerID int, budget float64) ([]tui.Vehicle, error) {
			if selectedDealerID != nil {
				*selectedDealerID = dealerID
			}
			return []tui.Vehicle{
				{ID: dealerID*10 + 1, DealerID: dealerID, DealerName: "Fixture Dealer", VIN: "VIN1", Year: 2020, Make: "Honda", Model: "Civic", Price: 12000},
			}, nil
		},
		Search: func(query string, budget float64) ([]tui.Vehicle, error) {
			return []tui.Vehicle{
				{ID: 7, DealerID: 42, DealerName: "Fixture Dealer", VIN: "VIN7", Year: 2020, Make: "Honda", Model: "Fit", Price: 10000},
			}, nil
		},
		VehicleDetail: func(vehicleID int) (tui.Vehicle, []tui.PriceHistoryEntry, error) {
			return tui.Vehicle{ID: vehicleID, DealerID: 42, DealerName: "Fixture Dealer", VIN: "VIN7", Year: 2020, Make: "Honda", Model: "Fit", Price: 10000}, nil, nil
		},
	}
}

func TestTUIDashboardArrowsSelectDealer(t *testing.T) {
	var selectedDealerID int
	m := initTUIDashboard(t, testTUIApp([]tui.Dealer{
		{ID: 1, Name: "first-dealer"},
		{ID: 2, Name: "second-dealer"},
		{ID: 3, Name: "third-dealer"},
	}, &selectedDealerID))

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated
	if cmd != nil {
		t.Fatal("arrow navigation should not return a command")
	}

	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("enter on a dealer should load vehicles")
	}
	_ = commandMsg(t, cmd)
	if selectedDealerID != 2 {
		t.Fatalf("selected dealer id = %d, want 2", selectedDealerID)
	}
}

func TestTUIScrapeStartsTargetsAsBatchAndTracksOutOfOrderProgress(t *testing.T) {
	m := tui.New(tui.App{
		Targets: []tui.CrawlTarget{
			{Name: "first"},
			{Name: "second"},
			{Name: "third"},
		},
		Scrape: func(target tui.CrawlTarget, budget float64) tui.ScrapeResult {
			if target.Name == "third" {
				return tui.ScrapeResult{Total: 10, InBudget: 3}
			}
			return tui.ScrapeResult{Total: 4, InBudget: 1}
		},
	}, 15000)

	updated, cmd := m.Update(runeKey('s'))
	m = updated
	batch := commandBatch(t, cmd)
	if len(batch) != 3 {
		t.Fatalf("len(scrape batch) = %d, want 3", len(batch))
	}

	updated, cmd = m.Update(batch[2]())
	m = updated
	if cmd != nil {
		t.Fatal("partial out-of-order progress should not finish scrape")
	}
	if view := m.View(); !strings.Contains(view, "1/3 complete") || !strings.Contains(view, "3 in budget") {
		t.Fatalf("scrape view missing third-target progress:\n%s", view)
	}

	updated, cmd = m.Update(batch[0]())
	m = updated
	if cmd != nil {
		t.Fatal("second progress update should not finish scrape")
	}
	updated, cmd = m.Update(batch[1]())
	m = updated
	if cmd == nil {
		t.Fatal("final progress update should return scrape done command")
	}
	if view := m.View(); !strings.Contains(view, "All complete") {
		t.Fatalf("scrape view missing completion state:\n%s", view)
	}
}

func TestTUISearchBackReturnsToDealerWhenOpenedFromDealer(t *testing.T) {
	var selectedDealerID int
	m := initTUIDashboard(t, testTUIApp([]tui.Dealer{
		{ID: 42, Name: "fixture-dealer", DisplayName: "Fixture Dealer"},
	}, &selectedDealerID))

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated
	updated, _ = m.Update(commandMsg(t, cmd))
	m = updated
	if selectedDealerID != 42 {
		t.Fatalf("selected dealer id = %d, want 42", selectedDealerID)
	}

	updated, _ = m.Update(runeKey('/'))
	m = updated
	if view := m.View(); !strings.Contains(view, "Search Vehicles") {
		t.Fatalf("view after search key does not show search:\n%s", view)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated
	if view := m.View(); !strings.Contains(view, "Fixture Dealer") {
		t.Fatalf("view after search back does not return to dealer:\n%s", view)
	}
}

func TestTUIVehicleOpenedFromSearchReturnsToSearch(t *testing.T) {
	m := initTUIDashboard(t, testTUIApp([]tui.Dealer{
		{ID: 42, Name: "fixture-dealer", DisplayName: "Fixture Dealer"},
	}, nil))

	updated, _ := m.Update(runeKey('/'))
	m = updated
	updated, _ = m.Update(runeKey('h'))
	m = updated
	updated, cmd := m.Update(runeKey('o'))
	m = updated
	updated, _ = m.Update(commandMsg(t, cmd))
	m = updated

	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated
	updated, _ = m.Update(commandMsg(t, cmd))
	m = updated
	if view := m.View(); !strings.Contains(view, "2020 Honda Fit") {
		t.Fatalf("view after selecting search result does not show vehicle:\n%s", view)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated
	if view := m.View(); !strings.Contains(view, "Search Vehicles") {
		t.Fatalf("view after vehicle back does not return to search:\n%s", view)
	}
}

func TestTUIDashboardViewDescribesArrowDealerSelection(t *testing.T) {
	m := initTUIDashboard(t, testTUIApp([]tui.Dealer{
		{ID: 1, Name: "fixture-dealer", DisplayName: "Fixture Dealer"},
	}, nil))

	view := m.View()
	for _, want := range []string{"up/down choose, enter open", "[up/down] select", "[enter] open"} {
		if !strings.Contains(view, want) {
			t.Fatalf("dashboard view missing %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "[1-9] select") {
		t.Fatalf("dashboard view still advertises numeric selection:\n%s", view)
	}
}
