package main

import (
	"database/sql"
	"errors"
	"time"

	_ "modernc.org/sqlite"
)

// URL represents a stored URL mapping
type URL struct {
	ID int64
	ShortCode string
	OriginalURL string
	HitCount int64
	CreatedAt time.Time
}

// InitDB opens SQLite and creates the table if neaded
func InitDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// Tune SQLite for performance
	_, err = db.Exec(`PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL;`)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS urls (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			short_code TEXT NOT NULL UNIQUE,
			original_url TEXT NOT NULL,
			hit_count INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)

	if err != nil {
		return nil, err
	}

	return db, nil
}

// SaveURL inserts a new short code -> original URL mapping
func SaveURL(db *sql.DB, shortCode, originalURL string) error {
	_, err := db.Exec(
		`INSERT INTO urls (short_code, original_url) VALUES (?, ?)`,
		shortCode, originalURL,
	)
	return err
}

// GetURL looks up the original URL by short code and increments hit count
func GetURL(db *sql.DB, shortCode string) (*URL, error) {
	row := db.QueryRow(
		`SELECT id, short_code, original_url, hit_count, created_at FROM urls WHERE short_code = ?`,
		shortCode,
	)

	var u URL
	err := row.Scan(&u.ID, &u.ShortCode, &u.OriginalURL, &u.HitCount, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // not found
		}
		return nil, err
	}

	// Increment hit counter asynchronously
	go func() {
		_, _ = db.Exec(`UPDATE urls SET hit_count = hit_count + 1 WHERE id = ?`, shortCode)
	}()

	return &u, nil
}

// CodeExists checks if a short code is already taken
func CodeExists(db *sql.DB, code string) (bool, error) {
	var count int
	err := db.QueryRow(`SELECT COUNT(1) FROM urls WHERE short_code = ?`, code).Scan(&count)
	return count > 0, err
}