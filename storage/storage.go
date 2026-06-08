package storage

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"market/models"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

const sqliteTimeLayout = "2006-01-02 15:04:05"

var sqliteTimeLayouts = []string{
	sqliteTimeLayout,
	time.RFC3339,
}

type sqlExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	// SQLite serializes writes. Keeping a single app-level connection avoids
	// avoidable "database is locked" contention during scrape batches while WAL
	// still lets readers keep using the file.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS dealers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		display_name TEXT NOT NULL DEFAULT '',
		url TEXT NOT NULL DEFAULT '',
		scraper_type TEXT NOT NULL DEFAULT '',
		group_name TEXT NOT NULL DEFAULT '',
		location TEXT NOT NULL DEFAULT '',
		price_note TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS vehicles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		dealer_id INTEGER NOT NULL REFERENCES dealers(id),
		vin TEXT NOT NULL DEFAULT '',
		make TEXT NOT NULL DEFAULT '',
		model TEXT NOT NULL DEFAULT '',
		year INTEGER DEFAULT 0,
		trim TEXT DEFAULT '',
		price REAL DEFAULT 0,
		km REAL DEFAULT 0,
		transmission TEXT DEFAULT '',
		drivetrain TEXT DEFAULT '',
		engine TEXT DEFAULT '',
		fuel TEXT DEFAULT '',
		color TEXT DEFAULT '',
		stock TEXT DEFAULT '',
		features TEXT DEFAULT '',
		financing TEXT DEFAULT '',
		vehicle_url TEXT DEFAULT '',
		is_favorite INTEGER DEFAULT 0,
		first_seen DATETIME DEFAULT CURRENT_TIMESTAMP,
		last_seen DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(dealer_id, vin)
	);

	CREATE TABLE IF NOT EXISTS price_history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		vehicle_id INTEGER NOT NULL REFERENCES vehicles(id),
		price REAL NOT NULL,
		km REAL DEFAULT 0,
		recorded_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_vehicles_dealer ON vehicles(dealer_id);
	CREATE INDEX IF NOT EXISTS idx_vehicles_price ON vehicles(price);
	CREATE INDEX IF NOT EXISTS idx_vehicles_make ON vehicles(make);
	CREATE INDEX IF NOT EXISTS idx_price_history_vehicle ON price_history(vehicle_id);
	`
	_, err := db.Exec(schema)
	return err
}

func upsertDealer(exec sqlExecutor, name, displayName, url string, scraperType models.ScraperKind, groupName, location, priceNote string) (int, error) {
	_, err := exec.Exec(`
		INSERT INTO dealers(name, display_name, url, scraper_type, group_name, location, price_note)
		VALUES(?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			display_name=excluded.display_name,
			url=excluded.url,
			scraper_type=excluded.scraper_type,
			group_name=excluded.group_name,
			location=excluded.location,
			price_note=excluded.price_note
	`, name, displayName, url, string(scraperType), groupName, location, priceNote)
	if err != nil {
		return 0, err
	}

	var id int
	err = exec.QueryRow("SELECT id FROM dealers WHERE name = ?", name).Scan(&id)
	return id, err
}

func upsertVehicle(exec sqlExecutor, dealerID int, v models.Vehicle, recordedAt string) error {
	_, err := exec.Exec(`
		INSERT INTO vehicles(
			dealer_id, vin, make, model, year, trim,
			price, km, transmission, drivetrain, engine, fuel,
			color, stock, features, financing, vehicle_url,
			last_seen
		) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(dealer_id, vin) DO UPDATE SET
			make=excluded.make, model=excluded.model, year=excluded.year,
			trim=excluded.trim, price=excluded.price, km=excluded.km,
			transmission=excluded.transmission, drivetrain=excluded.drivetrain,
			engine=excluded.engine, fuel=excluded.fuel, color=excluded.color,
			stock=excluded.stock, features=excluded.features,
			financing=excluded.financing, vehicle_url=excluded.vehicle_url,
			last_seen=excluded.last_seen
	`, dealerID, v.VIN, v.Make, v.Model, v.Year, v.Trim,
		v.Price, v.KM, v.Transmission, v.Drivetrain, v.Engine, v.Fuel,
		v.Color, v.Stock, v.Features, v.Financing, v.URL,
		recordedAt)
	if err != nil {
		return err
	}

	var vehicleID int
	err = exec.QueryRow("SELECT id FROM vehicles WHERE dealer_id = ? AND vin = ?", dealerID, v.VIN).Scan(&vehicleID)
	if err != nil {
		return err
	}

	shouldRecord, err := shouldRecordPriceHistory(exec, vehicleID, v.Price, v.KM)
	if err != nil || !shouldRecord {
		return err
	}

	_, err = exec.Exec(`
		INSERT INTO price_history(vehicle_id, price, km, recorded_at)
		VALUES(?, ?, ?, ?)
	`, vehicleID, v.Price, v.KM, recordedAt)
	return err
}

func (s *Store) SaveScrape(report models.DealerReport, scraperType models.ScraperKind) error {
	// A scrape produces a batch for one dealer. Persisting the whole batch in
	// one transaction is both faster and safer: either every listing and related
	// history row lands together, or none of them do.
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	recordedAt := time.Now().UTC().Format(sqliteTimeLayout)
	dealerID, err := upsertDealer(tx, report.Dealer.Name,
		models.DisplayDealerName(report.Dealer.Name),
		report.Dealer.URL, scraperType,
		report.Dealer.Group, report.Dealer.Location, report.Dealer.PriceNote)
	if err != nil {
		return fmt.Errorf("upsert dealer %s: %w", report.Dealer.Name, err)
	}

	for _, v := range report.Vehicles {
		if v.VIN == "" {
			v.VIN = generatedVehicleKey(report.Dealer.Name, v)
		}
		if err := upsertVehicle(tx, dealerID, v, recordedAt); err != nil {
			return fmt.Errorf("upsert vehicle %s: %w", v.VIN, err)
		}
	}

	return tx.Commit()
}

func shouldRecordPriceHistory(exec sqlExecutor, vehicleID int, price, km float64) (bool, error) {
	// Scrapes can be run repeatedly without a price change. Avoiding duplicate
	// history rows keeps detail screens meaningful and prevents unbounded growth
	// from identical snapshots.
	var lastPrice, lastKM float64
	err := exec.QueryRow(`
		SELECT price, km
		FROM price_history
		WHERE vehicle_id = ?
		ORDER BY recorded_at DESC
		LIMIT 1
	`, vehicleID).Scan(&lastPrice, &lastKM)
	if err == sql.ErrNoRows {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return lastPrice != price || lastKM != km, nil
}

func (s *Store) Dealers() ([]models.Dealer, error) {
	rows, err := s.db.Query(`
		SELECT d.id, d.name, d.display_name, d.url, d.scraper_type,
		       d.group_name, d.location, d.price_note
		FROM dealers d
		ORDER BY d.name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dealers []models.Dealer
	for rows.Next() {
		var d models.Dealer
		if err := rows.Scan(&d.ID, &d.Name, &d.DisplayName, &d.URL, &d.ScraperType,
			&d.GroupName, &d.Location, &d.PriceNote); err != nil {
			return nil, err
		}
		dealers = append(dealers, d)
	}
	return dealers, rows.Err()
}

func (s *Store) Vehicles(dealerID int, budget float64) ([]models.VehicleRecord, error) {
	rows, err := s.db.Query(`
		SELECT v.id, v.dealer_id, v.vin, v.make, v.model, v.year,
		       v.trim, v.price, v.km, v.transmission, v.drivetrain,
		       v.engine, v.fuel, v.color, v.stock, v.features,
		       v.financing, v.vehicle_url, v.is_favorite, v.first_seen, v.last_seen,
		       d.display_name
		FROM vehicles v
		JOIN dealers d ON d.id = v.dealer_id
		WHERE v.dealer_id = ? AND v.price > 0 AND v.price <= ?
		ORDER BY v.price ASC
	`, dealerID, budget)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanVehicles(rows)
}

func (s *Store) VehicleByID(vehicleID int) (*models.VehicleRecord, error) {
	rows, err := s.db.Query(`
		SELECT v.id, v.dealer_id, v.vin, v.make, v.model, v.year,
		       v.trim, v.price, v.km, v.transmission, v.drivetrain,
		       v.engine, v.fuel, v.color, v.stock, v.features,
		       v.financing, v.vehicle_url, v.is_favorite, v.first_seen, v.last_seen,
		       d.display_name
		FROM vehicles v
		JOIN dealers d ON d.id = v.dealer_id
		WHERE v.id = ?
	`, vehicleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vehicles, err := scanVehicles(rows)
	if err != nil {
		return nil, err
	}
	if len(vehicles) == 0 {
		return nil, fmt.Errorf("vehicle %d not found", vehicleID)
	}
	return &vehicles[0], nil
}

func (s *Store) SearchVehicles(query string, budget float64) ([]models.VehicleRecord, error) {
	like := "%" + query + "%"
	rows, err := s.db.Query(`
		SELECT v.id, v.dealer_id, v.vin, v.make, v.model, v.year,
		       v.trim, v.price, v.km, v.transmission, v.drivetrain,
		       v.engine, v.fuel, v.color, v.stock, v.features,
		       v.financing, v.vehicle_url, v.is_favorite, v.first_seen, v.last_seen,
		       d.display_name
		FROM vehicles v
		JOIN dealers d ON d.id = v.dealer_id
		WHERE (v.make LIKE ? OR v.model LIKE ? OR v.trim LIKE ?
		       OR d.display_name LIKE ?)
		  AND v.price > 0 AND v.price <= ?
		ORDER BY v.price ASC
	`, like, like, like, like, budget)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanVehicles(rows)
}

func (s *Store) PriceHistory(vehicleID int) ([]models.PriceHistoryEntry, error) {
	rows, err := s.db.Query(`
		SELECT price, km, recorded_at
		FROM price_history
		WHERE vehicle_id = ?
		ORDER BY recorded_at DESC
	`, vehicleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []models.PriceHistoryEntry
	for rows.Next() {
		var e models.PriceHistoryEntry
		var recordedStr string
		if err := rows.Scan(&e.Price, &e.KM, &recordedStr); err != nil {
			return nil, err
		}
		e.RecordedAt, err = parseDBTime(recordedStr)
		if err != nil {
			return nil, fmt.Errorf("parse recorded_at %q: %w", recordedStr, err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (s *Store) DashboardStats(budget float64) (models.Stats, error) {
	var stats models.Stats
	err := s.db.QueryRow("SELECT COUNT(*) FROM vehicles WHERE price > 0 AND price <= ?", budget).Scan(&stats.TotalBudget)
	if err != nil {
		return models.Stats{}, err
	}

	err = s.db.QueryRow("SELECT COUNT(*) FROM vehicles").Scan(&stats.TotalCars)
	if err != nil {
		return models.Stats{}, err
	}

	err = s.db.QueryRow("SELECT COUNT(*) FROM dealers").Scan(&stats.DealerCount)
	if err != nil {
		return models.Stats{}, err
	}

	var lastStr sql.NullString
	err = s.db.QueryRow("SELECT MAX(last_seen) FROM vehicles").Scan(&lastStr)
	if err != nil {
		return models.Stats{}, err
	}
	if lastStr.Valid {
		stats.LastScrape, err = parseDBTime(lastStr.String)
		if err != nil {
			return models.Stats{}, fmt.Errorf("parse last scrape %q: %w", lastStr.String, err)
		}
	}

	return stats, nil
}

func (s *Store) FavoriteVehicles(budget float64) ([]models.VehicleRecord, error) {
	rows, err := s.db.Query(`
		SELECT v.id, v.dealer_id, v.vin, v.make, v.model, v.year,
		       v.trim, v.price, v.km, v.transmission, v.drivetrain,
		       v.engine, v.fuel, v.color, v.stock, v.features,
		       v.financing, v.vehicle_url, v.is_favorite, v.first_seen, v.last_seen,
		       d.display_name
		FROM vehicles v
		JOIN dealers d ON d.id = v.dealer_id
		WHERE v.is_favorite = 1 AND v.price > 0 AND v.price <= ?
		ORDER BY v.price ASC
	`, budget)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanVehicles(rows)
}

func (s *Store) ToggleFavorite(vehicleID int) error {
	result, err := s.db.Exec("UPDATE vehicles SET is_favorite = CASE WHEN is_favorite THEN 0 ELSE 1 END WHERE id = ?", vehicleID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("vehicle %d not found", vehicleID)
	}
	return nil
}

func (s *Store) DealerInventoryCount(dealerID int) (int, error) {
	var total int
	err := s.db.QueryRow("SELECT COUNT(*) FROM vehicles WHERE dealer_id = ?", dealerID).Scan(&total)
	return total, err
}

func scanVehicles(rows *sql.Rows) ([]models.VehicleRecord, error) {
	var vehicles []models.VehicleRecord
	for rows.Next() {
		var v models.VehicleRecord
		var firstSeenStr, lastSeenStr string
		var isFav int
		if err := rows.Scan(&v.ID, &v.DealerID, &v.VIN, &v.Make, &v.Model, &v.Year,
			&v.Trim, &v.Price, &v.KM, &v.Transmission, &v.Drivetrain,
			&v.Engine, &v.Fuel, &v.Color, &v.Stock, &v.Features,
			&v.Financing, &v.VehicleURL, &isFav, &firstSeenStr, &lastSeenStr,
			&v.DealerName); err != nil {
			return nil, err
		}
		v.IsFavorite = isFav == 1
		var err error
		v.FirstSeen, err = parseDBTime(firstSeenStr)
		if err != nil {
			return nil, fmt.Errorf("parse first_seen %q: %w", firstSeenStr, err)
		}
		v.LastSeen, err = parseDBTime(lastSeenStr)
		if err != nil {
			return nil, fmt.Errorf("parse last_seen %q: %w", lastSeenStr, err)
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, rows.Err()
}

func parseDBTime(value string) (time.Time, error) {
	var lastErr error
	for _, layout := range sqliteTimeLayouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
		lastErr = err
	}
	return time.Time{}, lastErr
}

func generatedVehicleKey(dealerName string, v models.Vehicle) string {
	identityParts := []string{dealerName}
	switch {
	case strings.TrimSpace(v.VIN) != "":
		identityParts = append(identityParts, "vin", strings.TrimSpace(v.VIN))
	case strings.TrimSpace(v.Stock) != "":
		identityParts = append(identityParts, "stock", strings.TrimSpace(v.Stock))
	case strings.TrimSpace(v.URL) != "":
		identityParts = append(identityParts, "url", strings.TrimSpace(v.URL))
	default:
		identityParts = append(identityParts,
			"fields",
			fmt.Sprintf("%d", v.Year),
			strings.TrimSpace(v.Make),
			strings.TrimSpace(v.Model),
			strings.TrimSpace(v.Trim),
			fmt.Sprintf("%.0f", v.Price),
			fmt.Sprintf("%.0f", v.KM),
		)
	}

	sum := sha256.Sum256([]byte(strings.Join(identityParts, "|")))
	return "generated-" + hex.EncodeToString(sum[:8])
}
