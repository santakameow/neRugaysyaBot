package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

// function for initialisation database with path
// that comes from .env
func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	// SQLite has one writer; bound connection/cache growth during catch-up.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            user_id INTEGER PRIMARY KEY,
            swear_count INTEGER NOT NULL DEFAULT 0
        );
        CREATE TABLE IF NOT EXISTS chat_users (
            chat_id INTEGER NOT NULL,
            user_id INTEGER NOT NULL,
            name TEXT NOT NULL,
            is_bot INTEGER NOT NULL,
            PRIMARY KEY (chat_id, user_id)
        );
    `)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("create users table: %w", err)
	}

	// CREATE TABLE IF NOT EXISTS wont fix a pre existing table with the
	// wrong schema (eg a dev/test file). Fail fast with a clear message
	// instead of cryptic "no such column" errors at query time.
	rows, err := db.Query(`PRAGMA table_info(users)`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("inspect users table: %w", err)
	}
	defer rows.Close()

	cols := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			db.Close()
			return nil, fmt.Errorf("inspect users table: %w", err)
		}
		cols[name] = true
	}
	if err := rows.Err(); err != nil {
		db.Close()
		return nil, fmt.Errorf("inspect users table: %w", err)
	}
	if !cols["user_id"] || !cols["swear_count"] {
		db.Close()
		return nil, fmt.Errorf("table users has unexpected schema (have columns %v, want user_id and swear_count); move the stale db file aside and restart", cols)
	}

	return db, nil
}

// incrementSwearCount adds the words from one message and returns the new
// total atomically, so concurrent messages get distinct achievement ranges.
func incrementSwearCount(ctx context.Context, db *sql.DB, userID int64, words int) (int, error) {
	var count int
	err := db.QueryRowContext(ctx, `
        INSERT INTO users (user_id, swear_count)
        VALUES (?, ?)
        ON CONFLICT(user_id)
        DO UPDATE SET swear_count = swear_count + excluded.swear_count
        RETURNING swear_count
    `, userID, words).Scan(&count)
	return count, err
}

// resetSwearCount also initializes users who do not have a count yet.
func resetSwearCount(ctx context.Context, db *sql.DB, userID int64) error {
	_, err := db.ExecContext(ctx, `
        INSERT INTO users (user_id, swear_count)
        VALUES (?, 0)
        ON CONFLICT(user_id)
        DO UPDATE SET swear_count = 0
    `, userID)
	return err
}

// function to get swear count, returns int
// can be useful somewhere, i dont know
// unknown users have count 0 (no row yet), not an error
func getSwearCount(ctx context.Context, db *sql.DB, userID int64) (int, error) {
	var count int

	err := db.QueryRowContext(ctx,
		"SELECT swear_count FROM users WHERE user_id = ?",
		userID,
	).Scan(&count)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	return count, nil
}
