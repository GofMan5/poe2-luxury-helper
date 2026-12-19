// Package sqlite implements domain.Store using pure-Go modernc.org/sqlite (CGO_ENABLED=0).
package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // pure-Go SQLite driver

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

// Store persists snapshots, HTTP caches, widget layouts, live searches, and trade history.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) a WAL-mode SQLite database at dbPath and runs schema migrations.
func Open(ctx context.Context, dbPath string) (*Store, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
			return nil, fmt.Errorf("create sqlite dir: %w", err)
		}
	}
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=cache_size(-8000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate(ctx context.Context) error {
	schema := `
CREATE TABLE IF NOT EXISTS economy_snapshots (
	league     TEXT PRIMARY KEY,
	payload    BLOB NOT NULL,
	updated_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS http_cache (
	cache_key  TEXT PRIMARY KEY,
	etag       TEXT NOT NULL,
	body       BLOB NOT NULL,
	updated_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS widget_layouts (
	widget_id  TEXT PRIMARY KEY,
	payload    BLOB NOT NULL,
	updated_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS live_searches (
	id         TEXT PRIMARY KEY,
	payload    BLOB NOT NULL,
	updated_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS trade_history (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	ts          INTEGER NOT NULL,
	kind        TEXT NOT NULL,
	direction   TEXT NOT NULL,
	player_name TEXT NOT NULL,
	item_name   TEXT NOT NULL,
	price_text  TEXT NOT NULL,
	league      TEXT NOT NULL,
	tab_info    TEXT NOT NULL,
	message     TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_trade_history_ts ON trade_history(ts DESC);
`
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("migrate sqlite schema: %w", err)
	}
	return nil
}

// SaveEconomySnapshot stores the latest serialized snapshot for a league.
func (s *Store) SaveEconomySnapshot(ctx context.Context, snap *domain.EconomySnapshot) error {
	if snap == nil {
		return nil
	}
	data, err := json.Marshal(snap)
	if err != nil {
		return fmt.Errorf("marshal economy snapshot: %w", err)
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO economy_snapshots(league, payload, updated_at) VALUES(?, ?, ?)
		 ON CONFLICT(league) DO UPDATE SET payload = excluded.payload, updated_at = excluded.updated_at`,
		snap.League, data, time.Now().Unix(),
	)
	if err != nil {
		return fmt.Errorf("save economy snapshot: %w", err)
	}
	return nil
}

// LoadEconomySnapshot loads the last cached snapshot for a league, or nil if absent.
func (s *Store) LoadEconomySnapshot(ctx context.Context, league string) (*domain.EconomySnapshot, error) {
	var data []byte
	err := s.db.QueryRowContext(ctx,
		`SELECT payload FROM economy_snapshots WHERE league = ?`, league,
	).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load economy snapshot: %w", err)
	}
	var snap domain.EconomySnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, fmt.Errorf("unmarshal economy snapshot: %w", err)
	}
	return &snap, nil
}

// SaveHTTPCache stores an HTTP body along with its ETag.
func (s *Store) SaveHTTPCache(ctx context.Context, key, etag string, body []byte) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO http_cache(cache_key, etag, body, updated_at) VALUES(?, ?, ?, ?)
		 ON CONFLICT(cache_key) DO UPDATE SET etag = excluded.etag, body = excluded.body, updated_at = excluded.updated_at`,
		key, etag, body, time.Now().Unix(),
	)
	if err != nil {
		return fmt.Errorf("save http cache: %w", err)
	}
	return nil
}

// LoadHTTPCache retrieves a cached HTTP body and ETag.
func (s *Store) LoadHTTPCache(ctx context.Context, key string) (string, []byte, bool, error) {
	var etag string
	var body []byte
	err := s.db.QueryRowContext(ctx,
		`SELECT etag, body FROM http_cache WHERE cache_key = ?`, key,
	).Scan(&etag, &body)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, false, nil
	}
	if err != nil {
		return "", nil, false, fmt.Errorf("load http cache: %w", err)
	}
	return etag, body, true, nil
}

// SaveWidgetLayouts persists widget positions/pin states inside one transaction.
func (s *Store) SaveWidgetLayouts(ctx context.Context, layouts []domain.WidgetLayout) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin widget layout tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO widget_layouts(widget_id, payload, updated_at) VALUES(?, ?, ?)
		 ON CONFLICT(widget_id) DO UPDATE SET payload = excluded.payload, updated_at = excluded.updated_at`,
	)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()

	now := time.Now().Unix()
	for _, l := range layouts {
		data, mErr := json.Marshal(l)
		if mErr != nil {
			return mErr
		}
		if _, eErr := stmt.ExecContext(ctx, string(l.ID), data, now); eErr != nil {
			return eErr
		}
	}
	return tx.Commit()
}

// LoadWidgetLayouts returns all saved widget layouts.
func (s *Store) LoadWidgetLayouts(ctx context.Context) ([]domain.WidgetLayout, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT payload FROM widget_layouts`)
	if err != nil {
		return nil, fmt.Errorf("query widget layouts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []domain.WidgetLayout
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var l domain.WidgetLayout
		if err := json.Unmarshal(data, &l); err == nil {
			out = append(out, l)
		}
	}
	return out, rows.Err()
}

// SaveLiveSearches replaces the saved live search list inside one transaction.
func (s *Store) SaveLiveSearches(ctx context.Context, searches []domain.LiveSearchConfig) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM live_searches`); err != nil {
		return err
	}
	now := time.Now().Unix()
	for _, ls := range searches {
		data, err := json.Marshal(ls)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO live_searches(id, payload, updated_at) VALUES(?, ?, ?)`,
			ls.ID, data, now,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LoadLiveSearches returns saved live search configurations.
func (s *Store) LoadLiveSearches(ctx context.Context) ([]domain.LiveSearchConfig, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT payload FROM live_searches`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []domain.LiveSearchConfig
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var ls domain.LiveSearchConfig
		if err := json.Unmarshal(data, &ls); err == nil {
			out = append(out, ls)
		}
	}
	return out, rows.Err()
}

// AppendTradeHistory records one trade whisper event.
func (s *Store) AppendTradeHistory(ctx context.Context, ev domain.LogEvent) error {
	ts := ev.Timestamp.Unix()
	if ev.Timestamp.IsZero() {
		ts = time.Now().Unix()
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO trade_history(ts, kind, direction, player_name, item_name, price_text, league, tab_info, message)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ts, string(ev.Kind), string(ev.Direction), ev.PlayerName, ev.ItemName, ev.PriceText, ev.League, ev.TabInfo, ev.Message,
	)
	if err != nil {
		return fmt.Errorf("append trade history: %w", err)
	}
	return nil
}

// LoadTradeHistory fetches the most recent trade events.
func (s *Store) LoadTradeHistory(ctx context.Context, limit int) ([]domain.LogEvent, error) {
	if limit <= 0 {
		limit = 25
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT ts, kind, direction, player_name, item_name, price_text, league, tab_info, message
		 FROM trade_history ORDER BY ts DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("load trade history: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []domain.LogEvent
	for rows.Next() {
		var ts int64
		var kind, dir string
		var ev domain.LogEvent
		if err := rows.Scan(&ts, &kind, &dir, &ev.PlayerName, &ev.ItemName, &ev.PriceText, &ev.League, &ev.TabInfo, &ev.Message); err != nil {
			return nil, err
		}
		ev.Timestamp = time.Unix(ts, 0)
		ev.Kind = domain.EventKind(kind)
		ev.Direction = domain.TradeDirection(dir)
		out = append(out, ev)
	}
	return out, rows.Err()
}

// Close closes the underlying SQLite connection.
func (s *Store) Close() error {
	return s.db.Close()
}
