package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"limitless-cli/internal/config"
	"limitless-cli/internal/db"
)

var showJSON bool

var ShowCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Display full transcript of a single lifelog",
	Long: `Show command displays the full transcript of a specific lifelog entry.

Examples:
  limitless show lifelog_456
  limitless show lifelog_456 --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runShow(args[0])
	},
}

func init() {
	ShowCmd.Flags().BoolVar(&showJSON, "json", false, "Output in JSON format")
}

func runShow(id string) error {
	cfg := config.Get()

	// Open database
	database, err := db.New(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}
	defer database.Close()

	// Get lifelog
	lifelog, err := database.GetLifelog(id)
	if err != nil {
		return fmt.Errorf("failed to get lifelog: %v", err)
	}

	// Output lifelog
	if showJSON || cfg.OutputFormat == "json" {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(lifelog)
	}

	// Text format
	fmt.Printf("ID: %s\n", lifelog.ID)
	fmt.Printf("Timestamp: %s\n", lifelog.Timestamp.Format("2006-01-02 15:04:05"))

	if lifelog.Speaker != "" {
		fmt.Printf("Speaker: %s\n", lifelog.Speaker)
	}

	if lifelog.ConversationID != "" {
		fmt.Printf("Conversation: %s\n", lifelog.ConversationID)
	}

	if lifelog.AudioURL != "" {
		fmt.Printf("Audio: %s\n", lifelog.AudioURL)
	}

	fmt.Printf("\nTranscript:\n")
	fmt.Printf("%s\n", formatTranscript(lifelog.Text))

	return nil
}

func formatTranscript(text string) string {
	// Add some basic formatting
	lines := strings.Split(text, "\n")
	var formatted []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Indent the text slightly
		formatted = append(formatted, "  "+line)
	}

	return strings.Join(formatted, "\n")
}
