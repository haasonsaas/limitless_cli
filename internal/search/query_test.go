package search

import (
	"strings"
	"testing"
)

func TestProcessNaturalLanguageQuery(t *testing.T) {
	processor := &QueryProcessor{}

	tests := []struct {
		name          string
		query         string
		expectedTypes []string
		minStrategies int
	}{
		{
			name:          "simple question about what",
			query:         "what did we discuss?",
			expectedTypes: []string{"key_terms", "question_specific"},
			minStrategies: 1,
		},
		{
			name:          "who question",
			query:         "who was in the meeting?",
			expectedTypes: []string{"key_terms", "question_specific"},
			minStrategies: 1,
		},
		{
			name:          "complex natural language",
			query:         "what video games were they discussing yesterday?",
			expectedTypes: []string{"key_terms", "phrases"},
			minStrategies: 1,
		},
		{
			name:          "simple phrase",
			query:         "project planning meeting",
			expectedTypes: []string{"key_terms", "phrases"},
			minStrategies: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			strategies := processor.ProcessNaturalLanguageQuery(tt.query)
			
			if len(strategies) < tt.minStrategies {
				t.Errorf("ProcessNaturalLanguageQuery(%q) returned %d strategies, want at least %d", 
					tt.query, len(strategies), tt.minStrategies)
				return
			}

			// Check that we have at least one strategy
			found := false
			for _, strategy := range strategies {
				for _, expectedType := range tt.expectedTypes {
					if strategy.Type == expectedType {
						found = true
						break
					}
				}
				if found {
					break
				}
			}

			if !found {
				t.Errorf("ProcessNaturalLanguageQuery(%q) did not return expected strategy types %v", 
					tt.query, tt.expectedTypes)
			}
		})
	}
}

func TestExtractKeyTerms(t *testing.T) {
	processor := &QueryProcessor{}

	tests := []struct {
		name     string
		query    string
		expected []string
	}{
		{
			name:     "simple words",
			query:    "meeting with bob",
			expected: []string{"meeting", "bob"}, // Should filter "with"
		},
		{
			name:     "question words included",
			query:    "what did we discuss about the project?",
			expected: []string{"discuss", "project"}, // Should filter question words and stop words
		},
		{
			name:     "mixed case",
			query:    "Project PLANNING session",
			expected: []string{"project", "planning", "session"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.extractKeyTerms(tt.query)
			
			// Check that all expected terms are present (order may vary)
			for _, expected := range tt.expected {
				found := false
				for _, actual := range result {
					if strings.ToLower(actual) == strings.ToLower(expected) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("extractKeyTerms(%q) missing expected term '%s', got %v", 
						tt.query, expected, result)
				}
			}
		})
	}
}

func TestProcessQuestionType(t *testing.T) {
	processor := &QueryProcessor{}

	tests := []struct {
		name     string
		query    string
		hasTerms bool
	}{
		{
			name:     "what question",
			query:    "what did we discuss about the project?",
			hasTerms: true,
		},
		{
			name:     "who question", 
			query:    "who was in the meeting?",
			hasTerms: true,
		},
		{
			name:     "when question",
			query:    "when did we talk about this?",
			hasTerms: true,
		},
		{
			name:     "not a question but contains meeting keyword",
			query:    "project planning meeting",
			hasTerms: true, // Meeting keyword triggers question processing
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.processQuestionType(tt.query)
			
			if tt.hasTerms && len(result) == 0 {
				t.Errorf("processQuestionType(%q) expected terms but got none", tt.query)
			}
			
			if !tt.hasTerms && len(result) > 0 {
				t.Errorf("processQuestionType(%q) expected no terms but got %v", tt.query, result)
			}
		})
	}
}

func TestExtractPhrases(t *testing.T) {
	processor := &QueryProcessor{}

	tests := []struct {
		name     string
		query    string
		minPhrases int
	}{
		{
			name:       "multiple words",
			query:      "video game discussion yesterday",
			minPhrases: 1, // Should extract some bigrams/trigrams
		},
		{
			name:       "long sentence", 
			query:      "what video games were they discussing yesterday",
			minPhrases: 1, // Should extract phrases
		},
		{
			name:       "single word",
			query:      "meeting",
			minPhrases: 0, // No phrases from single word
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.extractPhrases(tt.query)
			
			if len(result) < tt.minPhrases {
				t.Errorf("extractPhrases(%q) returned %d phrases, want at least %d", 
					tt.query, len(result), tt.minPhrases)
			}
		})
	}
}

func TestCleanAndFilterTerms(t *testing.T) {
	processor := &QueryProcessor{}

	tests := []struct {
		name     string
		query    string
		excludes []string // Words that should be filtered out
	}{
		{
			name:     "stop words filtered",
			query:    "the quick brown fox and the lazy dog",
			excludes: []string{"the", "and"},
		},
		{
			name:     "punctuation removed",
			query:    "meeting, planning! session?",
			excludes: []string{",", "!", "?"},
		},
		{
			name:     "short words filtered",
			query:    "a big meeting on the project",
			excludes: []string{"a", "on"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.cleanAndFilterTerms(tt.query)
			
			// Check that excluded words are not present
			for _, exclude := range tt.excludes {
				for _, term := range result {
					if strings.ToLower(term) == strings.ToLower(exclude) {
						t.Errorf("cleanAndFilterTerms(%q) should exclude '%s' but found it in %v", 
							tt.query, exclude, result)
					}
				}
			}

			// Should return at least some terms (unless input is all stop words)
			if len(result) == 0 && len(strings.Fields(tt.query)) > 2 {
				t.Errorf("cleanAndFilterTerms(%q) returned no terms", tt.query)
			}
		})
	}
}

func TestSearchStrategyCombination(t *testing.T) {
	processor := &QueryProcessor{}

	// Test that different query types produce appropriate strategy combinations
	testQueries := []string{
		"what video games were they discussing?",
		"project planning meeting tomorrow", 
		"who was talking about the fundraising deck?",
		"meeting with bob about the project",
	}

	for _, query := range testQueries {
		t.Run(query, func(t *testing.T) {
			strategies := processor.ProcessNaturalLanguageQuery(query)
			
			if len(strategies) == 0 {
				t.Errorf("Query '%s' produced no search strategies", query)
				return
			}

			// Check that strategies have required fields
			for i, strategy := range strategies {
				if len(strategy.Terms) == 0 {
					t.Errorf("Strategy %d for query '%s' has no terms", i, query)
				}
				
				if strategy.Type == "" {
					t.Errorf("Strategy %d for query '%s' has no type", i, query)
				}
				
				if strategy.Priority == "" {
					t.Errorf("Strategy %d for query '%s' has no priority", i, query)
				}
			}

			// Log strategies for debugging
			t.Logf("Query '%s' produced %d strategies:", query, len(strategies))
			for i, strategy := range strategies {
				t.Logf("  %d: type=%s, priority=%s, terms=%v", 
					i, strategy.Type, strategy.Priority, strategy.Terms)
			}
		})
	}
}
