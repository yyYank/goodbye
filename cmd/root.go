package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "goodbye",
	Short: "A CLI tool for managing development environment package migrations",
	Long: `goodbye is a CLI tool for macOS that helps organize and migrate development
environment package management step by step.

Key features:
  - Homebrew, npm, pnpm, Go, Cargo and uv export / import
  - Homebrew -> mise gradual migration (brew --mise)
  - User-defined commands for flexible retrieval

Commands show a dry-run and ask [y/N] before making changes. Use -f to skip the prompt.`,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Global flags can be added here if needed
}
