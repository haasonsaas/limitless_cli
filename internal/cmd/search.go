package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"limitless-cli/internal/config"
	"limitless-cli/internal/db"
	"limitless-cli/internal/models"
	"limitless-cli/internal/search"
)

var (
	searchJSON  bool
	searchDate  string
	searchLimit int
)

var SearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search lifelogs semantically and/or by keyword",
	Long: `Search command performs semantic and keyword search on your lifelogs.

Examples:
  limitless search "what did I promise Bob about fundraising"
  limitless search "meeting with Sarah" --date "2025-08-01..2025-08-31"
  limitless search "project updates" --limit 5 --json`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := strings.Join(args, " ")
		return runSearch(query)
	},
}

func init() {
	SearchCmd.Flags().BoolVar(&searchJSON, "json", false, "Output results in JSON format")
	SearchCmd.Flags().StringVar(&searchDate, "date", "", "Filter by date range (YYYY-MM-DD..YYYY-MM-DD)")
	SearchCmd.Flags().IntVar(&searchLimit, "limit", 10, "Maximum number of results")
}

func runSearch(query string) error {
	cfg := config.Get()

	// Open database
	database, err := db.New(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}
	defer database.Close()

	// Parse date range if provided
	var since *time.Time
	var until *time.Time
	if searchDate != "" {
		if err := parseDateRange(searchDate, &since, &until); err != nil {
			return fmt.Errorf("invalid date range: %v", err)
		}
	}

	// Initialize search engine
	searchEngine, err := search.New(cfg.IndexPath, cfg.EmbeddingModel)
	if err != nil {
		return fmt.Errorf("failed to initialize search: %v", err)
	}
	defer searchEngine.Close()

	// Perform hybrid search (text + semantic)
	results, err := searchEngine.Search(query, searchLimit, since, until)
	if err != nil {
		return fmt.Errorf("search failed: %v", err)
	}

	// Output results
	return outputSearchResults(results, cfg.OutputFormat)
}

func parseDateRange(dateRange string, since, until **time.Time) error {
	parts := strings.Split(dateRange, "..")
	if len(parts) != 2 {
		return fmt.Errorf("date range must be in format YYYY-MM-DD..YYYY-MM-DD")
	}

	start, err := time.Parse("2006-01-02", strings.TrimSpace(parts[0]))
	if err != nil {
		return fmt.Errorf("invalid start date: %v", err)
	}
	*since = &start

	end, err := time.Parse("2006-01-02", strings.TrimSpace(parts[1]))
	if err != nil {
		return fmt.Errorf("invalid end date: %v", err)
	}
	// Set to end of day
	endOfDay := end.Add(24*time.Hour - time.Nanosecond)
	*until = &endOfDay

	return nil
}

func outputSearchResults(results []*models.SearchResult, outputFormat string) error {
	if searchJSON || outputFormat == "json" {
		return outputSearchResultsJSON(results)
	}

	return outputSearchResultsText(results)
}

func outputSearchResultsJSON(results []*models.SearchResult) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(map[string]interface{}{
		"results": results,
		"count":   len(results),
	})
}

func outputSearchResultsText(results []*models.SearchResult) error {
	if len(results) == 0 {
		fmt.Println("🔍 No results found.")
		fmt.Println("💡 Try different keywords or check if you've synced your data with 'limitless sync'")
		return nil
	}

	fmt.Printf("🔍 Found %d result(s):\n\n", len(results))

	for i, result := range results {
		lifelog := result.Lifelog

		// Format timestamp with better formatting
		timestamp := lifelog.Timestamp.Format("Jan 02, 2006 15:04")

		// Prepare speaker info with better formatting
		speaker := ""
		if lifelog.Speaker != "" && lifelog.Speaker != "unknown" {
			speaker = fmt.Sprintf(" 👤 %s", lifelog.Speaker)
		}

		// Show snippet or full text
		text := lifelog.Text
		if result.Snippet != "" {
			text = result.Snippet
		}

		// Truncate long text more intelligently
		if len(text) > 300 {
			// Try to break at sentence end
			truncated := text[:297]
			if lastPeriod := strings.LastIndex(truncated, "."); lastPeriod > 200 {
				text = text[:lastPeriod+1] + "..."
			} else {
				text = truncated + "..."
			}
		}

		// Show relevance score with better formatting
		scoreStr := ""
		if result.Score > 0 {
			scoreStr = fmt.Sprintf(" ⭐ %.2f", result.Score)
		}

		// More attractive formatting
		fmt.Printf("📄 %d. %s%s%s\n", i+1, timestamp, speaker, scoreStr)
		fmt.Printf("   %s\n", text)
		fmt.Printf("   💾 %s\n\n", lifelog.ID)
	}

	return nil
}
