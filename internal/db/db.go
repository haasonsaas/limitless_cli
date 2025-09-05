package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"limitless-cli/internal/models"
)

type DB struct {
	conn *sql.DB
}

// New creates a new database connection
func New(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

// migrate creates the necessary tables
func (db *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS lifelogs (
		id TEXT PRIMARY KEY,
		timestamp DATETIME NOT NULL,
		text TEXT NOT NULL,
		speaker TEXT,
		conversation_id TEXT,
		audio_url TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_lifelogs_timestamp ON lifelogs(timestamp);
	CREATE INDEX IF NOT EXISTS idx_lifelogs_conversation_id ON lifelogs(conversation_id);
	CREATE INDEX IF NOT EXISTS idx_lifelogs_speaker ON lifelogs(speaker);

	CREATE TABLE IF NOT EXISTS sync_status (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := db.conn.Exec(schema)
	return err
}

// InsertLifelog inserts a new lifelog entry
func (db *DB) InsertLifelog(lifelog *models.Lifelog) error {
	query := `
		INSERT OR REPLACE INTO lifelogs
		(id, timestamp, text, speaker, conversation_id, audio_url, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`

	_, err := db.conn.Exec(query,
		lifelog.ID,
		lifelog.Timestamp,
		lifelog.Text,
		lifelog.Speaker,
		lifelog.ConversationID,
		lifelog.AudioURL,
	)

	return err
}

// GetLifelog retrieves a lifelog by ID
func (db *DB) GetLifelog(id string) (*models.Lifelog, error) {
	query := `
		SELECT id, timestamp, text, speaker, conversation_id, audio_url
		FROM lifelogs
		WHERE id = ?
	`

	row := db.conn.QueryRow(query, id)

	lifelog := &models.Lifelog{}
	err := row.Scan(
		&lifelog.ID,
		&lifelog.Timestamp,
		&lifelog.Text,
		&lifelog.Speaker,
		&lifelog.ConversationID,
		&lifelog.AudioURL,
	)

	if err != nil {
		return nil, err
	}

	return lifelog, nil
}

// SearchLifelogs performs a text search on lifelogs
func (db *DB) SearchLifelogs(query string, limit int, since *time.Time) ([]*models.Lifelog, error) {
	// Split query into terms for better matching
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return []*models.Lifelog{}, nil
	}

	// Build WHERE clause with OR conditions for each term
	var whereClauses []string
	var args []interface{}

	for _, term := range terms {
		if len(term) > 2 { // Skip very short terms
			whereClauses = append(whereClauses, "LOWER(text) LIKE ?")
			args = append(args, "%"+term+"%")
		}
	}

	if len(whereClauses) == 0 {
		return []*models.Lifelog{}, nil
	}

	sqlQuery := `
		SELECT id, timestamp, text, speaker, conversation_id, audio_url
		FROM lifelogs
		WHERE ` + strings.Join(whereClauses, " OR ")

	if since != nil {
		sqlQuery += " AND timestamp >= ?"
		args = append(args, since)
	}

	sqlQuery += " ORDER BY timestamp DESC LIMIT ?"
	args = append(args, limit)

	rows, err := db.conn.Query(sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lifelogs []*models.Lifelog
	for rows.Next() {
		lifelog := &models.Lifelog{}
		err := rows.Scan(
			&lifelog.ID,
			&lifelog.Timestamp,
			&lifelog.Text,
			&lifelog.Speaker,
			&lifelog.ConversationID,
			&lifelog.AudioURL,
		)
		if err != nil {
			return nil, err
		}
		lifelogs = append(lifelogs, lifelog)
	}

	return lifelogs, rows.Err()
}

// GetAllLifelogs retrieves all lifelogs, optionally filtered by date range
func (db *DB) GetAllLifelogs(since *time.Time, limit int) ([]*models.Lifelog, error) {
	sqlQuery := "SELECT id, timestamp, text, speaker, conversation_id, audio_url FROM lifelogs"
	args := []interface{}{}

	if since != nil {
		sqlQuery += " WHERE timestamp >= ?"
		args = append(args, since)
	}

	sqlQuery += " ORDER BY timestamp DESC"

	if limit > 0 {
		sqlQuery += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := db.conn.Query(sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lifelogs []*models.Lifelog
	for rows.Next() {
		lifelog := &models.Lifelog{}
		err := rows.Scan(
			&lifelog.ID,
			&lifelog.Timestamp,
			&lifelog.Text,
			&lifelog.Speaker,
			&lifelog.ConversationID,
			&lifelog.AudioURL,
		)
		if err != nil {
			return nil, err
		}
		lifelogs = append(lifelogs, lifelog)
	}

	return lifelogs, rows.Err()
}

// SetSyncStatus sets a sync status value
func (db *DB) SetSyncStatus(key, value string) error {
	query := `
		INSERT OR REPLACE INTO sync_status (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
	`
	_, err := db.conn.Exec(query, key, value)
	return err
}

// GetSyncStatus gets a sync status value
func (db *DB) GetSyncStatus(key string) (string, error) {
	query := "SELECT value FROM sync_status WHERE key = ?"

	var value string
	err := db.conn.QueryRow(query, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}

	return value, err
}

// Count returns the total number of lifelogs
func (db *DB) Count() (int, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM lifelogs").Scan(&count)
	return count, err
}
