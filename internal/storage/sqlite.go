// Package storage keeps vacancies in a local SQLite database, so the bot
// remembers what it has already seen and sent between runs.
package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/polinaFilippova314/job-bot/internal/job"

	_ "modernc.org/sqlite" // registers the "sqlite" driver (pure Go, no cgo)
)

const schema = `
CREATE TABLE IF NOT EXISTS jobs (
	id            TEXT PRIMARY KEY,  -- "<source>:<source id>", unique across sources
	source        TEXT NOT NULL,
	title         TEXT NOT NULL,
	company       TEXT NOT NULL,
	description   TEXT NOT NULL,
	seniority     TEXT NOT NULL,     -- JSON array, e.g. ["Junior","Mid-level"]
	locations     TEXT NOT NULL,     -- JSON array; [] means anywhere
	remote        INTEGER NOT NULL DEFAULT 0, -- 1 = fully remote
	url           TEXT NOT NULL,
	published_at  INTEGER NOT NULL,  -- Unix seconds
	salary_min    REAL,              -- NULL when the source has no salary
	first_seen_at INTEGER NOT NULL,  -- when the bot first saw it
	sent_at       INTEGER            -- NULL = not sent to Telegram yet
);
CREATE INDEX IF NOT EXISTS idx_jobs_unsent ON jobs(sent_at) WHERE sent_at IS NULL;
`

// Store is a handle to the jobs database.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the database file and makes sure the schema exists.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db %q: %w", path, err)
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create schema: %w", err)
	}
	if err := addColumnIfMissing(db, "jobs", "remote", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// addColumnIfMissing upgrades a database created by an older version of the bot.
// CREATE TABLE IF NOT EXISTS does not change a table that already exists.
func addColumnIfMissing(db *sql.DB, table, column, definition string) error {
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return fmt.Errorf("read columns of %s: %w", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("scan column name: %w", err)
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if _, err := db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, definition)); err != nil {
		return fmt.Errorf("add column %s.%s: %w", table, column, err)
	}
	return nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// SaveNew inserts jobs the bot has not seen before and skips known ones.
// It returns how many jobs were actually new.
func (s *Store) SaveNew(jobs []job.Job) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback() // no-op after a successful Commit

	stmt, err := tx.Prepare(`
		INSERT INTO jobs (id, source, title, company, description, seniority,
		                  locations, remote, url, published_at, salary_min, first_seen_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO NOTHING`)
	if err != nil {
		return 0, fmt.Errorf("prepare insert: %w", err)
	}
	defer stmt.Close()

	now := time.Now().Unix()
	inserted := 0
	for _, j := range jobs {
		seniority, err := toJSON(j.Seniority)
		if err != nil {
			return 0, err
		}
		locations, err := toJSON(j.Locations)
		if err != nil {
			return 0, err
		}
		res, err := stmt.Exec(j.ID, j.Source, j.Title, j.Company, j.Description,
			seniority, locations, j.Remote, j.URL, j.PublishedAt.Unix(), j.SalaryMin, now)
		if err != nil {
			return 0, fmt.Errorf("insert %s: %w", j.ID, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, fmt.Errorf("rows affected: %w", err)
		}
		inserted += int(n) // 1 if new, 0 if it already existed
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return inserted, nil
}

// Unsent returns jobs that have not been sent to Telegram yet, newest first.
func (s *Store) Unsent() ([]job.Job, error) {
	rows, err := s.db.Query(`
		SELECT id, source, title, company, description, seniority, locations,
		       remote, url, published_at, salary_min
		FROM jobs
		WHERE sent_at IS NULL
		ORDER BY published_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("query unsent: %w", err)
	}
	defer rows.Close()

	var result []job.Job
	for rows.Next() {
		var (
			j                    job.Job
			seniority, locations string
			publishedAt          int64
			salaryMin            sql.NullFloat64
		)
		if err := rows.Scan(&j.ID, &j.Source, &j.Title, &j.Company, &j.Description,
			&seniority, &locations, &j.Remote, &j.URL, &publishedAt, &salaryMin); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		if err := json.Unmarshal([]byte(seniority), &j.Seniority); err != nil {
			return nil, fmt.Errorf("decode seniority of %s: %w", j.ID, err)
		}
		if err := json.Unmarshal([]byte(locations), &j.Locations); err != nil {
			return nil, fmt.Errorf("decode locations of %s: %w", j.ID, err)
		}
		j.PublishedAt = time.Unix(publishedAt, 0)
		if salaryMin.Valid {
			v := salaryMin.Float64
			j.SalaryMin = &v
		}
		result = append(result, j)
	}
	return result, rows.Err()
}

// MarkSent records that the job was sent, so it is never sent again.
func (s *Store) MarkSent(id string) error {
	_, err := s.db.Exec(`UPDATE jobs SET sent_at = ? WHERE id = ?`, time.Now().Unix(), id)
	if err != nil {
		return fmt.Errorf("mark sent %s: %w", id, err)
	}
	return nil
}

// toJSON stores a string slice as a JSON array; nil becomes "[]".
func toJSON(v []string) (string, error) {
	if v == nil {
		v = []string{}
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("encode json: %w", err)
	}
	return string(b), nil
}
