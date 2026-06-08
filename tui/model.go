package tui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type viewState int

const (
	stateDashboard viewState = iota
	stateDealer
	stateVehicle
	stateScrape
	stateSearch
)

type keymap struct {
	quit      key.Binding
	scrape    key.Binding
	back      key.Binding
	enter     key.Binding
	search    key.Binding
	favorite  key.Binding
	open      key.Binding
	reports   key.Binding
	filterFav key.Binding
	help      key.Binding
}

func defaultKeymap() keymap {
	return keymap{
		quit:      key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
		scrape:    key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "scrape all")),
		back:      key.NewBinding(key.WithKeys("esc", "b"), key.WithHelp("esc", "back")),
		enter:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
		search:    key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		favorite:  key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "toggle favorite")),
		open:      key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "open listing")),
		reports:   key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "generate reports")),
		filterFav: key.NewBinding(key.WithKeys("F"), key.WithHelp("F", "filter favorites")),
		help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	}
}

type (
	scrapeProgressMsg struct {
		index      int
		dealerName string
		total      int
		inBudget   int
		err        string
	}
	scrapeDoneMsg       struct{}
	vehiclesMsg         struct{ vehicles []Vehicle }
	favoriteVehiclesMsg struct{ vehicles []Vehicle }
	vehicleDetailMsg    struct {
		vehicle Vehicle
		history []PriceHistoryEntry
	}
	searchResultsMsg struct {
		query   string
		results []Vehicle
	}
	listingOpenMsg struct{ err string }
	reportsMsg     struct {
		path string
		err  string
	}
	statsUpdateMsg struct {
		totalCars   int
		totalBudget int
		dealerCount int
		lastScrape  string
		dealers     []Dealer
	}
	errorMsg struct{ err string }
)

type model struct {
	state     viewState
	app       App
	budget    float64
	dashboard dashboardModel
	dealer    dealerModel
	vehicle   vehicleModel
	scrape    scrapeModel
	search    searchModel
	width     int
	height    int
	status    string
	keymap    keymap
	help      help.Model
}

type dashboardModel struct {
	totalCars        int
	totalBudget      int
	dealerCount      int
	lastScrape       string
	dealers          []Dealer
	dealerCursor     int
	favoriteVehicles []Vehicle
	showFav          bool
	favCursor        int
	spinner          spinner.Model
	loading          bool
	err              string
}

type dealerModel struct {
	dealer   Dealer
	vehicles []Vehicle
	cursor   int
	showFav  bool
}

type vehicleModel struct {
	vehicle     Vehicle
	history     []PriceHistoryEntry
	viewport    viewport.Model
	ready       bool
	status      string
	returnState viewState
}

type scrapeModel struct {
	statuses  []scrapeStatus
	completed int
	done      bool
}

type scrapeStatus struct {
	name   string
	status string
	total  int
	budget int
	err    string
}

type searchModel struct {
	input       textinput.Model
	results     []Vehicle
	active      bool
	cursor      int
	returnState viewState
}

func New(app App, budget float64) tea.Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(teal)

	ti := textinput.New()
	ti.Placeholder = "Search makes, models, dealers..."
	ti.CharLimit = 50
	ti.Width = 36
	ti.PromptStyle = lipgloss.NewStyle().Foreground(teal)
	ti.TextStyle = lipgloss.NewStyle().Foreground(ink)
	ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(faint)

	return model{
		state:  stateDashboard,
		app:    app,
		budget: budget,
		dashboard: dashboardModel{
			spinner: s,
			loading: true,
		},
		search: searchModel{
			input: ti,
		},
		keymap: defaultKeymap(),
		help:   help.New(),
	}
}
