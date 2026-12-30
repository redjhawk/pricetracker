package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
	"pricefollower.local/config"
	"pricefollower.local/internal/model"
)

type Store struct {
	db     *sql.DB
	config config.Config
}

const timestampLayout = "2006-01-02T15:04:05.000Z"

func Open(cfg config.Config) (*Store, error) {
	// Every check comes before any change: a refused start leaves the paths as they were.
	if err := checkModes(cfg.DataDirectory); err != nil {
		return nil, err
	}
	if err := secureDataDirectory(cfg.DataDirectory); err != nil {
		return nil, err
	}
	if err := secureDatabaseFiles(cfg.DataDirectory, true); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(cfg.DataDirectory, databaseFileName))
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}
	// A single connection keeps connection-level SQLite pragmas consistent and is ample for v1.
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{"PRAGMA journal_mode=WAL", "PRAGMA foreign_keys=ON", "PRAGMA busy_timeout=5000"} {
		if _, err := db.Exec(pragma); err != nil {
			return nil, errors.Join(fmt.Errorf("configure SQLite: %w", err), db.Close())
		}
	}
	if err := db.Ping(); err != nil {
		return nil, errors.Join(fmt.Errorf("connect to SQLite: %w", err), db.Close())
	}
	// WAL is on: the -wal and -shm files SQLite created get the owner-only mode too.
	if err := secureDatabaseFiles(cfg.DataDirectory, false); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	s := &Store{db: db, config: cfg}
	if err := s.createSchema(context.Background()); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := s.createUserSchema(context.Background()); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := s.createAIReviewSchema(context.Background()); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := s.removeAmazonSearches(context.Background()); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := s.createAmazonRequestSchema(context.Background()); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := s.ensureAmazonRatingColumns(context.Background()); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := s.FailInterruptedAIReviews(context.Background(), time.Now()); err != nil {
		return nil, errors.Join(fmt.Errorf("fail interrupted AI reviews: %w", err), db.Close())
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

// itemsColumns is the current items table definition. Owner 0 is the open-mode owner (no user);
// two owners may track the same canonical URL. tracked is a leftover of the removed Amazon
// searches (issue #111): every item is tracked (1).
const itemsColumns = `
  id TEXT PRIMARY KEY,
  asin TEXT NOT NULL,
  platform TEXT NOT NULL DEFAULT 'amazon',
  listing_id TEXT NOT NULL DEFAULT '',
  marketplace TEXT NOT NULL,
  canonical_url TEXT NOT NULL,
  url TEXT NOT NULL,
  title TEXT,
  thumbnail_url TEXT,
  next_check_at TEXT,
  added_at TEXT NOT NULL,
  purchase_goal TEXT NOT NULL DEFAULT '',
  owner_id INTEGER NOT NULL DEFAULT 0,
  tracked INTEGER NOT NULL DEFAULT 1 CHECK (tracked IN (0, 1)),
  UNIQUE (owner_id, canonical_url)`

// Settings tables have one row per owner (0 is the open-mode owner); ensureSettings creates it.
const leboncoinSessionColumns = `
  owner_id INTEGER PRIMARY KEY,
  value TEXT CHECK (value IS NULL OR length(value) BETWEEN 1 AND 4096),
  expires_at TEXT,
  revoked_at TEXT,
  revision INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0),
  updated_at TEXT,
  last_attempt_at TEXT,
  last_attempt_outcome TEXT CHECK (last_attempt_outcome IS NULL OR last_attempt_outcome IN ('accepted', 'rejected', 'failed'))`

// #nosec G101 -- SQL column definitions, not a credential.
const claudeTokenColumns = `
  owner_id INTEGER PRIMARY KEY,
  value TEXT CHECK (value IS NULL OR length(value) BETWEEN 1 AND 1024),
  revision INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0),
  updated_at TEXT,
  last_rejected_at TEXT`

// migrateSettingsOwner rebuilds the pre-login single-row settings tables once,
// keyed by owner_id; the existing row becomes the open-mode owner's row.
func (s *Store) migrateSettingsOwner(ctx context.Context) error {
	for _, table := range []struct{ name, columns, copied string }{
		{"leboncoin_session", leboncoinSessionColumns, "value, expires_at, revoked_at, revision, updated_at, last_attempt_at, last_attempt_outcome"},
		{"claude_token", claudeTokenColumns, "value, revision, updated_at, last_rejected_at"},
	} {
		exists, err := s.hasColumn(ctx, table.name, "owner_id")
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if err := s.rebuildTable(ctx, table.name, []string{
			"CREATE TABLE " + table.name + "_new (" + table.columns + ")",
			"INSERT INTO " + table.name + "_new (owner_id, " + table.copied + ") SELECT 0, " + table.copied + " FROM " + table.name + " WHERE id = 1",
			"DROP TABLE " + table.name,
			"ALTER TABLE " + table.name + "_new RENAME TO " + table.name,
		}); err != nil {
			return err
		}
	}
	return nil
}

// ensureSettings creates the owner's empty settings rows if they do not exist yet. Rows are created
// only for the open-mode owner 0 or an existing user, so late work of a removed user stores nothing.
func (s *Store) ensureSettings(ctx context.Context, ownerID int64) error {
	for _, statement := range []string{
		`INSERT OR IGNORE INTO leboncoin_session (owner_id, revision)
SELECT ?, 0 WHERE ? = 0 OR EXISTS (SELECT 1 FROM users WHERE id = ?)`,
		`INSERT OR IGNORE INTO claude_token (owner_id, revision)
SELECT ?, 0 WHERE ? = 0 OR EXISTS (SELECT 1 FROM users WHERE id = ?)`,
	} {
		if _, err := s.db.ExecContext(ctx, statement, ownerID, ownerID, ownerID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) createSchema(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS items ("+itemsColumns+");"+`
CREATE TABLE IF NOT EXISTS price_observations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
  amount_cents INTEGER NOT NULL CHECK(amount_cents >= 0),
  currency TEXT NOT NULL DEFAULT 'EUR' CHECK(currency = 'EUR'),
  observed_at TEXT NOT NULL,
  is_old_price INTEGER NOT NULL DEFAULT 0 CHECK(is_old_price IN (0, 1))
);
CREATE INDEX IF NOT EXISTS price_observations_item_time ON price_observations(item_id, observed_at DESC);
CREATE TABLE IF NOT EXISTS collection_attempts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
  result TEXT NOT NULL CHECK(result IN ('success', 'request_error', 'price_not_found', 'unavailable')),
  attempted_at TEXT NOT NULL,
  message TEXT
);
CREATE INDEX IF NOT EXISTS collection_attempts_item_time ON collection_attempts(item_id, attempted_at DESC);
CREATE INDEX IF NOT EXISTS items_next_check ON items(next_check_at);
CREATE TABLE IF NOT EXISTS second_hand_offer_checks (
  item_id TEXT PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
  status TEXT NOT NULL CHECK(status IN ('available', 'not_found', 'check_error')),
  checked_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS second_hand_offer_observations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
  amount_cents INTEGER NOT NULL CHECK(amount_cents >= 0),
  currency TEXT NOT NULL DEFAULT 'EUR' CHECK(currency = 'EUR'),
  condition TEXT NOT NULL CHECK(condition IN ('like_new', 'very_good', 'good', 'acceptable', 'unknown')),
  condition_label TEXT NOT NULL,
  observed_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS second_hand_offer_item_time ON second_hand_offer_observations(item_id, observed_at DESC);
CREATE TABLE IF NOT EXISTS leboncoin_session (`+leboncoinSessionColumns+`);
CREATE TABLE IF NOT EXISTS claude_token (`+claudeTokenColumns+`);
`)
	if err != nil {
		return fmt.Errorf("create SQLite schema: %w", err)
	}
	for _, column := range []struct{ table, name, declaration string }{
		{"items", "platform", "TEXT NOT NULL DEFAULT 'amazon'"},
		{"items", "listing_id", "TEXT NOT NULL DEFAULT ''"},
		{"items", "purchase_goal", "TEXT NOT NULL DEFAULT ''"},
		{"items", "tracked", "INTEGER NOT NULL DEFAULT 1 CHECK (tracked IN (0, 1))"},
		{"price_observations", "is_old_price", "INTEGER NOT NULL DEFAULT 0 CHECK(is_old_price IN (0, 1))"},
	} {
		if err := s.ensureColumn(ctx, column.table, column.name, column.declaration); err != nil {
			return err
		}
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE items SET listing_id = asin WHERE listing_id = '' AND platform = 'amazon'"); err != nil {
		return fmt.Errorf("migrate item listing identifiers: %w", err)
	}
	if err := s.migrateSettingsOwner(ctx); err != nil {
		return err
	}
	return s.migrateItemsOwner(ctx)
}

// hasColumn reports whether table has the named column.
func (s *Store) hasColumn(ctx context.Context, table, name string) (bool, error) {
	rows, err := s.db.QueryContext(ctx, "PRAGMA table_info("+table+")")
	if err != nil {
		return false, fmt.Errorf("inspect %s schema: %w", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notNull, primaryKey int
		var columnName, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &columnName, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			return false, fmt.Errorf("read %s schema: %w", table, err)
		}
		if columnName == name {
			return true, nil
		}
	}
	return false, rows.Err()
}

// migrateItemsOwner rebuilds a pre-login items table once: it adds owner_id (0 for existing
// items) and replaces UNIQUE(canonical_url) with UNIQUE(owner_id, canonical_url).
func (s *Store) migrateItemsOwner(ctx context.Context) error {
	exists, err := s.hasColumn(ctx, "items", "owner_id")
	if err != nil || exists {
		return err
	}
	const copied = "id, asin, platform, listing_id, marketplace, canonical_url, url, title, thumbnail_url, next_check_at, added_at, purchase_goal"
	return s.rebuildTable(ctx, "items", []string{
		"CREATE TABLE items_new (" + itemsColumns + ")",
		"INSERT INTO items_new (" + copied + ", owner_id) SELECT " + copied + ", 0 FROM items",
		"DROP TABLE items",
		"ALTER TABLE items_new RENAME TO items",
		"CREATE INDEX IF NOT EXISTS items_next_check ON items(next_check_at)",
	})
}

// rebuildTable runs table-rebuild statements in one transaction with foreign keys off,
// then checks that every reference is still valid.
func (s *Store) rebuildTable(ctx context.Context, table string, statements []string) error {
	// The pragma has no effect inside a transaction; the single connection keeps it for the rebuild.
	if _, err := s.db.ExecContext(ctx, "PRAGMA foreign_keys=OFF"); err != nil {
		return err
	}
	defer s.db.ExecContext(ctx, "PRAGMA foreign_keys=ON")
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("migrate %s table: %w", table, err)
		}
	}
	var violation string
	err = tx.QueryRowContext(ctx, "PRAGMA foreign_key_check").Scan(&violation)
	if err == nil {
		return fmt.Errorf("migrate %s table: invalid reference in %s", table, violation)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("migrate %s table: %w", table, err)
	}
	return tx.Commit()
}

// removeAmazonSearches deletes the Amazon searches of issue #56 once (issue #111): search-only
// items (tracked = 0) with their history, attempts and reviews, the Amazon AI reviews and the
// search tables. Tracked items keep their whole history.
func (s *Store) removeAmazonSearches(ctx context.Context) error {
	var exists bool
	if err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'amazon_search_items')").Scan(&exists); err != nil || !exists {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range []string{
		"DELETE FROM items WHERE tracked = 0",
		"DELETE FROM ai_reviews WHERE item_id IN (SELECT id FROM items WHERE platform = 'amazon')",
		"DROP TABLE IF EXISTS amazon_search_items",
		"DROP TABLE IF EXISTS amazon_searches",
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("remove Amazon searches: %w", err)
		}
	}
	return tx.Commit()
}

func (s *Store) ensureColumn(ctx context.Context, table, name, declaration string) error {
	exists, err := s.hasColumn(ctx, table, name)
	if err != nil || exists {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "ALTER TABLE "+table+" ADD COLUMN "+name+" "+declaration); err != nil {
		return fmt.Errorf("add %s.%s column: %w", table, name, err)
	}
	return nil
}

func (s *Store) SeedDevelopment(ctx context.Context, nextCheck func(time.Time) time.Time) error {
	if !s.config.Development {
		return nil
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM items").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		if err := s.seedSecondHandExamples(ctx); err != nil {
			return err
		}
		return s.seedLeBoncoinExamples(ctx, nextCheck)
	}
	type sample struct {
		id, asin, marketplace, title, thumbnail string
		prices                                  [][2]int
		attempt                                 string
		attemptHours                            int
	}
	samples := []sample{
		{"sample-sony-headphones", "B09XS7JWHH", "amazon.de", "Sony WH-1000XM5 Wireless Noise Canceling Headphones", "https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=120&h=120&fit=crop&auto=format", [][2]int{{27900, 3}, {29900, 27}, {29900, 51}}, "success", 3},
		{"sample-kindle-paperwhite", "B0CFPJYX4M", "amazon.fr", "Kindle Paperwhite (16 Go) — Éclairage réglable chaud/froid", "https://images.unsplash.com/photo-1544716278-ca5e3f4abd8c?w=120&h=120&fit=crop&auto=format", [][2]int{{13999, 4}, {13999, 28}, {14999, 52}}, "success", 4},
		{"sample-lego-land-rover", "B07STGQK2S", "amazon.es", "LEGO Technic Land Rover Defender 42110", "https://images.unsplash.com/photo-1587654780291-39c9404d746b?w=120&h=120&fit=crop&auto=format", nil, "", 0},
		{"sample-nike-air-max", "B07D9FKTTN", "amazon.it", "Nike Air Max 270 Uomo", "https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=120&h=120&fit=crop&auto=format", [][2]int{{9495, 60}, {10995, 84}, {10995, 108}}, "success", 60},
		{"sample-samsung-monitor", "B0CXMQZKNR", "amazon.de", "Samsung 27-Zoll-Monitor S27C432GAU", "https://images.unsplash.com/photo-1527443224154-c4a3942d3acf?w=120&h=120&fit=crop&auto=format", [][2]int{{21900, 8}, {22900, 32}, {24900, 56}}, "request_error", 2},
		{"sample-title-unavailable", "B0D2XWJ7XY", "amazon.de", "", "", [][2]int{{4590, 120}}, "unavailable", 30},
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, item := range samples {
		addedHours := 12
		if len(item.prices) > 0 {
			addedHours = item.prices[len(item.prices)-1][1]
		}
		var title, thumbnail any
		if item.title != "" {
			title = item.title
		}
		if item.thumbnail != "" {
			thumbnail = item.thumbnail
		}
		url := "https://" + item.marketplace + "/dp/" + item.asin
		if _, err := tx.ExecContext(ctx, `INSERT INTO items
(id, asin, platform, listing_id, marketplace, canonical_url, url, title, thumbnail_url, next_check_at, added_at)
VALUES (?, ?, 'amazon', ?, ?, ?, ?, ?, ?, ?, ?)`, item.id, item.asin, item.asin, item.marketplace, url, url, title, thumbnail,
			nextCheck(time.Now()).UTC().Format(timestampLayout), time.Now().Add(-time.Duration(addedHours)*time.Hour).UTC().Format(timestampLayout)); err != nil {
			return err
		}
		for _, price := range item.prices {
			stamp := time.Now().Add(-time.Duration(price[1]) * time.Hour).UTC().Format(timestampLayout)
			if _, err := tx.ExecContext(ctx, "INSERT INTO price_observations (item_id, amount_cents, currency, observed_at) VALUES (?, ?, 'EUR', ?)", item.id, price[0], stamp); err != nil {
				return err
			}
		}
		if item.attempt != "" {
			stamp := time.Now().Add(-time.Duration(item.attemptHours) * time.Hour).UTC().Format(timestampLayout)
			var message any
			if item.attempt == "request_error" {
				message = "Sample upstream request error"
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO collection_attempts (item_id, result, attempted_at, message) VALUES (?, ?, ?, ?)", item.id, item.attempt, stamp, message); err != nil {
				return err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if err := s.seedSecondHandExamples(ctx); err != nil {
		return err
	}
	if err := s.seedLeBoncoinExamples(ctx, nextCheck); err != nil {
		return err
	}
	fmt.Printf("Seeded %d sample items into %s\n", len(samples), filepath.Join(s.config.DataDirectory, "pricefollower.sqlite"))
	return nil
}

func (s *Store) seedLeBoncoinExamples(ctx context.Context, nextCheck func(time.Time) time.Time) error {
	now := time.Now().UTC()
	examples := []struct {
		id, listingID, category, title, thumbnail string
		priceCents                                int64
		hoursAgo                                  int
	}{
		{"sample-lbc-pool", "3259094860", "jardin_plantes", "Bestway Piscine Hors Sol 404 x 201 x 100 cm Rectangulaire Tubulaire", "https://img.leboncoin.fr/api/v1/lbcpb1/images/e8/2f/29/e82f29bc9cb04ef0378ff3e29b8256f3e4c6a7fa.jpg?rule=ad-thumb", 9900, 4},
		{"sample-lbc-donation", "3277184962", "bricolage", "Donne dalle noir très lourd", "https://img.leboncoin.fr/api/v1/lbcpb1/images/02/d6/4c/02d64c32f9ed60343cb5130c1080d2e69c68ec27.jpg?rule=ad-thumb", 0, 8},
	}
	for _, item := range examples {
		url := "https://www.leboncoin.fr/ad/" + item.category + "/" + item.listingID
		if _, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO items
(id, asin, platform, listing_id, marketplace, canonical_url, url, title, thumbnail_url, next_check_at, added_at)
VALUES (?, '', 'leboncoin', ?, 'leboncoin.fr', ?, ?, ?, ?, ?, ?)`, item.id, item.listingID, url, url, item.title, item.thumbnail,
			nextCheck(now).UTC().Format(timestampLayout), now.Add(-time.Duration(item.hoursAgo)*time.Hour).Format(timestampLayout)); err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO price_observations (item_id, amount_cents, currency, observed_at)
SELECT ?, ?, 'EUR', ? WHERE NOT EXISTS (SELECT 1 FROM price_observations WHERE item_id = ?)`, item.id, item.priceCents,
			now.Add(-time.Duration(item.hoursAgo)*time.Hour).Format(timestampLayout), item.id); err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO collection_attempts (item_id, result, attempted_at, message)
SELECT ?, 'success', ?, NULL WHERE NOT EXISTS (SELECT 1 FROM collection_attempts WHERE item_id = ?)`, item.id,
			now.Add(-time.Duration(item.hoursAgo)*time.Hour).Format(timestampLayout), item.id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) seedSecondHandExamples(ctx context.Context) error {
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM second_hand_offer_checks").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	type sampleCheck struct {
		id     string
		status string
	}
	checks := []sampleCheck{
		{"sample-sony-headphones", "not_found"},
		{"sample-kindle-paperwhite", "available"},
		{"sample-lego-land-rover", "not_found"},
		{"sample-nike-air-max", "available"},
		{"sample-samsung-monitor", "check_error"},
		{"sample-title-unavailable", "check_error"},
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	for _, check := range checks {
		checkedAgo := 3 * time.Hour
		if check.status == "available" {
			checkedAgo = 4 * time.Hour
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO second_hand_offer_checks (item_id, status, checked_at)
SELECT id, ?, ? FROM items WHERE id = ?`, check.status, now.Add(-checkedAgo).Format(timestampLayout), check.id); err != nil {
			return err
		}
	}
	offers := []struct {
		amount    int
		condition string
		label     string
		hoursAgo  int
	}{
		{13499, "very_good", "Très bon état", 4},
		{12999, "good", "Bon état", 28},
		{12999, "good", "Bon état", 52},
	}
	for _, offer := range offers {
		if _, err := tx.ExecContext(ctx, `INSERT INTO second_hand_offer_observations
(item_id, amount_cents, currency, condition, condition_label, observed_at)
SELECT id, ?, 'EUR', ?, ?, ? FROM items WHERE id = 'sample-kindle-paperwhite'`, offer.amount, offer.condition, offer.label,
			now.Add(-time.Duration(offer.hoursAgo)*time.Hour).Format(timestampLayout)); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO second_hand_offer_observations
(item_id, amount_cents, currency, condition, condition_label, observed_at)
SELECT id, 8995, 'EUR', 'good', 'Buone condizioni', ? FROM items WHERE id = 'sample-nike-air-max'`, now.Add(-5*time.Hour).Format(timestampLayout))
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) List(ctx context.Context, ownerID int64) ([]model.Item, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id FROM items WHERE owner_id = ? AND tracked = 1 ORDER BY added_at DESC, id DESC", ownerID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, 100)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.Join(err, rows.Close())
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	items := make([]model.Item, 0, len(ids))
	for _, id := range ids {
		item, err := s.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Store) Get(ctx context.Context, id string) (model.Item, error) {
	return s.get(ctx, id, false)
}

func (s *Store) GetWithHistory(ctx context.Context, id string) (model.Item, error) {
	return s.get(ctx, id, true)
}

// get reads the item in one read transaction, so a collection recorded meanwhile is seen whole or not at all.
func (s *Store) get(ctx context.Context, id string, includeHistory bool) (model.Item, error) {
	var item model.Item
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return item, err
	}
	defer tx.Rollback()
	var asin, title, thumbnail, next, stopped sql.NullString
	var added string
	err = tx.QueryRowContext(ctx, `SELECT id, title, platform, listing_id, asin, marketplace, url, thumbnail_url, next_check_at, added_at, purchase_goal, amazon_stopped_at FROM items WHERE id = ?`, id).
		Scan(&item.ID, &title, &item.Platform, &item.ListingID, &asin, &item.Marketplace, &item.URL, &thumbnail, &next, &added, &item.PurchaseGoal, &stopped)
	if err != nil {
		return item, err
	}
	item.AmazonStoppedAt = optionalTimestamp(stopped)
	if item.Platform == "amazon" && asin.Valid {
		item.ASIN = &asin.String
	}
	item.Title = nullString(title)
	item.ThumbnailURL = nullString(thumbnail)
	item.AddedAt = parseTimestamp(added)
	if next.Valid {
		parsed := parseTimestamp(next.String)
		item.NextCheckAt = &parsed
	}
	item.LastThreeDetections = make([]model.Observation, 0, 3)
	prices, err := tx.QueryContext(ctx, `
WITH ordered_observations AS (
  SELECT id, amount_cents, currency, observed_at, is_old_price,
         LAG(amount_cents) OVER (ORDER BY observed_at, id) AS previous_amount
  FROM price_observations
  WHERE item_id = ?
), price_periods AS (
  SELECT id, amount_cents, currency, observed_at, is_old_price,
         SUM(CASE WHEN previous_amount IS NULL OR amount_cents != previous_amount THEN 1 ELSE 0 END)
           OVER (ORDER BY observed_at, id) AS period_id
  FROM ordered_observations
), latest_in_period AS (
  SELECT id, amount_cents, currency, observed_at, is_old_price,
         ROW_NUMBER() OVER (PARTITION BY period_id ORDER BY observed_at DESC, id DESC) AS period_position
  FROM price_periods
)
SELECT amount_cents, currency, observed_at, is_old_price
FROM latest_in_period
WHERE period_position = 1
ORDER BY observed_at DESC, id DESC
LIMIT 3`, id)
	if err != nil {
		return item, err
	}
	for prices.Next() {
		var observation model.Observation
		var timestamp string
		if err := prices.Scan(&observation.AmountCents, &observation.Currency, &timestamp, &observation.OldPrice); err != nil {
			return item, errors.Join(err, prices.Close())
		}
		observation.Timestamp = observationTimestamp(timestamp)
		item.LastThreeDetections = append(item.LastThreeDetections, observation)
	}
	if err := prices.Err(); err != nil {
		return item, errors.Join(err, prices.Close())
	}
	if err := prices.Close(); err != nil {
		return item, err
	}
	if len(item.LastThreeDetections) > 0 {
		latest := item.LastThreeDetections[0]
		item.LatestPrice = &latest
	}
	if includeHistory {
		item.PriceHistory = make([]model.Observation, 0)
		historyRows, err := tx.QueryContext(ctx, `SELECT amount_cents, currency, observed_at, is_old_price FROM price_observations
WHERE item_id = ? ORDER BY observed_at DESC, id DESC`, id)
		if err != nil {
			return item, err
		}
		for historyRows.Next() {
			var observation model.Observation
			var timestamp string
			if err := historyRows.Scan(&observation.AmountCents, &observation.Currency, &timestamp, &observation.OldPrice); err != nil {
				return item, errors.Join(err, historyRows.Close())
			}
			observation.Timestamp = observationTimestamp(timestamp)
			item.PriceHistory = append(item.PriceHistory, observation)
		}
		if err := historyRows.Err(); err != nil {
			return item, errors.Join(err, historyRows.Close())
		}
		if err := historyRows.Close(); err != nil {
			return item, err
		}
	}
	if item.Platform == "amazon" {
		item.SecondHandOffer = &model.SecondHandOffer{Status: "pending", LastThreeDetections: make([]model.SecondHandObservation, 0, 3)}
		var usedStatus, usedChecked string
		err = tx.QueryRowContext(ctx, "SELECT status, checked_at FROM second_hand_offer_checks WHERE item_id = ?", id).Scan(&usedStatus, &usedChecked)
		if err == nil {
			item.SecondHandOffer.Status = usedStatus
			checked := parseTimestamp(usedChecked)
			item.SecondHandOffer.LastCheckedAt = &checked
		} else if !errors.Is(err, sql.ErrNoRows) {
			return item, err
		}
		usedRows, err := tx.QueryContext(ctx, `SELECT amount_cents, currency, condition, condition_label, observed_at FROM second_hand_offer_observations
WHERE item_id = ? ORDER BY observed_at DESC, id DESC LIMIT 3`, id)
		if err != nil {
			return item, err
		}
		for usedRows.Next() {
			var detection model.SecondHandObservation
			var observed string
			if err := usedRows.Scan(&detection.AmountCents, &detection.Currency, &detection.Condition, &detection.ConditionLabel, &observed); err != nil {
				return item, errors.Join(err, usedRows.Close())
			}
			detection.Timestamp = parseTimestamp(observed)
			item.SecondHandOffer.LastThreeDetections = append(item.SecondHandOffer.LastThreeDetections, detection)
		}
		if err := usedRows.Err(); err != nil {
			return item, errors.Join(err, usedRows.Close())
		}
		if err := usedRows.Close(); err != nil {
			return item, err
		}
		if len(item.SecondHandOffer.LastThreeDetections) > 0 {
			latest := item.SecondHandOffer.LastThreeDetections[0]
			item.SecondHandOffer.LatestDetection = &latest
		}
		if includeHistory {
			item.SecondHandOffer.PriceHistory = make([]model.SecondHandObservation, 0)
			allUsedRows, err := tx.QueryContext(ctx, `SELECT amount_cents, currency, condition, condition_label, observed_at
FROM second_hand_offer_observations WHERE item_id = ? ORDER BY observed_at DESC, id DESC`, id)
			if err != nil {
				return item, err
			}
			for allUsedRows.Next() {
				var detection model.SecondHandObservation
				var observed string
				if err := allUsedRows.Scan(&detection.AmountCents, &detection.Currency, &detection.Condition, &detection.ConditionLabel, &observed); err != nil {
					return item, errors.Join(err, allUsedRows.Close())
				}
				detection.Timestamp = parseTimestamp(observed)
				item.SecondHandOffer.PriceHistory = append(item.SecondHandOffer.PriceHistory, detection)
			}
			if err := allUsedRows.Err(); err != nil {
				return item, errors.Join(err, allUsedRows.Close())
			}
			if err := allUsedRows.Close(); err != nil {
				return item, err
			}
		}
	}
	var result, attempted string
	var message sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT result, attempted_at, message FROM collection_attempts WHERE item_id = ? ORDER BY attempted_at DESC, id DESC LIMIT 1`, id).Scan(&result, &attempted, &message)
	if err == nil {
		attempt := &model.Attempt{Result: result, Timestamp: parseTimestamp(attempted), Message: nullString(message)}
		item.LastAttempt = attempt
	} else if !errors.Is(err, sql.ErrNoRows) {
		return item, err
	}
	item.Status = statusFor(item.LatestPrice, item.LastAttempt, s.config.StaleAfter)
	return item, nil
}

func statusFor(price *model.Observation, attempt *model.Attempt, staleAfter time.Duration) string {
	if attempt == nil {
		return "pending"
	}
	if attempt.Result == "unavailable" {
		return "unavailable"
	}
	if attempt.Result != "success" {
		return "retrieval_error"
	}
	if price == nil {
		return "pending"
	}
	if price.Timestamp == nil || time.Since(*price.Timestamp) > staleAfter {
		return "stale"
	}
	return "active"
}

func (s *Store) IsCanonicalTracked(ctx context.Context, ownerID int64, canonicalURL string) (bool, error) {
	var exists int
	err := s.db.QueryRowContext(ctx, "SELECT 1 FROM items WHERE owner_id = ? AND canonical_url = ? AND tracked = 1", ownerID, canonicalURL).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) Insert(ctx context.Context, item model.Listing, canonicalURL string, nextCheck time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO items (id, asin, platform, listing_id, marketplace, canonical_url, url, next_check_at, added_at, purchase_goal, owner_id)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, item.ID, item.ASIN, item.Platform, item.ListingID, item.Marketplace, canonicalURL, item.URL,
		nextCheck.UTC().Format(timestampLayout), time.Now().UTC().Format(timestampLayout), item.PurchaseGoal, item.OwnerID)
	return err
}

func (s *Store) SetNextCheck(ctx context.Context, id string, next time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE items SET next_check_at = ? WHERE id = ?", next.UTC().Format(timestampLayout), id)
	return err
}

// NextCheck returns the item's next scheduled check; ok is false when it has none.
func (s *Store) NextCheck(ctx context.Context, id string) (next time.Time, ok bool, err error) {
	var stored sql.NullString
	if err := s.db.QueryRowContext(ctx, "SELECT next_check_at FROM items WHERE id = ?", id).Scan(&stored); err != nil {
		return time.Time{}, false, err
	}
	return parseTimestamp(stored.String), stored.Valid, nil
}

func (s *Store) SetNextChecks(ctx context.Context, ids []string, next time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stamp := next.UTC().Format(timestampLayout)
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, "UPDATE items SET next_check_at = ? WHERE id = ?", stamp, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ItemRef identifies a tracked item for Refresh all prices.
type ItemRef struct {
	ID       string
	Platform string
	Stopped  bool // Amazon checks of the item are stopped
}

// ItemRefs returns the tracked items of an owner, newest first.
func (s *Store) ItemRefs(ctx context.Context, ownerID int64) ([]ItemRef, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, platform, amazon_stopped_at IS NOT NULL FROM items WHERE owner_id = ? AND tracked = 1 ORDER BY added_at DESC, id DESC", ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	refs := make([]ItemRef, 0, 100)
	for rows.Next() {
		var ref ItemRef
		if err := rows.Scan(&ref.ID, &ref.Platform, &ref.Stopped); err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, rows.Err()
}

func (s *Store) DueIDs(ctx context.Context, now time.Time) ([]string, error) {
	checks, err := s.DueChecks(ctx, now)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(checks))
	for _, check := range checks {
		ids = append(ids, check.ID)
	}
	return ids, nil
}

// DueCheck is a due scheduled check: the item and the time it was due at.
type DueCheck struct {
	ID    string
	DueAt time.Time
}

// DueChecks returns the due checks of the tracked items that are not stopped, oldest first.
func (s *Store) DueChecks(ctx context.Context, now time.Time) ([]DueCheck, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, next_check_at FROM items WHERE tracked = 1 AND amazon_stopped_at IS NULL AND next_check_at IS NOT NULL AND next_check_at <= ? ORDER BY next_check_at ASC", now.UTC().Format(timestampLayout))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	checks := make([]DueCheck, 0)
	for rows.Next() {
		var check DueCheck
		var dueAt string
		if err := rows.Scan(&check.ID, &dueAt); err != nil {
			return nil, err
		}
		check.DueAt = parseTimestamp(dueAt)
		checks = append(checks, check)
	}
	return checks, rows.Err()
}

func (s *Store) Listing(ctx context.Context, id string) (model.Listing, error) {
	var item model.Listing
	err := s.db.QueryRowContext(ctx, "SELECT id, platform, listing_id, asin, marketplace, url, purchase_goal, owner_id FROM items WHERE id = ?", id).
		Scan(&item.ID, &item.Platform, &item.ListingID, &item.ASIN, &item.Marketplace, &item.URL, &item.PurchaseGoal, &item.OwnerID)
	return item, err
}

// SetPurchaseGoal replaces the item's purchase goal and reports whether the item exists.
func (s *Store) SetPurchaseGoal(ctx context.Context, id, goal string) (bool, error) {
	result, err := s.db.ExecContext(ctx, "UPDATE items SET purchase_goal = ? WHERE id = ?", goal, id)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

// PurchaseGoals returns the distinct non-empty purchase goals of the owner's tracked items (LeBoncoin and Amazon), unordered.
func (s *Store) PurchaseGoals(ctx context.Context, ownerID int64) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT DISTINCT purchase_goal FROM items WHERE owner_id = ? AND tracked = 1 AND purchase_goal <> ''", ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	goals := []string{}
	for rows.Next() {
		var goal string
		if err := rows.Scan(&goal); err != nil {
			return nil, err
		}
		goals = append(goals, goal)
	}
	return goals, rows.Err()
}

func (s *Store) RecordSuccess(ctx context.Context, id string, result model.CollectionResult, timestamp time.Time) error {
	return s.RecordCollection(ctx, id, result, timestamp)
}

func (s *Store) RecordCollection(ctx context.Context, id string, result model.CollectionResult, timestamp time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stamp := timestamp.UTC().Format(timestampLayout)
	var attemptMessage any
	if result.Result == "success" {
		if _, err := tx.ExecContext(ctx, "INSERT INTO price_observations (item_id, amount_cents, currency, observed_at) VALUES (?, ?, 'EUR', ?)", id, result.AmountCents, stamp); err != nil {
			return err
		}
		if result.OldPriceCents != nil {
			oldStamp := "" // sorts before every timestamp, so an undated old price is the oldest
			if result.OldPriceAt != nil {
				oldStamp = result.OldPriceAt.UTC().Format(timestampLayout)
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO price_observations (item_id, amount_cents, currency, observed_at, is_old_price) VALUES (?, ?, 'EUR', ?, 1)", id, *result.OldPriceCents, oldStamp); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "UPDATE items SET title = COALESCE(?, title), thumbnail_url = COALESCE(?, thumbnail_url) WHERE id = ?", result.Title, result.ThumbnailURL, id); err != nil {
			return err
		}
	} else {
		attemptMessage = result.Message
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO collection_attempts (item_id, result, attempted_at, message) VALUES (?, ?, ?, ?)", id, result.Result, stamp, attemptMessage); err != nil {
		return err
	}
	var platform string
	if err := tx.QueryRowContext(ctx, "SELECT platform FROM items WHERE id = ?", id).Scan(&platform); err != nil {
		return err
	}
	if platform == "amazon" {
		usedStatus := result.SecondHandStatus
		if usedStatus != "available" && usedStatus != "not_found" && usedStatus != "check_error" {
			usedStatus = "check_error"
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO second_hand_offer_checks (item_id, status, checked_at) VALUES (?, ?, ?)
ON CONFLICT(item_id) DO UPDATE SET status = excluded.status, checked_at = excluded.checked_at`, id, usedStatus, stamp); err != nil {
			return err
		}
		if usedStatus == "available" {
			if _, err := tx.ExecContext(ctx, `INSERT INTO second_hand_offer_observations
(item_id, amount_cents, currency, condition, condition_label, observed_at) VALUES (?, ?, 'EUR', ?, ?, ?)`, id,
				result.SecondHandAmountCents, result.SecondHandCondition, result.SecondHandConditionLabel, stamp); err != nil {
				return err
			}
		}
		if result.CustomerRating != nil {
			if err := recordAmazonRating(ctx, tx, id, *result.CustomerRating); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) RecordFailure(ctx context.Context, id, result, message string, timestamp time.Time) error {
	return s.RecordCollection(ctx, id, model.CollectionResult{Result: result, Message: message, SecondHandStatus: "check_error"}, timestamp)
}

func (s *Store) Delete(ctx context.Context, ownerID int64, id string) (bool, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM items WHERE id = ? AND owner_id = ?", id, ownerID)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

func nullString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func parseTimestamp(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}
	}
	return parsed.UTC()
}

func IsUniqueConstraint(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique constraint")
}

// ErrSessionChanged reports that the stored LeBoncoin session revision differs from the expected one.
var ErrSessionChanged = errors.New("LeBoncoin session changed")

// LeboncoinSessionOutcome is what a session-assisted attempt reports to the store.
type LeboncoinSessionOutcome struct {
	Attempt   string // accepted, rejected or failed
	Renewed   bool
	Value     string
	ExpiresAt *time.Time
	Revoked   bool
}

type leboncoinSessionRow struct {
	value, expiresAt, revokedAt, updatedAt, lastAttemptAt, lastAttemptOutcome sql.NullString
	revision                                                                  int64
}

type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func readLeboncoinSession(ctx context.Context, q rowQuerier, ownerID int64) (leboncoinSessionRow, error) {
	var row leboncoinSessionRow
	err := q.QueryRowContext(ctx, `SELECT value, expires_at, revoked_at, revision, updated_at, last_attempt_at, last_attempt_outcome
FROM leboncoin_session WHERE owner_id = ?`, ownerID).Scan(&row.value, &row.expiresAt, &row.revokedAt, &row.revision, &row.updatedAt, &row.lastAttemptAt, &row.lastAttemptOutcome)
	return row, err
}

func (row leboncoinSessionRow) model(now time.Time) model.LeboncoinSession {
	session := model.LeboncoinSession{
		Value:     nullString(row.value),
		Revision:  row.revision,
		UpdatedAt: optionalTimestamp(row.updatedAt),
		ExpiresAt: optionalTimestamp(row.expiresAt),
		RevokedAt: optionalTimestamp(row.revokedAt),
	}
	session.Saved = session.Value != nil
	session.Hint = model.SecretHint(session.Value)
	switch {
	case session.Value == nil:
		session.Status = "none"
	case session.RevokedAt != nil:
		session.Status = "revoked"
	case session.ExpiresAt != nil && !session.ExpiresAt.After(now):
		session.Status = "expired"
	default:
		session.Status = "active"
	}
	if row.lastAttemptAt.Valid && row.lastAttemptOutcome.Valid {
		session.LastAttempt = &model.LeboncoinSessionAttempt{Outcome: row.lastAttemptOutcome.String, AttemptedAt: parseTimestamp(row.lastAttemptAt.String)}
	}
	return session
}

// LeboncoinSession returns the saved session with its status derived at the current time.
func (s *Store) LeboncoinSession(ctx context.Context, ownerID int64) (model.LeboncoinSession, error) {
	return s.leboncoinSessionAt(ctx, ownerID, time.Now())
}

func (s *Store) leboncoinSessionAt(ctx context.Context, ownerID int64, now time.Time) (model.LeboncoinSession, error) {
	if err := s.ensureSettings(ctx, ownerID); err != nil {
		return model.LeboncoinSession{}, err
	}
	row, err := readLeboncoinSession(ctx, s.db, ownerID)
	if err != nil {
		return model.LeboncoinSession{}, err
	}
	return row.model(now), nil
}

// SaveLeboncoinSession replaces (or, with a nil value, clears) the session if
// the stored revision still equals expectedRevision. Clearing an empty session
// changes nothing.
func (s *Store) SaveLeboncoinSession(ctx context.Context, ownerID int64, value *string, expectedRevision int64, now time.Time) (model.LeboncoinSession, error) {
	if err := s.ensureSettings(ctx, ownerID); err != nil {
		return model.LeboncoinSession{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.LeboncoinSession{}, err
	}
	defer tx.Rollback()
	session, err := saveLeboncoinSessionTx(ctx, tx, ownerID, value, expectedRevision, now)
	if err != nil {
		return model.LeboncoinSession{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.LeboncoinSession{}, err
	}
	return session, nil
}

// ReplaceLeboncoinSession replaces the owner's session with value whatever its stored revision is
// (a renewal gives the new value precedence, FR-LBC-REN-007). Same effect as an operator save:
// revision + 1, expiry, revocation and last attempt cleared, updated_at = now.
func (s *Store) ReplaceLeboncoinSession(ctx context.Context, ownerID int64, value string, now time.Time) (model.LeboncoinSession, error) {
	if err := s.ensureSettings(ctx, ownerID); err != nil {
		return model.LeboncoinSession{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.LeboncoinSession{}, err
	}
	defer tx.Rollback()
	row, err := readLeboncoinSession(ctx, tx, ownerID)
	if err != nil {
		return model.LeboncoinSession{}, err
	}
	session, err := saveLeboncoinSessionTx(ctx, tx, ownerID, &value, row.revision, now)
	if err != nil {
		return model.LeboncoinSession{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.LeboncoinSession{}, err
	}
	return session, nil
}

// saveLeboncoinSessionTx applies the SaveLeboncoinSession rules inside tx.
func saveLeboncoinSessionTx(ctx context.Context, tx *sql.Tx, ownerID int64, value *string, expectedRevision int64, now time.Time) (model.LeboncoinSession, error) {
	row, err := readLeboncoinSession(ctx, tx, ownerID)
	if err != nil {
		return model.LeboncoinSession{}, err
	}
	if row.revision != expectedRevision {
		return model.LeboncoinSession{}, ErrSessionChanged
	}
	if value == nil && !row.value.Valid {
		return row.model(now), nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE leboncoin_session SET value = ?, expires_at = NULL, revoked_at = NULL,
last_attempt_at = NULL, last_attempt_outcome = NULL, revision = revision + 1, updated_at = ?
WHERE owner_id = ? AND revision = ?`, value, now.UTC().Format(timestampLayout), ownerID, expectedRevision); err != nil {
		return model.LeboncoinSession{}, err
	}
	row, err = readLeboncoinSession(ctx, tx, ownerID)
	if err != nil {
		return model.LeboncoinSession{}, err
	}
	return row.model(now), nil
}

// FinishLeboncoinSessionAttempt records a session-assisted attempt's renewal,
// revocation and outcome, only if the session revision is still startRevision.
// It reports whether the update was applied.
func (s *Store) FinishLeboncoinSessionAttempt(ctx context.Context, ownerID, startRevision int64, outcome LeboncoinSessionOutcome, now time.Time) (bool, error) {
	if err := s.ensureSettings(ctx, ownerID); err != nil {
		return false, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	row, err := readLeboncoinSession(ctx, tx, ownerID)
	if err != nil {
		return false, err
	}
	if row.revision != startRevision {
		return false, nil
	}
	stamp := sql.NullString{String: now.UTC().Format(timestampLayout), Valid: true}
	next := row
	if outcome.Revoked {
		next.revokedAt = stamp
		next.revision++
		next.updatedAt = stamp
	} else if outcome.Renewed {
		renewedExpiry := optionalTimestampText(outcome.ExpiresAt)
		if !row.value.Valid || row.value.String != outcome.Value {
			next.value = sql.NullString{String: outcome.Value, Valid: true}
			next.expiresAt = renewedExpiry
			next.revokedAt = sql.NullString{}
			next.revision++
			next.updatedAt = stamp
		} else {
			// An expiry-only change is invisible in Settings and keeps the revision.
			next.expiresAt = renewedExpiry
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE leboncoin_session SET value = ?, expires_at = ?, revoked_at = ?, revision = ?,
updated_at = ?, last_attempt_at = ?, last_attempt_outcome = ? WHERE owner_id = ? AND revision = ?`,
		next.value, next.expiresAt, next.revokedAt, next.revision, next.updatedAt, stamp, outcome.Attempt, ownerID, startRevision); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// observationTimestamp returns nil for an undated old price (”).
func observationTimestamp(value string) *time.Time {
	if value == "" {
		return nil
	}
	parsed := parseTimestamp(value)
	return &parsed
}

func optionalTimestamp(value sql.NullString) *time.Time {
	if !value.Valid {
		return nil
	}
	parsed := parseTimestamp(value.String)
	return &parsed
}

func optionalTimestampText(value *time.Time) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: value.UTC().Format(timestampLayout), Valid: true}
}
