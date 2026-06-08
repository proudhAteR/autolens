# Architecture Notes

## Main Flow

The app has five practical layers:

- `main.go` starts the process, parses the budget, opens SQLite, and launches the TUI.
- `models/` contains the shared domain vocabulary: dealers, vehicles, scraper kinds, reports, stats, and display helpers.
- `scrapers/` contains dealer targets plus one parser per website platform.
- `storage/` owns SQLite schema, queries, transactions, favorites, and price history.
- `reports/` builds Markdown reports from stored inventory.
- `tui/` owns terminal UI state and rendering. It talks to the rest of the app through `tui.App`.

## Scraper Types

`d2c` and `sm360` are website platform families, not dealer names.

D2C dealers use a Dealer.com-style used inventory page. Their listings appear as `carBoxWrapper` cards under URLs like `/used/search.html`.

SM360 dealers use the Solutions Medias 360 inventory template. Their listings are rendered as `inventory-list-layout-alpha` articles with different class names and field placement.

The differentiation exists because one parser per platform is more stable than one parser full of dealer-specific conditions. If a new dealer uses D2C, add a target row with `ScraperD2C`. If a new dealer uses SM360, add a row with `ScraperSM360`. Add a new `ScraperKind` only when the dealer's inventory HTML is from a different platform.

## Extension Points

- Add a dealer: edit `scrapers/targets.go`.
- Add a platform parser: add a `ScraperKind` in `models/models.go`, implement a parser in `scrapers/`, and register it in `scrapers/scrapers.go`.
- Change TUI behavior: edit files under `tui/`; avoid direct database or scraper imports there.
- Change persistence behavior: edit `storage/storage.go`.
- Change report output: edit `reports/report.go` or `reports/service.go`.

## Performance Notes

Scrape persistence is batched in one SQLite transaction per dealer. This reduces write overhead and prevents partial dealer updates.

Price history only records a new row when price or kilometers change. Repeated scrapes with identical values update the current listing but do not inflate history.
