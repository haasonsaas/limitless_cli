package search

import (
	"fmt"
	"time"
)

// SearchConfig holds configurable search parameters
type SearchConfig struct {
	// Semantic search parameters
	SemanticThreshold     float64 `yaml:"semantic_threshold" json:"semantic_threshold"`
	SemanticWeight        float64 `yaml:"semantic_weight" json:"semantic_weight"`
	KeywordWeight         float64 `yaml:"keyword_weight" json:"keyword_weight"`
	
	// Search behavior parameters
	MaxResults            int     `yaml:"max_results" json:"max_results"`
	DefaultLimit          int     `yaml:"default_limit" json:"default_limit"`
	MinQueryLength        int     `yaml:"min_query_length" json:"min_query_length"`
	
	// Scoring parameters
	RecencyBoostFactor    float64 `yaml:"recency_boost_factor" json:"recency_boost_factor"`
	RecencyDecayDays      float64 `yaml:"recency_decay_days" json:"recency_decay_days"`
	
	// Strategy priorities
	HighPriorityMultiplier   float64 `yaml:"high_priority_multiplier" json:"high_priority_multiplier"`
	MediumPriorityMultiplier float64 `yaml:"medium_priority_multiplier" json:"medium_priority_multiplier"`
	LowPriorityMultiplier    float64 `yaml:"low_priority_multiplier" json:"low_priority_multiplier"`
}

// DefaultSearchConfig returns optimized default search parameters
func DefaultSearchConfig() *SearchConfig {
	return &SearchConfig{
		// Semantic search - tuned for balance between precision and recall
		SemanticThreshold:     0.3,  // Lower threshold allows more results (higher recall)
		SemanticWeight:        0.7,  // Favor semantic search over keyword
		KeywordWeight:         0.3,  // But still include keyword results
		
		// Search behavior
		MaxResults:            100,
		DefaultLimit:          10,
		MinQueryLength:        2,
		
		// Recency scoring - recent items get boost
		RecencyBoostFactor:    1.5,  // Boost recent items by 50%
		RecencyDecayDays:      30.0, // Boost items from last 30 days
		
		// Strategy priorities - balanced approach
		HighPriorityMultiplier:   2.0, // Double score for high-priority matches
		MediumPriorityMultiplier: 1.3, // 30% boost for medium-priority
		LowPriorityMultiplier:    1.0, // No change for low-priority
	}
}

// TuneForPrecision adjusts config to favor precision over recall
func (c *SearchConfig) TuneForPrecision() *SearchConfig {
	result := *c
	result.SemanticThreshold = 0.6      // Higher threshold = fewer but more relevant results
	result.SemanticWeight = 0.8         // Heavily favor semantic matches
	result.KeywordWeight = 0.2          // Reduce keyword weight
	result.HighPriorityMultiplier = 3.0 // Strongly favor high-priority matches
	return &result
}

// TuneForRecall adjusts config to favor recall over precision
func (c *SearchConfig) TuneForRecall() *SearchConfig {
	result := *c
	result.SemanticThreshold = 0.1      // Lower threshold = more results
	result.SemanticWeight = 0.5         // Balance semantic and keyword
	result.KeywordWeight = 0.5          // Equal weight to both approaches
	result.HighPriorityMultiplier = 1.5 // Less aggressive priority weighting
	return &result
}

// TuneForRecency adjusts config to heavily favor recent items
func (c *SearchConfig) TuneForRecency() *SearchConfig {
	result := *c
	result.RecencyBoostFactor = 2.5     // Strong boost for recent items
	result.RecencyDecayDays = 7.0       // Only boost very recent items
	return &result
}

// ApplyRecencyBoost calculates a recency boost multiplier for a given timestamp
func (c *SearchConfig) ApplyRecencyBoost(timestamp time.Time) float64 {
	daysSince := time.Since(timestamp).Hours() / 24.0
	
	if daysSince <= c.RecencyDecayDays {
		// Linear decay from boost factor to 1.0
		decayRatio := daysSince / c.RecencyDecayDays
		return c.RecencyBoostFactor - (decayRatio * (c.RecencyBoostFactor - 1.0))
	}
	
	return 1.0 // No boost for older items
}

// GetPriorityMultiplier returns the score multiplier for a given priority
func (c *SearchConfig) GetPriorityMultiplier(priority string) float64 {
	switch priority {
	case "high":
		return c.HighPriorityMultiplier
	case "medium":
		return c.MediumPriorityMultiplier
	case "low":
		return c.LowPriorityMultiplier
	default:
		return 1.0
	}
}

// ValidateConfig ensures configuration values are reasonable
func (c *SearchConfig) ValidateConfig() error {
	if c.SemanticThreshold < 0.0 || c.SemanticThreshold > 1.0 {
		return fmt.Errorf("semantic_threshold must be between 0.0 and 1.0, got %f", c.SemanticThreshold)
	}
	
	if c.SemanticWeight < 0.0 || c.KeywordWeight < 0.0 {
		return fmt.Errorf("search weights must be non-negative")
	}
	
	if c.MaxResults <= 0 || c.DefaultLimit <= 0 {
		return fmt.Errorf("result limits must be positive")
	}
	
	if c.RecencyBoostFactor < 1.0 {
		return fmt.Errorf("recency_boost_factor must be >= 1.0, got %f", c.RecencyBoostFactor)
	}
	
	return nil
}
