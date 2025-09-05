package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

const Version = "1.0.0"

var VersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Limitless CLI v%s\n", Version)
		fmt.Printf("A command-line interface for semantic search and conversational memory\n")
		fmt.Printf("Built with ❤️  using Go and Bubble Tea\n")
	},
}
