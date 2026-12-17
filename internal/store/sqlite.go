package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS yostar_gallery (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	id_gallery VARCHAR(255) NOT NULL,
	game VARCHAR(255) NOT NULL,
	type VARCHAR(255) NOT NULL,
	file_name VARCHAR(255) NOT NULL,
	url VARCHAR(255) NOT NULL,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_yostar_gallery_game_id_type
	ON yostar_gallery (game, id_gallery, type);
`

// Key uniquely identifies a downloaded asset per game by its gallery ID and media type.
type Key struct {
	IDGallery string
	Type      string
}

// Record represents a row in yostar_gallery.
type Record struct {
	IDGallery string
	Game      string
	Type      string
	FileName  string
	URL       string
}

// Store wraps SQLite persistence for downloaded wallpapers.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at dbPath and ensures the schema exists.
func Open(ctx context.Context, dbPath string) (*Store, error) {
	isFile := dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:")
	if isFile {
		dir := filepath.Dir(dbPath)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create database directory: %w", err)
			}
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	// SQLite allows one writer at a time; a single pooled connection avoids SQLITE_BUSY under concurrency.
	db.SetMaxOpenConns(1)

	if _, err := db.ExecContext(ctx, "PRAGMA busy_timeout = 5000;"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure sqlite busy_timeout: %w", err)
	}

	if isFile {
		if _, err := db.ExecContext(ctx, "PRAGMA journal_mode = WAL;"); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("configure sqlite WAL mode: %w", err)
		}
	}

	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("initialize database schema: %w", err)
	}

	return &Store{db: db}, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// ExistingKeys returns the set of (id_gallery, type) pairs already stored for the given game.
func (s *Store) ExistingKeys(ctx context.Context, game string) (map[Key]struct{}, error) {
	rows, err := s.db.QueryContext(
		ctx,
		"SELECT id_gallery, type FROM yostar_gallery WHERE game = ?",
		game,
	)
	if err != nil {
		return nil, fmt.Errorf("query existing keys: %w", err)
	}
	defer rows.Close()

	keys := make(map[Key]struct{})
	for rows.Next() {
		var k Key
		if err := rows.Scan(&k.IDGallery, &k.Type); err != nil {
			return nil, fmt.Errorf("scan existing key: %w", err)
		}
		keys[k] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate existing keys: %w", err)
	}
	return keys, nil
}

// Insert records a downloaded wallpaper in yostar_gallery.
func (s *Store) Insert(ctx context.Context, rec Record) error {
	_, err := s.db.ExecContext(
		ctx,
		"INSERT INTO yostar_gallery(id_gallery, game, type, file_name, url) VALUES (?, ?, ?, ?, ?)",
		rec.IDGallery, rec.Game, rec.Type, rec.FileName, rec.URL,
	)
	if err != nil {
		return fmt.Errorf("insert gallery record: %w", err)
	}
	return nil
}
