package models

import (
	"time"
)

// Lifelog represents a single lifelog entry
type Lifelog struct {
	ID             string    `json:"id" db:"id"`
	Timestamp      time.Time `json:"timestamp" db:"timestamp"`
	Text           string    `json:"text" db:"text"`
	Speaker        string    `json:"speaker" db:"speaker"`
	ConversationID string    `json:"conversation_id" db:"conversation_id"`
	AudioURL       string    `json:"audio_url,omitempty" db:"audio_url"`
	Embedding      []float32 `json:"-" db:"embedding"`
}

// SearchResult represents a search result with relevance score
type SearchResult struct {
	Lifelog *Lifelog `json:"lifelog"`
	Score   float64  `json:"score"`
	Snippet string   `json:"snippet,omitempty"`
}

// QAResponse represents a response from the ask command
type QAResponse struct {
	Answer    string         `json:"answer"`
	Citations []Citation     `json:"citations"`
	Sources   []*SearchResult `json:"sources,omitempty"`
}

// Citation represents a citation in QA responses
type Citation struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Snippet   string    `json:"snippet,omitempty"`
}
