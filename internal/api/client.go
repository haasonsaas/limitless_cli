package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"limitless-cli/internal/config"
	"limitless-cli/internal/errors"
	"limitless-cli/internal/models"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// LifelogsResponse represents the response from the lifelogs API
type LifelogsResponse struct {
	Data struct {
		Lifelogs   []RawLifelog `json:"lifelogs"`
		NextCursor string       `json:"next_cursor,omitempty"`
		HasMore    bool         `json:"has_more"`
	} `json:"data"`
}

// RawLifelog represents the raw lifelog structure from the API
type RawLifelog struct {
	ID       string `json:"id"`
	Title    string `json:"title,omitempty"`
	Markdown string `json:"markdown,omitempty"`
	Contents []struct {
		Content      string `json:"content"`
		Type         string `json:"type"`
		SpeakerName  string `json:"speakerName,omitempty"`
		StartTime    string `json:"startTime,omitempty"`
		EndTime      string `json:"endTime,omitempty"`
		StartOffset  int    `json:"startOffsetMs,omitempty"`
		EndOffset    int    `json:"endOffsetMs,omitempty"`
	} `json:"contents"`
	StartTime string `json:"startTime,omitempty"`
	EndTime   string `json:"endTime,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// ChatsResponse represents the response from the chats API
type ChatsResponse struct {
	Data       []Chat `json:"data"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

// Chat represents a chat conversation
type Chat struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewClient creates a new API client
func NewClient() *Client {
	cfg := config.Get()
	return &Client{
		baseURL:    cfg.BaseURL,
		apiKey:     cfg.APIKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// makeRequest makes an authenticated request to the API
func (c *Client) makeRequest(method, endpoint string, params url.Values) (*http.Response, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("API key not configured. Set LIMITLESS_API_KEY environment variable or add to config")
	}

	fullURL := c.baseURL + endpoint
	if params != nil {
		fullURL += "?" + params.Encode()
	}

	req, err := http.NewRequest(method, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "limitless-cli/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		// Try to read error body for better error messages
		var errorBody []byte
		if resp.Body != nil {
			errorBody, _ = io.ReadAll(resp.Body)
			resp.Body.Close()
		}

		var baseErr error
		if len(errorBody) > 0 && len(errorBody) < 500 {
			baseErr = fmt.Errorf("API error: %s", string(errorBody))
		} else {
			baseErr = fmt.Errorf("HTTP status %d", resp.StatusCode)
		}

		// Return user-friendly API error
		return nil, errors.NewAPIError(resp.StatusCode, "API request", baseErr)
	}

	return resp, nil
}

// GetLifelogsConverted fetches lifelogs from the API and converts them to our internal model
func (c *Client) GetLifelogsConverted(since *time.Time, cursor string, limit int) ([]models.Lifelog, string, bool, error) {
	params := url.Values{}

	if since != nil {
		params.Set("since", since.Format(time.RFC3339))
	}

	if cursor != "" {
		params.Set("cursor", cursor)
	}

	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}

	resp, err := c.makeRequest("GET", "/v1/lifelogs", params)
	if err != nil {
		return nil, "", false, err
	}
	defer resp.Body.Close()

	var rawResp LifelogsResponse
	if err := json.NewDecoder(resp.Body).Decode(&rawResp); err != nil {
		return nil, "", false, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert raw lifelogs to our internal model
	var lifelogs []models.Lifelog
	for _, rawLifelog := range rawResp.Data.Lifelogs {
		lifelog := c.convertRawLifelog(rawLifelog)
		lifelogs = append(lifelogs, lifelog)
	}

	return lifelogs, rawResp.Data.NextCursor, rawResp.Data.HasMore, nil
}

// GetLifelogs fetches lifelogs from the API (legacy method name for compatibility)
func (c *Client) GetLifelogs(since *time.Time, cursor string, limit int) (*LifelogsResponse, error) {
	// This is kept for compatibility but not used - we use GetLifelogsConverted instead
	return nil, fmt.Errorf("use GetLifelogsConverted instead")
}

func (c *Client) convertRawLifelog(raw RawLifelog) models.Lifelog {
	lifelog := models.Lifelog{
		ID: raw.ID,
	}

	// Use markdown if available, otherwise combine blockquote content
	if raw.Markdown != "" {
		lifelog.Text = raw.Markdown
	} else {
		// Combine all blockquote content into text
		var textParts []string
		for _, content := range raw.Contents {
			if content.Type == "blockquote" && content.Content != "" {
				textParts = append(textParts, content.Content)
			}
		}
		lifelog.Text = strings.Join(textParts, " ")
	}

	// Extract speaker info from first blockquote with a speaker
	var speaker string
	for _, content := range raw.Contents {
		if content.Type == "blockquote" && content.SpeakerName != "" && content.SpeakerName != "Unknown" {
			speaker = content.SpeakerName
			break
		}
	}
	lifelog.Speaker = speaker

	// Parse timestamps - use the main lifelog start time first
	var timestamp time.Time
	if raw.StartTime != "" {
		if t, err := time.Parse(time.RFC3339, raw.StartTime); err == nil {
			timestamp = t
		}
	}

	// If no main timestamp, try first content timestamp
	if timestamp.IsZero() {
		for _, content := range raw.Contents {
			if content.StartTime != "" {
				if t, err := time.Parse(time.RFC3339, content.StartTime); err == nil {
					timestamp = t
					break
				}
			}
		}
	}

	// Fallback to created time
	if timestamp.IsZero() && raw.CreatedAt != "" {
		if t, err := time.Parse(time.RFC3339, raw.CreatedAt); err == nil {
			timestamp = t
		}
	}

	// Set default timestamp if still empty
	if timestamp.IsZero() {
		timestamp = time.Now()
	}

	lifelog.Timestamp = timestamp
	return lifelog
}

// GetChats fetches chats from the API
func (c *Client) GetChats(cursor string, limit int) (*ChatsResponse, error) {
	params := url.Values{}

	if cursor != "" {
		params.Set("cursor", cursor)
	}

	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}

	resp, err := c.makeRequest("GET", "/v1/chats", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var chatsResp ChatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatsResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &chatsResp, nil
}

// DownloadAudio downloads audio for a lifelog
func (c *Client) DownloadAudio(lifelogID string) ([]byte, error) {
	params := url.Values{}
	params.Set("lifelog_id", lifelogID)

	resp, err := c.makeRequest("GET", "/v1/download-audio", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read the audio data
	audioData := make([]byte, resp.ContentLength)
	_, err = resp.Body.Read(audioData)
	if err != nil {
		return nil, fmt.Errorf("failed to read audio data: %w", err)
	}

	return audioData, nil
}
