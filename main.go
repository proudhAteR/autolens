package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"market/storage"
	"market/tui"

	tea "github.com/charmbracelet/bubbletea"
)

const dbPath = "market.db"

func main() {
	log.SetFlags(log.Ltime | log.Lshortfile)

	var budget float64
	if len(os.Args) >= 2 {
		var err error
		budget, err = strconv.ParseFloat(os.Args[1], 64)
		if err != nil || budget <= 0 {
			fmt.Fprintf(os.Stderr, "Invalid budget: %q — must be a positive number\n", os.Args[1])
			os.Exit(1)
		}
	} else {
		budget = 15000.0
		log.Printf("No budget provided, using default: $%d CAD", int(budget))
	}

	store, err := storage.Open(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer store.Close()

	p := tea.NewProgram(
		tui.New(initApp(store), budget),
		tea.WithAltScreen(),
	)
	if _, err := p.Run(); err != nil {
		log.Fatalf("Error running TUI: %v", err)
	}
}
