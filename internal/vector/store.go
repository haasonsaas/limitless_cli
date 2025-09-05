package vector

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sort"

	_ "github.com/mattn/go-sqlite3"
	"limitless-cli/internal/errors"
	"limitless-cli/internal/models"
)

// Store handles vector storage and similarity search
type Store struct {
	db *sql.DB
}

// VectorEntry represents a stored vector with metadata
type VectorEntry struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	Vector    []float32 `json:"vector"`
	LifelogID string    `json:"lifelog_id"`
	ChunkID   int       `json:"chunk_id"`
}

// SimilarityResult represents a similarity search result
type SimilarityResult struct {
	Entry      *VectorEntry            `json:"entry"`
	Similarity float64                 `json:"similarity"`
	Lifelog    *models.Lifelog         `json:"lifelog,omitempty"`
}

// NewStore creates a new vector store
func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open vector database: %w", err)
	}

	store := &Store{db: db}
	if err := store.migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate vector database: %w", err)
	}

	return store, nil
}

// Close closes the database connection
func (s *Store) Close() error {
	return s.db.Close()
}

// migrate creates the necessary tables for vector storage
func (s *Store) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS vectors (
		id TEXT PRIMARY KEY,
		lifelog_id TEXT NOT NULL,
		chunk_id INTEGER NOT NULL DEFAULT 0,
		text TEXT NOT NULL,
		vector_json TEXT NOT NULL,
		vector_dim INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(lifelog_id, chunk_id)
	);

	CREATE INDEX IF NOT EXISTS idx_vectors_lifelog_id ON vectors(lifelog_id);
	CREATE INDEX IF NOT EXISTS idx_vectors_chunk_id ON vectors(chunk_id);
	`

	_, err := s.db.Exec(schema)
	return err
}

// StoreVector stores a vector entry
func (s *Store) StoreVector(entry *VectorEntry) error {
	vectorJSON, err := json.Marshal(entry.Vector)
	if err != nil {
		return fmt.Errorf("failed to marshal vector: %w", err)
	}

	query := `
		INSERT OR REPLACE INTO vectors
		(id, lifelog_id, chunk_id, text, vector_json, vector_dim, created_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`

	_, err = s.db.Exec(query,
		entry.ID,
		entry.LifelogID,
		entry.ChunkID,
		entry.Text,
		string(vectorJSON),
		len(entry.Vector),
	)

	return err
}

// StoreVectors stores multiple vector entries in a batch
func (s *Store) StoreVectors(entries []*VectorEntry) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO vectors
		(id, lifelog_id, chunk_id, text, vector_json, vector_dim, created_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, entry := range entries {
		vectorJSON, err := json.Marshal(entry.Vector)
		if err != nil {
			return fmt.Errorf("failed to marshal vector for entry %s: %w", entry.ID, err)
		}

		_, err = stmt.Exec(
			entry.ID,
			entry.LifelogID,
			entry.ChunkID,
			entry.Text,
			string(vectorJSON),
			len(entry.Vector),
		)
		if err != nil {
			return fmt.Errorf("failed to insert vector entry %s: %w", entry.ID, err)
		}
	}

	return tx.Commit()
}

// SimilaritySearch performs cosine similarity search
func (s *Store) SimilaritySearch(queryVector []float32, limit int, threshold float64) ([]*SimilarityResult, error) {
	if threshold <= 0 {
		threshold = 0.0 // Lower threshold to catch more results
	}

	// Get all vectors from database
	query := "SELECT id, lifelog_id, chunk_id, text, vector_json FROM vectors"
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query vectors: %w", err)
	}
	defer rows.Close()

	var results []*SimilarityResult
	skippedEntries := 0

	for rows.Next() {
		var entry VectorEntry
		var vectorJSON string

		err := rows.Scan(
			&entry.ID,
			&entry.LifelogID,
			&entry.ChunkID,
			&entry.Text,
			&vectorJSON,
		)
		if err != nil {
			skippedEntries++
			errors.HandleRecoverable(fmt.Sprintf("scan vector entry %s", entry.ID), err)
			continue // Skip problematic entries
		}

		// Unmarshal vector
		if err := json.Unmarshal([]byte(vectorJSON), &entry.Vector); err != nil {
			skippedEntries++
			errors.HandleRecoverable(fmt.Sprintf("unmarshal vector for entry %s", entry.ID), err)
			continue // Skip entries with invalid vectors
		}

		// Calculate cosine similarity
		similarity := cosineSimilarity(queryVector, entry.Vector)
		if similarity >= threshold {
			results = append(results, &SimilarityResult{
				Entry:      &entry,
				Similarity: similarity,
			})
		}
	}

	// Sort by similarity (highest first)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	// Limit results
	if len(results) > limit {
		results = results[:limit]
	}

	// Log summary if we skipped entries
	if skippedEntries > 0 {
		log.Printf("Warning: Skipped %d problematic vector entries during similarity search", skippedEntries)
	}

	return results, nil
}

// GetVectorsByLifelogID retrieves all vectors for a specific lifelog
func (s *Store) GetVectorsByLifelogID(lifelogID string) ([]*VectorEntry, error) {
	query := "SELECT id, lifelog_id, chunk_id, text, vector_json FROM vectors WHERE lifelog_id = ? ORDER BY chunk_id"
	rows, err := s.db.Query(query, lifelogID)
	if err != nil {
		return nil, fmt.Errorf("failed to query vectors: %w", err)
	}
	defer rows.Close()

	var entries []*VectorEntry

	for rows.Next() {
		var entry VectorEntry
		var vectorJSON string

		err := rows.Scan(
			&entry.ID,
			&entry.LifelogID,
			&entry.ChunkID,
			&entry.Text,
			&vectorJSON,
		)
		if err != nil {
			return nil, err
		}

		// Unmarshal vector
		if err := json.Unmarshal([]byte(vectorJSON), &entry.Vector); err != nil {
			return nil, fmt.Errorf("failed to unmarshal vector: %w", err)
		}

		entries = append(entries, &entry)
	}

	return entries, nil
}

// DeleteVectorsByLifelogID deletes all vectors for a specific lifelog
func (s *Store) DeleteVectorsByLifelogID(lifelogID string) error {
	_, err := s.db.Exec("DELETE FROM vectors WHERE lifelog_id = ?", lifelogID)
	return err
}

// Count returns the total number of stored vectors
func (s *Store) Count() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM vectors").Scan(&count)
	return count, err
}

// GetStats returns statistics about the vector store
func (s *Store) GetStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total vectors
	count, err := s.Count()
	if err != nil {
		return nil, err
	}
	stats["total_vectors"] = count

	// Unique lifelogs
	var uniqueLifelogs int
	err = s.db.QueryRow("SELECT COUNT(DISTINCT lifelog_id) FROM vectors").Scan(&uniqueLifelogs)
	if err != nil {
		return nil, err
	}
	stats["unique_lifelogs"] = uniqueLifelogs

	// Vector dimensions
	var avgDim float64
	err = s.db.QueryRow("SELECT AVG(vector_dim) FROM vectors").Scan(&avgDim)
	if err != nil {
		avgDim = 0
	}
	stats["avg_vector_dim"] = avgDim

	return stats, nil
}

// cosineSimilarity calculates cosine similarity between two vectors
func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0.0
	}

	var dotProduct, normA, normB float64

	for i := range a {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0.0 || normB == 0.0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
