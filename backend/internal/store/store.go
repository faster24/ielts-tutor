// Package store keeps finished topic tests in SQLite (data/speak.db). The only package that talks SQL.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // pure-Go driver "sqlite"
)

const schema = `CREATE TABLE IF NOT EXISTS sessions (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	topic_id    TEXT NOT NULL,
	overall     REAL NOT NULL,
	created_at  TEXT NOT NULL,
	report_json TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS sessions_created ON sessions(created_at);`

type Store struct{ db *sql.DB }

// Session is one saved test. Report is the full report JSON as the API returned it.
type Session struct {
	ID        int64           `json:"id"`
	TopicID   string          `json:"topicId"`
	Overall   float64         `json:"overall"`
	CreatedAt time.Time       `json:"createdAt"`
	Report    json.RawMessage `json:"report,omitempty"`
}

// Open creates the database file and its folder if needed and applies the schema.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // single local user; one writer avoids SQLITE_BUSY
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: migrate %s: %w", path, err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// SaveSession stores a finished test and returns its id.
func (s *Store) SaveSession(ctx context.Context, topicID string, overall float64, report []byte) (int64, error) {
	if !json.Valid(report) {
		return 0, fmt.Errorf("store: report is not JSON")
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO sessions (topic_id, overall, created_at, report_json) VALUES (?, ?, ?, ?)`,
		topicID, overall, time.Now().UTC().Format(time.RFC3339Nano), string(report))
	if err != nil {
		return 0, fmt.Errorf("store: save session: %w", err)
	}
	return res.LastInsertId()
}

// Sessions lists saved tests newest first, without their reports.
func (s *Store) Sessions(ctx context.Context, limit int) ([]Session, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, topic_id, overall, created_at FROM sessions ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("store: list sessions: %w", err)
	}
	defer rows.Close()
	out := []Session{}
	for rows.Next() {
		var x Session
		var created string
		if err := rows.Scan(&x.ID, &x.TopicID, &x.Overall, &created); err != nil {
			return nil, err
		}
		x.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		out = append(out, x)
	}
	return out, rows.Err()
}

// Session returns one saved test with its report. ok=false if there is none with that id.
func (s *Store) Session(ctx context.Context, id int64) (Session, bool, error) {
	var x Session
	var created, report string
	err := s.db.QueryRowContext(ctx, `SELECT id, topic_id, overall, created_at, report_json FROM sessions WHERE id = ?`, id).
		Scan(&x.ID, &x.TopicID, &x.Overall, &created, &report)
	if err == sql.ErrNoRows {
		return Session{}, false, nil
	}
	if err != nil {
		return Session{}, false, fmt.Errorf("store: get session: %w", err)
	}
	x.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	x.Report = json.RawMessage(report)
	return x, true, nil
}
