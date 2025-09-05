package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"limitless-cli/internal/models"
)

// Client handles LLM interactions
type Client struct {
	model    string
	apiKey   string
	baseURL  string
	provider string
}

// New creates a new LLM client
func New(model string) (*Client, error) {
	var provider, baseURL, apiKey string

	if strings.Contains(model, "claude") {
		provider = "anthropic"
		baseURL = "https://api.anthropic.com/v1/messages"
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
		if apiKey == "" {
			return nil, fmt.Errorf("ANTHROPIC_API_KEY environment variable not set")
		}
	} else if strings.Contains(model, "gpt") {
		provider = "openai"
		baseURL = "https://api.openai.com/v1/chat/completions"
		apiKey = os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY environment variable not set")
		}
	} else {
		return nil, fmt.Errorf("unsupported model: %s", model)
	}

	return &Client{
		model:    model,
		apiKey:   apiKey,
		baseURL:  baseURL,
		provider: provider,
	}, nil
}

// Ask generates an answer to a question using the provided search results as context
func (c *Client) Ask(question string, results []*models.SearchResult) (*models.QAResponse, error) {
	// Build context from search results
	context := c.buildContext(results)

	// Generate prompt
	prompt := c.buildPrompt(question, context)

	// Make API request
	answer, err := c.makeRequest(prompt)
	if err != nil {
		return nil, err
	}

	// Extract citations from the context
	citations := c.extractCitations(results)

	return &models.QAResponse{
		Answer:    answer,
		Citations: citations,
		Sources:   results,
	}, nil
}

func (c *Client) buildContext(results []*models.SearchResult) string {
	if len(results) == 0 {
		return "No relevant information found in the lifelogs."
	}

	var context strings.Builder
	context.WriteString("Relevant lifelog entries:\n\n")

	for i, result := range results {
		lifelog := result.Lifelog
		timestamp := lifelog.Timestamp.Format("2006-01-02 15:04")

		context.WriteString(fmt.Sprintf("[%d] %s", i+1, lifelog.ID))
		if lifelog.Speaker != "" {
			context.WriteString(fmt.Sprintf(" (%s)", lifelog.Speaker))
		}
		context.WriteString(fmt.Sprintf(" @ %s:\n", timestamp))
		context.WriteString(fmt.Sprintf("%s\n\n", lifelog.Text))
	}

	return context.String()
}

func (c *Client) buildPrompt(question, context string) string {
	return fmt.Sprintf(`You are an AI assistant that answers questions based on lifelog data.
Provide accurate, concise answers based solely on the provided context.

If the answer cannot be found in the context, say so clearly.
Always cite which lifelog entries you're referencing by their IDs (e.g., [1], [2]).

Context:
%s

Question: %s

Answer:`, context, question)
}

func (c *Client) makeRequest(prompt string) (string, error) {
	switch c.provider {
	case "openai":
		return c.makeOpenAIRequest(prompt)
	case "anthropic":
		return c.makeAnthropicRequest(prompt)
	default:
		return "", fmt.Errorf("unsupported provider: %s", c.provider)
	}
}

func (c *Client) makeOpenAIRequest(prompt string) (string, error) {
	payload := map[string]interface{}{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"max_tokens": 1000,
		"temperature": 0.1,
	}

	return c.sendRequest(payload, func(body []byte) (string, error) {
		var response struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}

		if err := json.Unmarshal(body, &response); err != nil {
			return "", err
		}

		if len(response.Choices) == 0 {
			return "", fmt.Errorf("no response from OpenAI")
		}

		return response.Choices[0].Message.Content, nil
	})
}

func (c *Client) makeAnthropicRequest(prompt string) (string, error) {
	payload := map[string]interface{}{
		"model":      c.model,
		"max_tokens": 1000,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	return c.sendRequest(payload, func(body []byte) (string, error) {
		var response struct {
			Content []struct {
				Text string `json:"text"`
				Type string `json:"type"`
			} `json:"content"`
		}

		if err := json.Unmarshal(body, &response); err != nil {
			return "", err
		}

		if len(response.Content) == 0 {
			return "", fmt.Errorf("no response from Anthropic")
		}

		return response.Content[0].Text, nil
	})
}

func (c *Client) sendRequest(payload map[string]interface{}, parseResponse func([]byte) (string, error)) (string, error) {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", c.baseURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.provider == "openai" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	} else if c.provider == "anthropic" {
		req.Header.Set("x-api-key", c.apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	var body bytes.Buffer
	_, err = body.ReadFrom(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return parseResponse(body.Bytes())
}

func (c *Client) extractCitations(results []*models.SearchResult) []models.Citation {
	var citations []models.Citation
	for _, result := range results {
		citations = append(citations, models.Citation{
			ID:        result.Lifelog.ID,
			Timestamp: result.Lifelog.Timestamp,
			Snippet:   result.Snippet,
		})
	}
	return citations
}
