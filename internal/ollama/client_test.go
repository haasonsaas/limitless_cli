package ollama

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	client := NewClient("http://localhost:11434")

	if client.baseURL != "http://localhost:11434" {
		t.Errorf("Expected baseURL 'http://localhost:11434', got '%s'", client.baseURL)
	}

	if client.httpClient == nil {
		t.Error("HTTP client should not be nil")
	}

	if client.httpClient.Timeout != 60*time.Second {
		t.Errorf("Expected timeout 60s, got %v", client.httpClient.Timeout)
	}
}

func TestNewClientDefaultURL(t *testing.T) {
	client := NewClient("")

	if client.baseURL != "http://localhost:11434" {
		t.Errorf("Expected default baseURL 'http://localhost:11434', got '%s'", client.baseURL)
	}
}

func TestListModels(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			t.Errorf("Expected path '/api/tags', got '%s'", r.URL.Path)
		}

		response := map[string]interface{}{
			"models": []map[string]interface{}{
				{"name": "llama3.2"},
				{"name": "nomic-embed-text"},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	models, err := client.ListModels()

	if err != nil {
		t.Fatalf("ListModels() error = %v", err)
	}

	if len(models) != 2 {
		t.Errorf("Expected 2 models, got %d", len(models))
	}

	if models[0] != "llama3.2" {
		t.Errorf("Expected first model 'llama3.2', got '%s'", models[0])
	}

	if models[1] != "nomic-embed-text" {
		t.Errorf("Expected second model 'nomic-embed-text', got '%s'", models[1])
	}
}

func TestGetEmbedding(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embeddings" {
			t.Errorf("Expected path '/api/embeddings', got '%s'", r.URL.Path)
		}

		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		// Parse request
		var req EmbeddingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.Model != "nomic-embed-text" {
			t.Errorf("Expected model 'nomic-embed-text', got '%s'", req.Model)
		}

		if req.Prompt != "test text" {
			t.Errorf("Expected prompt 'test text', got '%s'", req.Prompt)
		}

		// Mock response
		response := EmbeddingResponse{
			Embedding: []float32{0.1, 0.2, 0.3, 0.4},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	embedding, err := client.GetEmbedding("nomic-embed-text", "test text")

	if err != nil {
		t.Fatalf("GetEmbedding() error = %v", err)
	}

	expectedEmbedding := []float32{0.1, 0.2, 0.3, 0.4}
	if len(embedding) != len(expectedEmbedding) {
		t.Errorf("Expected embedding length %d, got %d", len(expectedEmbedding), len(embedding))
		return
	}

	for i, val := range embedding {
		if val != expectedEmbedding[i] {
			t.Errorf("Expected embedding[%d] = %f, got %f", i, expectedEmbedding[i], val)
		}
	}
}

func TestGetEmbeddingDefaultModel(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req EmbeddingRequest
		json.NewDecoder(r.Body).Decode(&req)

		// Should use default model when empty string is passed
		if req.Model != "nomic-embed-text" {
			t.Errorf("Expected default model 'nomic-embed-text', got '%s'", req.Model)
		}

		response := EmbeddingResponse{Embedding: []float32{0.1}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	_, err := client.GetEmbedding("", "test")

	if err != nil {
		t.Fatalf("GetEmbedding() with default model error = %v", err)
	}
}

func TestGenerate(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			t.Errorf("Expected path '/api/generate', got '%s'", r.URL.Path)
		}

		// Parse request
		var req GenerateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.Model != "llama3.2" {
			t.Errorf("Expected model 'llama3.2', got '%s'", req.Model)
		}

		if req.Prompt != "test prompt" {
			t.Errorf("Expected prompt 'test prompt', got '%s'", req.Prompt)
		}

		if req.Stream != false {
			t.Errorf("Expected stream false, got %v", req.Stream)
		}

		// Mock response
		response := GenerateResponse{
			Response: "Hello world!",
			Done:     true,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	response, err := client.Generate("llama3.2", "test prompt")

	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	expectedResponse := "Hello world!"
	if response != expectedResponse {
		t.Errorf("Expected response '%s', got '%s'", expectedResponse, response)
	}
}

func TestGenerateDefaultModel(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req GenerateRequest
		json.NewDecoder(r.Body).Decode(&req)

		// Should use default model
		if req.Model != "llama3.2" {
			t.Errorf("Expected default model 'llama3.2', got '%s'", req.Model)
		}

		response := GenerateResponse{Response: "test", Done: true}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	_, err := client.Generate("", "test")

	if err != nil {
		t.Fatalf("Generate() with default model error = %v", err)
	}
}

func TestChat(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Errorf("Expected path '/api/chat', got '%s'", r.URL.Path)
		}

		// Parse request
		var req ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.Model != "llama3.2" {
			t.Errorf("Expected model 'llama3.2', got '%s'", req.Model)
		}

		if len(req.Messages) != 1 {
			t.Errorf("Expected 1 message, got %d", len(req.Messages))
		}

		if req.Messages[0].Content != "Hello" {
			t.Errorf("Expected message content 'Hello', got '%s'", req.Messages[0].Content)
		}

		// Mock response
		response := ChatResponse{
			Message: Message{
				Role:    "assistant",
				Content: "Hi there!",
			},
			Done: true,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	messages := []Message{
		{Role: "user", Content: "Hello"},
	}

	response, err := client.Chat("llama3.2", messages)

	if err != nil {
		t.Fatalf("Chat() error = %v", err)
	}

	if !strings.Contains(response, "Hi there!") {
		t.Errorf("Expected response to contain 'Hi there!', got '%s'", response)
	}
}

func TestIsAvailable(t *testing.T) {
	// Mock server that returns 200
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			t.Errorf("Expected path '/api/tags', got '%s'", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{"models": []interface{}{}})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	available := client.IsAvailable()

	if !available {
		t.Error("IsAvailable() expected true but got false")
	}
}

func TestIsAvailableError(t *testing.T) {
	// Mock server that returns 500
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	available := client.IsAvailable()

	if available {
		t.Error("IsAvailable() expected false but got true")
	}
}

func TestErrorHandling(t *testing.T) {
	// Mock server that returns errors
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal server error"))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	// Test that API methods return errors properly
	_, err := client.ListModels()
	if err == nil {
		t.Error("Expected error from ListModels but got nil")
	}

	_, err = client.GetEmbedding("model", "text")
	if err == nil {
		t.Error("Expected error from GetEmbedding but got nil")
	}

	_, err = client.Generate("model", "prompt")
	if err == nil {
		t.Error("Expected error from Generate but got nil")
	}

	messages := []Message{{Role: "user", Content: "test"}}
	_, err = client.Chat("model", messages)
	if err == nil {
		t.Error("Expected error from Chat but got nil")
	}
}

func TestJSONDecodingError(t *testing.T) {
	// Mock server that returns invalid JSON
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("invalid json"))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	_, err := client.ListModels()
	if err == nil {
		t.Error("Expected JSON decode error from ListModels but got nil")
	}

	_, err = client.GetEmbedding("model", "text")
	if err == nil {
		t.Error("Expected JSON decode error from GetEmbedding but got nil")
	}
}
