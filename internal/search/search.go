package search

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"limitless-cli/internal/config"
	"limitless-cli/internal/db"
	"limitless-cli/internal/embeddings"
	"limitless-cli/internal/errors"
	"limitless-cli/internal/models"
)

// Engine handles hybrid search (text + semantic)
type Engine struct {
	indexPath        string
	embeddingModel   string
	db               *db.DB
	embeddingService *embeddings.Service
	config           *SearchConfig
}

// New creates a new search engine
func New(indexPath, embeddingModel string) (*Engine, error) {
	cfg := config.Get()
	database, err := db.New(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Initialize embedding service if using Ollama
	var embeddingService *embeddings.Service
	if cfg.UseOllama {
		embeddingService, err = embeddings.NewService(cfg.OllamaURL, cfg.VectorDBPath, cfg.EmbeddingModel)
		if err != nil {
			// Don't fail if embeddings aren't available, just log a warning
			fmt.Printf("Warning: Embedding service not available: %v\n", err)
		}
	}

	return &Engine{
		indexPath:        indexPath,
		embeddingModel:   embeddingModel,
		db:               database,
		embeddingService: embeddingService,
		config:           DefaultSearchConfig(),
	}, nil
}

// Close closes the search engine
func (e *Engine) Close() error {
	if e.embeddingService != nil {
		e.embeddingService.Close()
	}
	return e.db.Close()
}

// SetConfig updates the search configuration
func (e *Engine) SetConfig(config *SearchConfig) error {
	if err := config.ValidateConfig(); err != nil {
		return fmt.Errorf("invalid search config: %w", err)
	}
	e.config = config
	return nil
}

// GetConfig returns the current search configuration
func (e *Engine) GetConfig() *SearchConfig {
	return e.config
}

// TuneForPrecision configures the engine for high precision
func (e *Engine) TuneForPrecision() {
	e.config = e.config.TuneForPrecision()
}

// TuneForRecall configures the engine for high recall
func (e *Engine) TuneForRecall() {
	e.config = e.config.TuneForRecall()
}

// TuneForRecency configures the engine to favor recent items
func (e *Engine) TuneForRecency() {
	e.config = e.config.TuneForRecency()
}

// Search performs hybrid search combining text and semantic search
func (e *Engine) Search(query string, limit int, since, until *time.Time) ([]*models.SearchResult, error) {
	return e.intelligentSearch(query, limit, since, until)
}

// intelligentSearch uses natural language processing and semantic search to find better results
func (e *Engine) intelligentSearch(query string, limit int, since, until *time.Time) ([]*models.SearchResult, error) {
	var allResults []*models.SearchResult
	seenIDs := make(map[string]bool)

	// 1. Semantic search (if available) - highest priority
	if e.embeddingService != nil {
		semanticResults, err := e.semanticSearch(query, limit)
		if err == nil {
			for _, result := range semanticResults {
				if !seenIDs[result.Lifelog.ID] {
					// Apply configurable semantic weight to balance with keyword results
					result.Score *= e.config.SemanticWeight * 100.0 // Scale up to compete with keyword scores
					
					// Apply recency boost
					recencyMultiplier := e.config.ApplyRecencyBoost(result.Lifelog.Timestamp)
					result.Score *= recencyMultiplier
					
					allResults = append(allResults, result)
					seenIDs[result.Lifelog.ID] = true
				}
			}
		}
	}

	// 2. Natural language processing for keyword search
	processor := &QueryProcessor{}
	strategies := processor.ProcessNaturalLanguageQuery(query)

	// Try each search strategy in priority order
	searchErrors := make([]error, 0)
	for _, strategy := range strategies {
		for _, term := range strategy.Terms {
			results, err := e.textSearch(term, limit*2, since) // Get more results to filter
			if err != nil {
				searchErr := errors.WrapError(fmt.Sprintf("text search for term '%s'", term), err)
				searchErrors = append(searchErrors, searchErr)
				errors.HandleRecoverable(fmt.Sprintf("text search (strategy: %s, term: %s)", strategy.Type, term), err)
				continue // Continue with next term
			}

			// Add unique results with priority weighting
			for _, result := range results {
				if !seenIDs[result.Lifelog.ID] {
					// Apply keyword weight to balance with semantic results
					result.Score *= e.config.KeywordWeight
					
					// Weight score by strategy priority using config
					priorityMultiplier := e.config.GetPriorityMultiplier(strategy.Priority)
					result.Score *= priorityMultiplier
					
					// Apply recency boost
					recencyMultiplier := e.config.ApplyRecencyBoost(result.Lifelog.Timestamp)
					result.Score *= recencyMultiplier

					allResults = append(allResults, result)
					seenIDs[result.Lifelog.ID] = true
				}
			}
		}
	}

	// Sort by combined score and limit results
	e.sortByScore(allResults)

	if len(allResults) > limit {
		allResults = allResults[:limit]
	}

	return allResults, nil
}

// textSearch performs keyword-based search
func (e *Engine) textSearch(query string, limit int, since *time.Time) ([]*models.SearchResult, error) {
	lifelogs, err := e.db.SearchLifelogs(query, limit, since)
	if err != nil {
		return nil, fmt.Errorf("text search failed: %w", err)
	}

	var results []*models.SearchResult
	for _, lifelog := range lifelogs {
		// Calculate simple relevance score based on term frequency
		score := e.calculateTextScore(query, lifelog.Text)

		// Generate snippet
		snippet := e.generateSnippet(query, lifelog.Text)

		results = append(results, &models.SearchResult{
			Lifelog: lifelog,
			Score:   score,
			Snippet: snippet,
		})
	}

	return results, nil
}

// calculateTextScore calculates a simple text relevance score
func (e *Engine) calculateTextScore(query, text string) float64 {
	queryLower := strings.ToLower(query)
	textLower := strings.ToLower(text)

	score := 0.0

	// Exact phrase match gets highest score
	if strings.Contains(textLower, queryLower) {
		score += 10.0
	}

	// Individual term matches
	queryTerms := strings.Fields(queryLower)
	textWords := strings.Fields(textLower)

	for _, term := range queryTerms {
		for _, word := range textWords {
			if strings.Contains(word, term) {
				score += 1.0 / float64(len(textWords)) // Normalize by text length
			}
		}
	}

	// Boost score for shorter texts (more focused)
	if len(textWords) < 50 {
		score *= 1.2
	}

	return score
}

// generateSnippet creates a snippet around the matched terms
func (e *Engine) generateSnippet(query, text string) string {
	queryTerms := strings.Fields(strings.ToLower(query))
	if len(queryTerms) == 0 {
		return ""
	}

	words := strings.Fields(text)

	// Find the first occurrence of any query term
	bestStart := -1
	for i, word := range words {
		wordLower := strings.ToLower(word)
		for _, term := range queryTerms {
			if strings.Contains(wordLower, term) {
				bestStart = i
				break
			}
		}
		if bestStart != -1 {
			break
		}
	}

	if bestStart == -1 {
		// No terms found, return beginning of text
		if len(words) > 30 {
			return strings.Join(words[:30], " ") + "..."
		}
		return text
	}

	// Create snippet around the match
	start := bestStart - 10
	if start < 0 {
		start = 0
	}

	end := bestStart + 20
	if end > len(words) {
		end = len(words)
	}

	snippet := strings.Join(words[start:end], " ")

	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(words) {
		snippet = snippet + "..."
	}

	return snippet
}

// sortByScore sorts search results by relevance score (highest first)
func (e *Engine) sortByScore(results []*models.SearchResult) {
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
}

// semanticSearch performs vector similarity search using embeddings
func (e *Engine) semanticSearch(query string, limit int) ([]*models.SearchResult, error) {
	if e.embeddingService == nil {
		return []*models.SearchResult{}, nil
	}

	// Perform similarity search with configurable threshold
	vectorResults, err := e.embeddingService.SimilaritySearch(query, limit*2, e.config.SemanticThreshold)
	if err != nil {
		return nil, fmt.Errorf("semantic search failed: %w", err)
	}

	var results []*models.SearchResult
	seenLifelogs := make(map[string]*models.Lifelog)

	// Convert vector results to search results and group by lifelog
	for _, vResult := range vectorResults {
		// Get the full lifelog if we haven't seen it before
		var lifelog *models.Lifelog
		if seenLifelog, exists := seenLifelogs[vResult.Entry.LifelogID]; exists {
			lifelog = seenLifelog
		} else {
			// Fetch lifelog from database
			lifelog, err = e.db.GetLifelog(vResult.Entry.LifelogID)
			if err != nil {
				errors.HandleRecoverable(fmt.Sprintf("fetch lifelog %s for semantic result", vResult.Entry.LifelogID), err)
				continue // Skip if we can't find the lifelog
			}
			seenLifelogs[vResult.Entry.LifelogID] = lifelog
		}

		// Create search result with semantic similarity as score
		result := &models.SearchResult{
			Lifelog: lifelog,
			Score:   vResult.Similarity,
			Snippet: vResult.Entry.Text, // Use the chunk text as snippet
		}

		results = append(results, result)
	}

	// Sort by similarity score
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// Limit results
	if len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}
