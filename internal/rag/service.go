package rag

import (
	"fmt"
	"strings"

	"limitless-cli/internal/models"
	"limitless-cli/internal/ollama"
)

// Service handles RAG (Retrieval-Augmented Generation) using Ollama
type RAGService struct {
	ollamaClient *ollama.Client
	model        string
}

// NewRAGService creates a new RAG service
func NewRAGService(ollamaURL, model string) (*RAGService, error) {
	if model == "" {
		model = "llama3.2"
	}

	ollamaClient := ollama.NewClient(ollamaURL)

	// Check if Ollama is available
	if !ollamaClient.IsAvailable() {
		return nil, fmt.Errorf("Ollama is not available at %s. Please make sure Ollama is running", ollamaURL)
	}

	return &RAGService{
		ollamaClient: ollamaClient,
		model:        model,
	}, nil
}

// Ask generates an answer using RAG with the provided search results as context
func (r *RAGService) Ask(question string, searchResults []*models.SearchResult) (*models.QAResponse, error) {
	// Build context from search results
	context := r.buildContext(searchResults)

	// Generate RAG prompt
	prompt := r.buildRAGPrompt(question, context)

	// Get response from Ollama
	answer, err := r.ollamaClient.Generate(r.model, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate answer: %w", err)
	}

	// Extract citations from search results
	citations := r.extractCitations(searchResults)

	return &models.QAResponse{
		Answer:    strings.TrimSpace(answer),
		Citations: citations,
		Sources:   searchResults,
	}, nil
}

// buildContext creates a context string from search results
func (r *RAGService) buildContext(results []*models.SearchResult) string {
	if len(results) == 0 {
		return "No relevant information found in the lifelogs."
	}

	var context strings.Builder
	context.WriteString("Relevant lifelog entries:\n\n")

	for i, result := range results {
		lifelog := result.Lifelog
		timestamp := lifelog.Timestamp.Format("2006-01-02 15:04")

		// Use snippet if available, otherwise use part of the full text
		text := result.Snippet
		if text == "" {
			text = lifelog.Text
		}

		// Limit context length per entry
		if len(text) > 500 {
			text = text[:497] + "..."
		}

		context.WriteString(fmt.Sprintf("[%d] ID: %s", i+1, lifelog.ID))
		if lifelog.Speaker != "" && lifelog.Speaker != "Unknown" {
			context.WriteString(fmt.Sprintf(" | Speaker: %s", lifelog.Speaker))
		}
		context.WriteString(fmt.Sprintf(" | Time: %s\n", timestamp))
		context.WriteString(fmt.Sprintf("Content: %s\n\n", text))
	}

	return context.String()
}

// buildRAGPrompt creates a prompt for RAG-based question answering
func (r *RAGService) buildRAGPrompt(question, context string) string {
	return fmt.Sprintf(`You are an AI assistant that answers questions about personal lifelogs and conversations.

Instructions:
- Answer the question based ONLY on the provided context from lifelogs
- Be accurate and specific
- If you reference information, cite the lifelog ID in brackets like [1], [2], etc.
- If the answer cannot be found in the context, say "I cannot find information about that in the provided lifelogs"
- Keep your answer concise but complete
- If there are multiple relevant pieces of information, summarize them clearly

Context from lifelogs:
%s

Question: %s

Answer:`, context, question)
}

// extractCitations creates citations from search results
func (r *RAGService) extractCitations(results []*models.SearchResult) []models.Citation {
	var citations []models.Citation

	for _, result := range results {
		lifelog := result.Lifelog

		// Create snippet for citation
		snippet := result.Snippet
		if snippet == "" && len(lifelog.Text) > 0 {
			snippet = lifelog.Text
			if len(snippet) > 100 {
				snippet = snippet[:97] + "..."
			}
		}

		citation := models.Citation{
			ID:        lifelog.ID,
			Timestamp: lifelog.Timestamp,
			Snippet:   snippet,
		}

		citations = append(citations, citation)
	}

	return citations
}

// ListAvailableModels returns available models from Ollama
func (r *RAGService) ListAvailableModels() ([]string, error) {
	return r.ollamaClient.ListModels()
}

// ChatWithContext performs a conversational interaction with context
func (r *RAGService) ChatWithContext(messages []ollama.Message, searchResults []*models.SearchResult) (string, error) {
	// Add context as system message
	context := r.buildContext(searchResults)
	systemMessage := ollama.Message{
		Role: "system",
		Content: fmt.Sprintf(`You are an AI assistant with access to personal lifelog data. Use the following context to answer questions:

%s

Always cite your sources using lifelog IDs when referencing information.`, context),
	}

	// Prepend system message
	allMessages := append([]ollama.Message{systemMessage}, messages...)

	return r.ollamaClient.Chat(r.model, allMessages)
}
