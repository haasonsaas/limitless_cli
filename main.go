package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"limitless-cli/internal/cmd"
	"limitless-cli/internal/config"
)

var rootCmd = &cobra.Command{
	Use:   "limitless",
	Short: "A command-line interface for semantic search and conversational memory",
	Long: `Limitless CLI - Developer Primer

A command-line interface for semantic search and conversational memory built on the Limitless Developer API.
Unlike the GUI, the CLI is composable, scriptable, and eval-ready.`,
}

func init() {
	rootCmd.AddCommand(cmd.ConfigCmd)
	rootCmd.AddCommand(cmd.SyncCmd)
	rootCmd.AddCommand(cmd.EmbedCmd)
	rootCmd.AddCommand(cmd.SearchCmd)
	rootCmd.AddCommand(cmd.AskCmd)
	rootCmd.AddCommand(cmd.ShowCmd)
	rootCmd.AddCommand(cmd.EvalCmd)
	rootCmd.AddCommand(cmd.TuneCmd)
	rootCmd.AddCommand(cmd.VersionCmd)
}

func main() {
	// Initialize config
	if err := config.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing config: %v\n", err)
		os.Exit(1)
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
