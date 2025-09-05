package embeddings

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"

	"limitless-cli/internal/errors"
	"limitless-cli/internal/models"
	"limitless-cli/internal/ollama"
	"limitless-cli/internal/vector"
)

// Service handles embedding generation and management
type Service struct {
	ollamaClient *ollama.Client
	vectorStore  *vector.Store
	model        string
}

// ChunkConfig defines how text is chunked for embedding
type ChunkConfig struct {
	MaxChunkSize int
	Overlap      int
	MinChunkSize int
}

// DefaultChunkConfig returns sensible defaults for text chunking
func DefaultChunkConfig() ChunkConfig {
	return ChunkConfig{
		MaxChunkSize: 512,  // Max tokens/characters per chunk
		Overlap:      50,   // Overlap between chunks
		MinChunkSize: 100,  // Minimum chunk size
	}
}

// NewService creates a new embedding service
func NewService(ollamaBaseURL, vectorDBPath, model string) (*Service, error) {
	if model == "" {
		model = "nomic-embed-text"
	}

	ollamaClient := ollama.NewClient(ollamaBaseURL)

	// Check if Ollama is available
	if !ollamaClient.IsAvailable() {
		return nil, fmt.Errorf("Ollama is not available at %s. Please make sure Ollama is running", ollamaBaseURL)
	}

	vectorStore, err := vector.NewStore(vectorDBPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize vector store: %w", err)
	}

	return &Service{
		ollamaClient: ollamaClient,
		vectorStore:  vectorStore,
		model:        model,
	}, nil
}

// Close closes the embedding service
func (s *Service) Close() error {
	return s.vectorStore.Close()
}

// EmbedLifelog processes a lifelog and stores its embeddings
func (s *Service) EmbedLifelog(lifelog *models.Lifelog) error {
	// Skip if no meaningful text
	if len(strings.TrimSpace(lifelog.Text)) < 50 {
		return nil
	}

	// Chunk the lifelog text
	chunks := s.chunkText(lifelog.Text, DefaultChunkConfig())

	var vectorEntries []*vector.VectorEntry

	for i, chunk := range chunks {
		// Generate embedding for this chunk
		embedding, err := s.ollamaClient.GetEmbedding(s.model, chunk)
		if err != nil {
			return fmt.Errorf("failed to generate embedding for lifelog %s chunk %d: %w", lifelog.ID, i, err)
		}

		// Create vector entry
		entryID := fmt.Sprintf("%s_chunk_%d", lifelog.ID, i)
		entry := &vector.VectorEntry{
			ID:        entryID,
			LifelogID: lifelog.ID,
			ChunkID:   i,
			Text:      chunk,
			Vector:    embedding,
		}

		vectorEntries = append(vectorEntries, entry)
	}

	// Store all chunks for this lifelog
	if len(vectorEntries) > 0 {
		err := s.vectorStore.StoreVectors(vectorEntries)
		if err != nil {
			return fmt.Errorf("failed to store vectors for lifelog %s: %w", lifelog.ID, err)
		}
	}

	return nil
}

// EmbedLifelogs processes multiple lifelogs in batch
func (s *Service) EmbedLifelogs(lifelogs []*models.Lifelog, progressCallback func(int, int)) error {
	var embeddingErrors []error
	successCount := 0

	for i, lifelog := range lifelogs {
		if progressCallback != nil {
			progressCallback(i+1, len(lifelogs))
		}

		if err := s.EmbedLifelog(lifelog); err != nil {
			// Use centralized error handling
			embeddingErr := errors.WrapError(fmt.Sprintf("embed lifelog %s", lifelog.ID), err)
			embeddingErrors = append(embeddingErrors, embeddingErr)
			errors.HandleRecoverable(fmt.Sprintf("embed lifelog %s", lifelog.ID), err)
			continue
		}
		successCount++
	}

	// Provide summary of results
	if len(embeddingErrors) > 0 {
		fmt.Printf("🎯 Embedding complete: %d/%d lifelogs processed successfully, %d failed\n", 
			successCount, len(lifelogs), len(embeddingErrors))
		
		// If more than 50% failed, return error to alert user
		if len(embeddingErrors) > len(lifelogs)/2 {
			return fmt.Errorf("embedding failed for majority of lifelogs (%d/%d). First error: %w", 
				len(embeddingErrors), len(lifelogs), embeddingErrors[0])
		}
	} else {
		fmt.Printf("✅ Successfully embedded all %d lifelogs\n", len(lifelogs))
	}

	return nil
}

// SimilaritySearch performs semantic search using embeddings
func (s *Service) SimilaritySearch(query string, limit int, threshold float64) ([]*vector.SimilarityResult, error) {
	// Generate embedding for the query
	queryEmbedding, err := s.ollamaClient.GetEmbedding(s.model, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	// Use a lower threshold if not specified
	if threshold <= 0 {
		threshold = 0.1 // Much lower threshold for better recall
	}

	// Perform similarity search
	results, err := s.vectorStore.SimilaritySearch(queryEmbedding, limit, threshold)
	if err != nil {
		return nil, fmt.Errorf("similarity search failed: %w", err)
	}

	return results, nil
}

// GetStats returns statistics about the embedding service
func (s *Service) GetStats() (map[string]interface{}, error) {
	return s.vectorStore.GetStats()
}

// chunkText splits text into overlapping chunks
func (s *Service) chunkText(text string, config ChunkConfig) []string {
	// Clean and normalize text
	text = s.cleanText(text)

	if len(text) <= config.MaxChunkSize {
		return []string{text}
	}

	var chunks []string
	sentences := s.splitIntoSentences(text)

	currentChunk := ""

	for _, sentence := range sentences {
		// If adding this sentence would exceed max size
		if len(currentChunk)+len(sentence) > config.MaxChunkSize {
			// If we have content, save the current chunk
			if len(currentChunk) >= config.MinChunkSize {
				chunks = append(chunks, strings.TrimSpace(currentChunk))

				// Start new chunk with overlap
				if config.Overlap > 0 && len(currentChunk) > config.Overlap {
					currentChunk = currentChunk[len(currentChunk)-config.Overlap:] + " " + sentence
				} else {
					currentChunk = sentence
				}
			} else {
				// Current chunk is too small, just add the sentence
				currentChunk += " " + sentence
			}
		} else {
			// Add sentence to current chunk
			if currentChunk == "" {
				currentChunk = sentence
			} else {
				currentChunk += " " + sentence
			}
		}
	}

	// Add the final chunk
	if len(strings.TrimSpace(currentChunk)) >= config.MinChunkSize {
		chunks = append(chunks, strings.TrimSpace(currentChunk))
	}

	// Ensure we have at least one chunk
	if len(chunks) == 0 && len(text) > 0 {
		chunks = append(chunks, text[:min(len(text), config.MaxChunkSize)])
	}

	return chunks
}

// cleanText normalizes text for embedding
func (s *Service) cleanText(text string) string {
	// Remove excessive whitespace
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")

	// Remove markdown headers but keep the text
	text = regexp.MustCompile(`^#+\s*`).ReplaceAllString(text, "")

	// Clean up bullet points
	text = regexp.MustCompile(`^[-*•]\s*`).ReplaceAllString(text, "")

	return strings.TrimSpace(text)
}

// splitIntoSentences splits text into sentences
func (s *Service) splitIntoSentences(text string) []string {
	// Simple sentence splitting - can be improved with NLP libraries
	sentenceEnders := regexp.MustCompile(`[.!?]+\s+`)
	sentences := sentenceEnders.Split(text, -1)

	var result []string
	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if len(sentence) > 10 { // Skip very short fragments
			result = append(result, sentence)
		}
	}

	return result
}

// hashString creates a hash of a string
func (s *Service) hashString(text string) string {
	h := sha256.Sum256([]byte(text))
	return fmt.Sprintf("%x", h)[:16] // Use first 16 characters
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
