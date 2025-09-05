package search

import (
	"regexp"
	"strings"
)

// QueryProcessor handles natural language query understanding and transformation
type QueryProcessor struct{}

// ProcessNaturalLanguageQuery converts a natural language question into effective search terms
func (qp *QueryProcessor) ProcessNaturalLanguageQuery(query string) []SearchStrategy {
	query = strings.TrimSpace(strings.ToLower(query))

	var strategies []SearchStrategy

	// Strategy 1: Extract key entities and concepts
	keyTerms := qp.extractKeyTerms(query)
	if len(keyTerms) > 0 {
		strategies = append(strategies, SearchStrategy{
			Terms:    keyTerms,
			Priority: "high",
			Type:     "key_terms",
		})
	}

	// Strategy 2: Question-specific processing
	questionTerms := qp.processQuestionType(query)
	if len(questionTerms) > 0 {
		strategies = append(strategies, SearchStrategy{
			Terms:    questionTerms,
			Priority: "high",
			Type:     "question_specific",
		})
	}

	// Strategy 3: Phrase extraction (bigrams/trigrams)
	phrases := qp.extractPhrases(query)
	if len(phrases) > 0 {
		strategies = append(strategies, SearchStrategy{
			Terms:    phrases,
			Priority: "medium",
			Type:     "phrases",
		})
	}

	// Strategy 4: Fallback to cleaned individual terms
	cleanTerms := qp.cleanAndFilterTerms(query)
	if len(cleanTerms) > 0 {
		strategies = append(strategies, SearchStrategy{
			Terms:    cleanTerms,
			Priority: "low",
			Type:     "individual_terms",
		})
	}

	return strategies
}

type SearchStrategy struct {
	Terms    []string
	Priority string // "high", "medium", "low"
	Type     string
}

// extractKeyTerms identifies the most important terms in a query
func (qp *QueryProcessor) extractKeyTerms(query string) []string {
	var keyTerms []string

	// Remove question words and common stopwords
	stopwords := []string{"what", "how", "when", "where", "why", "who", "which", "were", "was", "are", "is", "did", "do", "does", "they", "them", "their", "the", "a", "an", "and", "or", "but", "in", "on", "at", "to", "for", "of", "with", "by"}

	words := strings.Fields(query)
	for _, word := range words {
		word = strings.Trim(word, "?!.,")
		if len(word) > 2 && !qp.isStopword(word, stopwords) {
			keyTerms = append(keyTerms, word)
		}
	}

	return keyTerms
}

// processQuestionType provides question-specific term extraction
func (qp *QueryProcessor) processQuestionType(query string) []string {
	var terms []string

	// Video game questions
	if strings.Contains(query, "video game") || strings.Contains(query, "game") {
		terms = append(terms, "video game", "game", "playing", "game discussion")
	}

	// Meeting/conversation questions
	if regexp.MustCompile(`(meet|meeting|talk|discuss|conversation|spoke|said)`).MatchString(query) {
		terms = append(terms, "meeting", "discussion", "conversation", "talking")
	}

	// Promise/commitment questions
	if regexp.MustCompile(`(promise|commit|agree|said.*would|told.*will)`).MatchString(query) {
		terms = append(terms, "promise", "commit", "agreement", "will do", "agreed")
	}

	// People questions (extract names)
	names := qp.extractNames(query)
	terms = append(terms, names...)

	return terms
}

// extractPhrases identifies meaningful phrases (bigrams/trigrams)
func (qp *QueryProcessor) extractPhrases(query string) []string {
	words := strings.Fields(strings.ToLower(query))
	var phrases []string

	// Extract bigrams (2-word phrases)
	for i := 0; i < len(words)-1; i++ {
		phrase := words[i] + " " + words[i+1]
		if qp.isMeaningfulPhrase(phrase) {
			phrases = append(phrases, phrase)
		}
	}

	// Extract trigrams (3-word phrases)
	for i := 0; i < len(words)-2; i++ {
		phrase := words[i] + " " + words[i+1] + " " + words[i+2]
		if qp.isMeaningfulPhrase(phrase) {
			phrases = append(phrases, phrase)
		}
	}

	return phrases
}

// extractNames identifies potential names in the query
func (qp *QueryProcessor) extractNames(query string) []string {
	// Simple name extraction - look for capitalized words
	re := regexp.MustCompile(`\b[A-Z][a-z]+\b`)
	names := re.FindAllString(query, -1)

	var validNames []string
	for _, name := range names {
		// Filter out common non-name capitalized words
		if !qp.isCommonWord(strings.ToLower(name)) {
			validNames = append(validNames, name)
		}
	}

	return validNames
}

// cleanAndFilterTerms removes stopwords and short terms
func (qp *QueryProcessor) cleanAndFilterTerms(query string) []string {
	stopwords := []string{"what", "how", "when", "where", "why", "who", "which", "were", "was", "are", "is", "did", "do", "does", "they", "them", "their", "the", "a", "an", "and", "or", "but", "in", "on", "at", "to", "for", "of", "with", "by"}

	words := strings.Fields(strings.ToLower(query))
	var cleanTerms []string

	for _, word := range words {
		word = strings.Trim(word, "?!.,")
		if len(word) > 2 && !qp.isStopword(word, stopwords) {
			cleanTerms = append(cleanTerms, word)
		}
	}

	return cleanTerms
}

// Helper functions
func (qp *QueryProcessor) isStopword(word string, stopwords []string) bool {
	for _, sw := range stopwords {
		if word == sw {
			return true
		}
	}
	return false
}

func (qp *QueryProcessor) isMeaningfulPhrase(phrase string) bool {
	// Skip phrases with only stopwords or very common words
	meaninglessPatterns := []string{"they were", "were they", "what were", "what did", "did they", "of the", "in the", "to the"}

	for _, pattern := range meaninglessPatterns {
		if phrase == pattern {
			return false
		}
	}

	return len(strings.Fields(phrase)) >= 2
}

func (qp *QueryProcessor) isCommonWord(word string) bool {
	commonWords := []string{"what", "how", "when", "where", "why", "who", "which", "were", "was", "are", "is", "did", "do", "does", "they", "them", "their", "the", "a", "an", "and", "or", "but", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

	for _, common := range commonWords {
		if word == common {
			return true
		}
	}
	return false
}
