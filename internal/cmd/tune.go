package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"limitless-cli/internal/config"
	"limitless-cli/internal/search"
)

var TuneCmd = &cobra.Command{
	Use:   "tune",
	Short: "Tune search parameters for optimal results",
	Long: `Configure search parameters to optimize for different use cases:
- precision: Favor highly relevant results over quantity
- recall: Find as many relevant results as possible
- recency: Prioritize recent conversations
- default: Reset to balanced default settings`,
}

var tunePrecisionCmd = &cobra.Command{
	Use:   "precision",
	Short: "Optimize search for high precision (fewer but more relevant results)",
	RunE:  runTunePrecision,
}

var tuneRecallCmd = &cobra.Command{
	Use:   "recall", 
	Short: "Optimize search for high recall (find more results)",
	RunE:  runTuneRecall,
}

var tuneRecencyCmd = &cobra.Command{
	Use:   "recency",
	Short: "Optimize search to heavily favor recent conversations",
	RunE:  runTuneRecency,
}

var tuneDefaultCmd = &cobra.Command{
	Use:   "default",
	Short: "Reset search parameters to balanced defaults",
	RunE:  runTuneDefault,
}

var tuneShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current search configuration",
	RunE:  runTuneShow,
}

var tuneCustomCmd = &cobra.Command{
	Use:   "custom",
	Short: "Set custom search parameters",
	Long: `Set custom search parameters using flags:
  --semantic-threshold: Minimum similarity for semantic results (0.0-1.0)
  --semantic-weight: Weight for semantic results vs keyword results
  --keyword-weight: Weight for keyword results
  --recency-boost: Boost factor for recent items
  --recency-days: Number of days to apply recency boost`,
	RunE: runTuneCustom,
}

var (
	semanticThreshold float64
	semanticWeight    float64
	keywordWeight     float64
	recencyBoost      float64
	recencyDays       float64
	outputJSON        bool
)

func init() {
	TuneCmd.AddCommand(tunePrecisionCmd)
	TuneCmd.AddCommand(tuneRecallCmd)
	TuneCmd.AddCommand(tuneRecencyCmd)
	TuneCmd.AddCommand(tuneDefaultCmd)
	TuneCmd.AddCommand(tuneShowCmd)
	TuneCmd.AddCommand(tuneCustomCmd)
	
	// Add flags for custom tuning
	tuneCustomCmd.Flags().Float64Var(&semanticThreshold, "semantic-threshold", -1, "Semantic similarity threshold (0.0-1.0)")
	tuneCustomCmd.Flags().Float64Var(&semanticWeight, "semantic-weight", -1, "Weight for semantic search results")
	tuneCustomCmd.Flags().Float64Var(&keywordWeight, "keyword-weight", -1, "Weight for keyword search results")
	tuneCustomCmd.Flags().Float64Var(&recencyBoost, "recency-boost", -1, "Boost factor for recent items (>=1.0)")
	tuneCustomCmd.Flags().Float64Var(&recencyDays, "recency-days", -1, "Number of days for recency boost")
	
	// JSON output flag
	tuneShowCmd.Flags().BoolVar(&outputJSON, "json", false, "Output configuration as JSON")
}

func runTunePrecision(cmd *cobra.Command, args []string) error {
	cfg := config.Get()
	
	// Initialize search engine to get current config
	searchEngine, err := search.New(cfg.IndexPath, cfg.EmbeddingModel)
	if err != nil {
		return fmt.Errorf("failed to initialize search engine: %w", err)
	}
	defer searchEngine.Close()
	
	// Apply precision tuning
	searchEngine.TuneForPrecision()
	
	fmt.Println("🎯 Search tuned for precision:")
	fmt.Println("  • Higher semantic similarity threshold")
	fmt.Println("  • Stronger preference for semantic matches")
	fmt.Println("  • Stronger priority weighting")
	fmt.Println()
	fmt.Println("This configuration favors fewer but highly relevant results.")
	
	return nil
}

func runTuneRecall(cmd *cobra.Command, args []string) error {
	cfg := config.Get()
	
	searchEngine, err := search.New(cfg.IndexPath, cfg.EmbeddingModel)
	if err != nil {
		return fmt.Errorf("failed to initialize search engine: %w", err)
	}
	defer searchEngine.Close()
	
	searchEngine.TuneForRecall()
	
	fmt.Println("🔍 Search tuned for recall:")
	fmt.Println("  • Lower semantic similarity threshold")
	fmt.Println("  • Balanced semantic and keyword weighting")
	fmt.Println("  • Gentler priority weighting")
	fmt.Println()
	fmt.Println("This configuration finds more results, including less obvious matches.")
	
	return nil
}

func runTuneRecency(cmd *cobra.Command, args []string) error {
	cfg := config.Get()
	
	searchEngine, err := search.New(cfg.IndexPath, cfg.EmbeddingModel)
	if err != nil {
		return fmt.Errorf("failed to initialize search engine: %w", err)
	}
	defer searchEngine.Close()
	
	searchEngine.TuneForRecency()
	
	fmt.Println("⏱️ Search tuned for recency:")
	fmt.Println("  • Strong boost for recent conversations")
	fmt.Println("  • Shorter recency window (7 days)")
	fmt.Println("  • Recent items appear first")
	fmt.Println()
	fmt.Println("This configuration prioritizes your latest conversations.")
	
	return nil
}

func runTuneDefault(cmd *cobra.Command, args []string) error {
	cfg := config.Get()
	
	searchEngine, err := search.New(cfg.IndexPath, cfg.EmbeddingModel)
	if err != nil {
		return fmt.Errorf("failed to initialize search engine: %w", err)
	}
	defer searchEngine.Close()
	
	// Reset to default config
	err = searchEngine.SetConfig(search.DefaultSearchConfig())
	if err != nil {
		return fmt.Errorf("failed to set default config: %w", err)
	}
	
	fmt.Println("⚖️  Search reset to balanced defaults:")
	fmt.Println("  • Balanced precision and recall")
	fmt.Println("  • Semantic and keyword search weighted appropriately")
	fmt.Println("  • Moderate recency boost")
	fmt.Println()
	fmt.Println("This is the recommended configuration for most users.")
	
	return nil
}

func runTuneShow(cmd *cobra.Command, args []string) error {
	cfg := config.Get()
	
	searchEngine, err := search.New(cfg.IndexPath, cfg.EmbeddingModel)
	if err != nil {
		return fmt.Errorf("failed to initialize search engine: %w", err)
	}
	defer searchEngine.Close()
	
	searchConfig := searchEngine.GetConfig()
	
	if outputJSON {
		jsonData, err := json.MarshalIndent(searchConfig, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal config to JSON: %w", err)
		}
		fmt.Println(string(jsonData))
		return nil
	}
	
	fmt.Println("🔧 Current Search Configuration:")
	fmt.Println()
	fmt.Printf("Semantic Search:\n")
	fmt.Printf("  Threshold: %.2f\n", searchConfig.SemanticThreshold)
	fmt.Printf("  Weight: %.2f\n", searchConfig.SemanticWeight)
	fmt.Printf("  Keyword Weight: %.2f\n", searchConfig.KeywordWeight)
	fmt.Println()
	fmt.Printf("Results:\n")
	fmt.Printf("  Max Results: %d\n", searchConfig.MaxResults)
	fmt.Printf("  Default Limit: %d\n", searchConfig.DefaultLimit)
	fmt.Println()
	fmt.Printf("Recency Boost:\n")
	fmt.Printf("  Boost Factor: %.2fx\n", searchConfig.RecencyBoostFactor)
	fmt.Printf("  Boost Window: %.0f days\n", searchConfig.RecencyDecayDays)
	fmt.Println()
	fmt.Printf("Priority Multipliers:\n")
	fmt.Printf("  High: %.2fx\n", searchConfig.HighPriorityMultiplier)
	fmt.Printf("  Medium: %.2fx\n", searchConfig.MediumPriorityMultiplier)
	fmt.Printf("  Low: %.2fx\n", searchConfig.LowPriorityMultiplier)
	
	return nil
}

func runTuneCustom(cmd *cobra.Command, args []string) error {
	cfg := config.Get()
	
	searchEngine, err := search.New(cfg.IndexPath, cfg.EmbeddingModel)
	if err != nil {
		return fmt.Errorf("failed to initialize search engine: %w", err)
	}
	defer searchEngine.Close()
	
	// Get current config as base
	searchConfig := *searchEngine.GetConfig()
	
	// Apply custom parameters if provided
	updated := false
	
	if semanticThreshold >= 0 {
		searchConfig.SemanticThreshold = semanticThreshold
		updated = true
		fmt.Printf("✓ Set semantic threshold to %.2f\n", semanticThreshold)
	}
	
	if semanticWeight >= 0 {
		searchConfig.SemanticWeight = semanticWeight
		updated = true
		fmt.Printf("✓ Set semantic weight to %.2f\n", semanticWeight)
	}
	
	if keywordWeight >= 0 {
		searchConfig.KeywordWeight = keywordWeight
		updated = true
		fmt.Printf("✓ Set keyword weight to %.2f\n", keywordWeight)
	}
	
	if recencyBoost >= 1.0 {
		searchConfig.RecencyBoostFactor = recencyBoost
		updated = true
		fmt.Printf("✓ Set recency boost to %.2fx\n", recencyBoost)
	}
	
	if recencyDays >= 0 {
		searchConfig.RecencyDecayDays = recencyDays
		updated = true
		fmt.Printf("✓ Set recency window to %.0f days\n", recencyDays)
	}
	
	if !updated {
		fmt.Println("No parameters specified. Use --help to see available options.")
		return nil
	}
	
	// Validate and apply the configuration
	if err := searchEngine.SetConfig(&searchConfig); err != nil {
		return fmt.Errorf("failed to apply custom configuration: %w", err)
	}
	
	fmt.Println()
	fmt.Println("🎯 Custom search configuration applied successfully!")
	fmt.Println("Test your settings with: limitless search \"your query\"")
	
	return nil
}
