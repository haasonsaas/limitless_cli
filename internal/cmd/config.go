package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"limitless-cli/internal/config"
)

var ConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration settings",
	Long: `Config command helps manage your Limitless CLI configuration.

Examples:
  limitless config show          # Show current configuration
  limitless config init          # Initialize configuration file
  limitless config set-key <key> # Set API key interactively`,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		return showConfig()
	},
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration file",
	RunE: func(cmd *cobra.Command, args []string) error {
		return initConfig()
	},
}

var configSetKeyCmd = &cobra.Command{
	Use:   "set-key <api-key>",
	Short: "Set your Limitless API key",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setApiKey(args[0])
	},
}

func init() {
	ConfigCmd.AddCommand(configShowCmd)
	ConfigCmd.AddCommand(configInitCmd)
	ConfigCmd.AddCommand(configSetKeyCmd)
}

func showConfig() error {
	cfg := config.Get()

	fmt.Printf("📁 Configuration Location:\n")
	homeDir, _ := os.UserHomeDir()
	configPath := filepath.Join(homeDir, ".limitless", "config.yaml")
	fmt.Printf("   %s\n\n", configPath)

	fmt.Printf("⚙️  Current Settings:\n")
	fmt.Printf("   API Key: %s\n", maskApiKey(cfg.APIKey))
	fmt.Printf("   Base URL: %s\n", cfg.BaseURL)
	fmt.Printf("   Database: %s\n", cfg.DBPath)
	fmt.Printf("   Index: %s\n", cfg.IndexPath)
	fmt.Printf("   Embedding Model: %s\n", cfg.EmbeddingModel)
	fmt.Printf("   LLM Model: %s\n", cfg.LLMModel)
	fmt.Printf("   Output Format: %s\n", cfg.OutputFormat)

	fmt.Printf("\n🌍 Environment Variables:\n")
	if key := os.Getenv("LIMITLESS_API_KEY"); key != "" {
		fmt.Printf("   LIMITLESS_API_KEY: %s\n", maskApiKey(key))
	} else {
		fmt.Printf("   LIMITLESS_API_KEY: (not set)\n")
	}

	if url := os.Getenv("LIMITLESS_BASE_URL"); url != "" {
		fmt.Printf("   LIMITLESS_BASE_URL: %s\n", url)
	}

	if key := os.Getenv("OPENAI_API_KEY"); key != "" {
		fmt.Printf("   OPENAI_API_KEY: %s\n", maskApiKey(key))
	}

	if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
		fmt.Printf("   ANTHROPIC_API_KEY: %s\n", maskApiKey(key))
	}

	return nil
}

func initConfig() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	limitlessDir := filepath.Join(homeDir, ".limitless")
	configPath := filepath.Join(limitlessDir, "config.yaml")

	// Check if config already exists
	if _, err := os.Stat(configPath); err == nil {
		fmt.Printf("⚠️  Configuration already exists at %s\n", configPath)
		return nil
	}

	// Create directory
	if err := os.MkdirAll(limitlessDir, 0755); err != nil {
		return fmt.Errorf("failed to create limitless directory: %w", err)
	}

	// Copy example config
	examplePath := "example-config.yaml"
	if _, err := os.Stat(examplePath); err == nil {
		// Copy example config
		data, err := os.ReadFile(examplePath)
		if err == nil {
			err = os.WriteFile(configPath, data, 0644)
			if err == nil {
				fmt.Printf("✅ Configuration initialized at %s\n", configPath)
				fmt.Printf("📝 Please edit the config file and add your API key.\n")
				return nil
			}
		}
	}

	// Fallback: create basic config
	if err := config.SaveConfig(configPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("✅ Configuration initialized at %s\n", configPath)
	fmt.Printf("📝 Please edit the config file and add your API key.\n")
	return nil
}

func setApiKey(apiKey string) error {
	if apiKey == "" {
		return fmt.Errorf("API key cannot be empty")
	}

	cfg := config.Get()
	cfg.APIKey = apiKey

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	configPath := filepath.Join(homeDir, ".limitless", "config.yaml")
	if err := config.SaveConfig(configPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("✅ API key updated successfully!\n")
	fmt.Printf("🔑 Key: %s\n", maskApiKey(apiKey))
	return nil
}

func maskApiKey(key string) string {
	if key == "" {
		return "(not set)"
	}
	if len(key) < 10 {
		return "***"
	}
	return key[:10] + "***"
}
