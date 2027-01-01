package hub

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3" // registers the "sqlite3" driver
)

const schema = `
CREATE TABLE IF NOT EXISTS desired (
	service TEXT PRIMARY KEY,
	image	TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS reported (
	service TEXT PRIMARY KEY,
	image   TEXT NOT NULL,
	healthy INTEGER NOT NULL,
	seen_at INTEGER NOT NULL -- seconds since 1970
);

CREATE TABLE IF NOT EXISTS plans (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	service    TEXT NOT NULL,
	from_image TEXT NOT NULL,
	to_image   TEXT NOT NULL,
	status     TEXT NOT NULL DEFAULT 'open'
		CHECK (status IN ('open', 'succeeded', 'rolled_back', 'failed', 'cancelled')),
	reason     TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS one_open_plan
	ON plans (service) WHERE status = 'open';

-- What is rolled back right now.
CREATE TABLE IF NOT EXISTS pins (
	service TEXT NOT NULL,
	feature TEXT NOT NULL,
	PRIMARY KEY (service, feature)
);

-- Everything that ever happened to a pin. Rows are only added.
CREATE TABLE IF NOT EXISTS pin_events (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	service    TEXT NOT NULL,
	feature    TEXT NOT NULL,
	action     TEXT NOT NULL CHECK (action IN ('pinned', 'unpinned')),
	reason     TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- What each router saw last. One row per service.
CREATE TABLE IF NOT EXISTS routers (
	service    TEXT PRIMARY KEY,
	body       TEXT NOT NULL,
	updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Which running copy is new and which is old. One row per service.
CREATE TABLE IF NOT EXISTS versions (
	service TEXT PRIMARY KEY,
	body    TEXT NOT NULL
);

-- A new copy that only some visitors get. Ship keeps renewing it.
CREATE TABLE IF NOT EXISTS canaries (
	service    TEXT PRIMARY KEY,
	body       TEXT NOT NULL,
	renewed_at INTEGER NOT NULL -- seconds since 1970
);

-- Every ship, with its steps and their output.
CREATE TABLE IF NOT EXISTS runs (
	service    TEXT NOT NULL,
	id         TEXT NOT NULL,
	body       TEXT NOT NULL,
	updated_at INTEGER NOT NULL, -- seconds since 1970
	PRIMARY KEY (service, id)
);

-- Every visit, added up for each minute. Kept for a day.
CREATE TABLE IF NOT EXISTS traffic (
	service TEXT NOT NULL,
	minute  INTEGER NOT NULL, -- seconds since 1970
	body    TEXT NOT NULL,
	PRIMARY KEY (service, minute)
);

-- What GitHub last said about each app's pull requests.
CREATE TABLE IF NOT EXISTS changes (
	service    TEXT PRIMARY KEY,
	body       TEXT NOT NULL,
	updated_at INTEGER NOT NULL -- seconds since 1970
);
`

// Open opens the hub's database file, creating it if needed
func Open(path string) (*Hub, error) {
	// _busy_timeout: wait up to 5 seconds if another program is using the file
	// _txlock=immediate: take the write lock when a transaction starts.
	db, err := sql.Open("sqlite3", "file:"+path+"?_busy_timeout=5000&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("set up %s: %w", path, err)
	}
	return &Hub{db: db}, nil
}

// Close the database file.
func (h *Hub) Close() error {
	return h.db.Close()
}

// inTx fn in a transaction: every change is saved, or none are
func (h *Hub) inTx(fn func(tx *sql.Tx) error) error {
	tx, err := h.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
