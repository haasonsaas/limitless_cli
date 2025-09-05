package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	APIKey         string `yaml:"api_key"`
	BaseURL        string `yaml:"base_url"`
	DBPath         string `yaml:"db_path"`
	IndexPath      string `yaml:"index_path"`
	VectorDBPath   string `yaml:"vector_db_path"`
	EmbeddingModel string `yaml:"embedding_model"`
	LLMModel       string `yaml:"llm_model"`
	OutputFormat   string `yaml:"output_format"`
	OllamaURL      string `yaml:"ollama_url"`
	UseOllama      bool   `yaml:"use_ollama"`
}

var GlobalConfig *Config

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	limitlessDir := filepath.Join(homeDir, ".limitless")

	return &Config{
		APIKey:         "",
		BaseURL:        "https://api.limitless.ai",
		DBPath:         filepath.Join(limitlessDir, "limitless.db"),
		IndexPath:      filepath.Join(limitlessDir, "index.faiss"),
		VectorDBPath:   filepath.Join(limitlessDir, "vectors.db"),
		EmbeddingModel: "nomic-embed-text",
		LLMModel:       "llama3.2",
		OutputFormat:   "text",
		OllamaURL:      "http://localhost:11434",
		UseOllama:      true,
	}
}

// Init initializes the configuration
func Init() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	limitlessDir := filepath.Join(homeDir, ".limitless")
	configPath := filepath.Join(limitlessDir, "config.yaml")

	// Create limitless directory if it doesn't exist
	if err := os.MkdirAll(limitlessDir, 0755); err != nil {
		return fmt.Errorf("failed to create limitless directory: %w", err)
	}

	// Load or create config
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Create default config
		GlobalConfig = DefaultConfig()
		return SaveConfig(configPath)
	}

	// Load existing config
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	GlobalConfig = DefaultConfig()
	if err := yaml.Unmarshal(data, GlobalConfig); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Override with environment variables
	if apiKey := os.Getenv("LIMITLESS_API_KEY"); apiKey != "" {
		GlobalConfig.APIKey = apiKey
	}
	if baseURL := os.Getenv("LIMITLESS_BASE_URL"); baseURL != "" {
		GlobalConfig.BaseURL = baseURL
	}

	// Debug: Check if API key is loaded
	if GlobalConfig.APIKey == "" {
		fmt.Fprintf(os.Stderr, "Warning: No API key configured. Set LIMITLESS_API_KEY environment variable.\n")
	}

	return nil
}

// SaveConfig saves the configuration to the specified path
func SaveConfig(path string) error {
	data, err := yaml.Marshal(GlobalConfig)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}

// Get returns the global configuration
func Get() *Config {
	return GlobalConfig
}
