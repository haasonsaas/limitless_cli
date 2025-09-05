package vector

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		a, b     []float32
		expected float64
		epsilon  float64
	}{
		{
			name:     "identical vectors",
			a:        []float32{1, 2, 3},
			b:        []float32{1, 2, 3},
			expected: 1.0,
			epsilon:  1e-9,
		},
		{
			name:     "orthogonal vectors",
			a:        []float32{1, 0},
			b:        []float32{0, 1},
			expected: 0.0,
			epsilon:  1e-9,
		},
		{
			name:     "opposite vectors",
			a:        []float32{1, 1},
			b:        []float32{-1, -1},
			expected: -1.0,
			epsilon:  1e-9,
		},
		{
			name:     "similar vectors",
			a:        []float32{1, 2, 3},
			b:        []float32{2, 4, 6},
			expected: 1.0,
			epsilon:  1e-9,
		},
		{
			name:     "different but positive similarity",
			a:        []float32{1, 0, 1},
			b:        []float32{1, 1, 0},
			expected: 0.5,
			epsilon:  1e-9,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cosineSimilarity(tt.a, tt.b)
			if math.Abs(result-tt.expected) > tt.epsilon {
				t.Errorf("cosineSimilarity(%v, %v) = %f, want %f", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestCosineSimilarityEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		a, b []float32
	}{
		{
			name: "zero vectors",
			a:    []float32{0, 0, 0},
			b:    []float32{0, 0, 0},
		},
		{
			name: "one zero vector",
			a:    []float32{1, 2, 3},
			b:    []float32{0, 0, 0},
		},
		{
			name: "different lengths",
			a:    []float32{1, 2},
			b:    []float32{1, 2, 3},
		},
		{
			name: "empty vectors",
			a:    []float32{},
			b:    []float32{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cosineSimilarity(tt.a, tt.b)
			// Should not panic and should return a valid float64
			if !math.IsNaN(result) && result >= -1.0 && result <= 1.0 {
				t.Logf("cosineSimilarity(%v, %v) = %f (valid)", tt.a, tt.b, result)
			} else if math.IsNaN(result) || result == 0.0 {
				// NaN or 0.0 is acceptable for edge cases like zero vectors
				t.Logf("cosineSimilarity(%v, %v) = %f (acceptable)", tt.a, tt.b, result)
			} else {
				t.Errorf("cosineSimilarity(%v, %v) = %f (out of range)", tt.a, tt.b, result)
			}
		})
	}
}

func TestNewStore(t *testing.T) {
	// Create a temporary database path
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_vectors.db")

	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	defer store.Close()

	// Check that the database file was created
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Errorf("Database file was not created at %s", dbPath)
	}
}

func TestStoreAndRetrieveVector(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_vectors.db")

	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	defer store.Close()

	// Test data
	testEntry := &VectorEntry{
		ID:        "test-id",
		Text:      "This is a test text",
		Vector:    []float32{0.1, 0.2, 0.3, 0.4},
		LifelogID: "lifelog-123",
		ChunkID:   0,
	}

	// Store vector
	err = store.StoreVector(testEntry)
	if err != nil {
		t.Fatalf("StoreVector() error = %v", err)
	}

	// Retrieve similar vectors (should find our test vector)
	results, err := store.SimilaritySearch(testEntry.Vector, 5, 0.0)
	if err != nil {
		t.Fatalf("SimilaritySearch() error = %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
		return
	}

	result := results[0]
	if result.Entry.ID != "test-id" {
		t.Errorf("Expected ID 'test-id', got '%s'", result.Entry.ID)
	}
	if result.Entry.Text != testEntry.Text {
		t.Errorf("Expected text '%s', got '%s'", testEntry.Text, result.Entry.Text)
	}
	if result.Entry.LifelogID != testEntry.LifelogID {
		t.Errorf("Expected lifelog ID '%s', got '%s'", testEntry.LifelogID, result.Entry.LifelogID)
	}
	if math.Abs(result.Similarity-1.0) > 1e-9 {
		t.Errorf("Expected similarity score 1.0, got %f", result.Similarity)
	}
}

func TestSimilaritySearchThreshold(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_vectors.db")

	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	defer store.Close()

	// Store multiple vectors with different similarities
	vectors := []*VectorEntry{
		{
			ID:        "similar",
			Vector:    []float32{1.0, 2.0},
			Text:      "similar vector",
			LifelogID: "lifelog-1",
			ChunkID:   0,
		},
		{
			ID:        "different",
			Vector:    []float32{-1.0, -2.0},
			Text:      "different vector",
			LifelogID: "lifelog-2",
			ChunkID:   0,
		},
		{
			ID:        "orthogonal",
			Vector:    []float32{2.0, -1.0},
			Text:      "orthogonal vector",
			LifelogID: "lifelog-3",
			ChunkID:   0,
		},
	}

	queryVector := []float32{1.0, 2.0}

	for _, v := range vectors {
		err := store.StoreVector(v)
		if err != nil {
			t.Fatalf("StoreVector() error = %v", err)
		}
	}

	// Search with high threshold - should only return similar vector
	results, err := store.SimilaritySearch(queryVector, 10, 0.9)
	if err != nil {
		t.Fatalf("SimilaritySearch() error = %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result with threshold 0.9, got %d", len(results))
	}

	// Search with low threshold - should return at least 2 vectors (similar and different)
	results, err = store.SimilaritySearch(queryVector, 10, -1.0)
	if err != nil {
		t.Fatalf("SimilaritySearch() error = %v", err)
	}

	if len(results) < 2 {
		t.Errorf("Expected at least 2 results with threshold -1.0, got %d", len(results))
	}
	
	// Log actual similarities for debugging
	t.Logf("Similarity results with threshold -1.0:")
	for i, result := range results {
		t.Logf("  %d: ID=%s, similarity=%f", i, result.Entry.ID, result.Similarity)
	}
}

func TestBatchStoreVectors(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_vectors.db")

	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	defer store.Close()

	// Prepare batch data
	vectors := []*VectorEntry{
		{
			ID:        "batch-1",
			Vector:    []float32{1.0, 0.0},
			Text:      "First batch item",
			LifelogID: "lifelog-batch-1",
			ChunkID:   0,
		},
		{
			ID:        "batch-2",
			Vector:    []float32{0.0, 1.0},
			Text:      "Second batch item",
			LifelogID: "lifelog-batch-2",
			ChunkID:   0,
		},
	}

	err = store.StoreVectors(vectors)
	if err != nil {
		t.Fatalf("StoreVectors() error = %v", err)
	}

	// Verify both vectors were stored
	results, err := store.SimilaritySearch([]float32{1.0, 0.0}, 10, 0.0)
	if err != nil {
		t.Fatalf("SimilaritySearch() error = %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results after batch store, got %d", len(results))
	}

	// Check that the first vector has higher similarity to [1,0]
	if results[0].Entry.ID != "batch-1" {
		t.Errorf("Expected first result to be 'batch-1', got '%s'", results[0].Entry.ID)
	}
}

func TestGetVectorsByLifelogID(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_vectors.db")

	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	defer store.Close()

	lifelogID := "test-lifelog-123"

	// Store multiple chunks for the same lifelog
	vectors := []*VectorEntry{
		{
			ID:        "chunk-0",
			Vector:    []float32{1.0, 0.0},
			Text:      "First chunk",
			LifelogID: lifelogID,
			ChunkID:   0,
		},
		{
			ID:        "chunk-1", 
			Vector:    []float32{0.0, 1.0},
			Text:      "Second chunk",
			LifelogID: lifelogID,
			ChunkID:   1,
		},
		{
			ID:        "different-lifelog",
			Vector:    []float32{0.5, 0.5},
			Text:      "Different lifelog",
			LifelogID: "different-lifelog-456",
			ChunkID:   0,
		},
	}

	err = store.StoreVectors(vectors)
	if err != nil {
		t.Fatalf("StoreVectors() error = %v", err)
	}

	// Get vectors by lifelog ID
	results, err := store.GetVectorsByLifelogID(lifelogID)
	if err != nil {
		t.Fatalf("GetVectorsByLifelogID() error = %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 vectors for lifelog %s, got %d", lifelogID, len(results))
	}

	// Check that chunks are ordered correctly
	if results[0].ChunkID != 0 || results[1].ChunkID != 1 {
		t.Errorf("Expected chunks in order 0, 1, got %d, %d", results[0].ChunkID, results[1].ChunkID)
	}
}

func TestStoreCount(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_vectors.db")

	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	defer store.Close()

	// Initially should be 0
	count, err := store.Count()
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	if count != 0 {
		t.Errorf("Expected count 0, got %d", count)
	}

	// Add some vectors
	vectors := []*VectorEntry{
		{ID: "1", Vector: []float32{1.0}, Text: "text1", LifelogID: "ll1", ChunkID: 0},
		{ID: "2", Vector: []float32{2.0}, Text: "text2", LifelogID: "ll2", ChunkID: 0},
	}

	err = store.StoreVectors(vectors)
	if err != nil {
		t.Fatalf("StoreVectors() error = %v", err)
	}

	// Should now be 2
	count, err = store.Count()
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	if count != 2 {
		t.Errorf("Expected count 2, got %d", count)
	}
}

func TestGetStats(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_vectors.db")

	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	defer store.Close()

	// Add test data
	vectors := []*VectorEntry{
		{ID: "1", Vector: []float32{1.0, 2.0}, Text: "text1", LifelogID: "ll1", ChunkID: 0},
		{ID: "2", Vector: []float32{3.0, 4.0}, Text: "text2", LifelogID: "ll1", ChunkID: 1},
		{ID: "3", Vector: []float32{5.0, 6.0}, Text: "text3", LifelogID: "ll2", ChunkID: 0},
	}

	err = store.StoreVectors(vectors)
	if err != nil {
		t.Fatalf("StoreVectors() error = %v", err)
	}

	stats, err := store.GetStats()
	if err != nil {
		t.Fatalf("GetStats() error = %v", err)
	}

	// Check stats
	if totalVectors, ok := stats["total_vectors"].(int); !ok || totalVectors != 3 {
		t.Errorf("Expected total_vectors 3, got %v", stats["total_vectors"])
	}

	if uniqueLifelogs, ok := stats["unique_lifelogs"].(int); !ok || uniqueLifelogs != 2 {
		t.Errorf("Expected unique_lifelogs 2, got %v", stats["unique_lifelogs"])
	}

	if avgDim, ok := stats["avg_vector_dim"].(float64); !ok || avgDim != 2.0 {
		t.Errorf("Expected avg_vector_dim 2.0, got %v", stats["avg_vector_dim"])
	}
}
