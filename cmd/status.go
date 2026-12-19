package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yyYank/goodbye/internal/config"
	"github.com/yyYank/goodbye/internal/status"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check environment drift and sync status",
	Long: `Check for environment drift and dotfiles sync status.

This command detects:
- Hardcoded absolute paths that should use environment variables
- Tools declared in dotfiles that are not installed
- Dotfiles sync status (broken symlinks, uncommitted changes, etc.)

Detected issues are fixed one by one after a [y/N/q] prompt.
Use -f to apply every fix without prompting.`,
	Example: `  # Check, then confirm each fix [y/N/q]
  goodbye status

  # Check and apply every fix without prompting
  goodbye status -f

  # Check only path issues
  goodbye status --only paths

  # Check only tool issues
  goodbye status --only tools

  # Check only dotfiles status
  goodbye status --only dotfiles

  # Verbose output
  goodbye status --verbose`,
	RunE: runStatus,
}

var (
	statusForce    bool
	statusVerbose  bool
	statusOnly     string
	statusContinue bool
)

func init() {
	rootCmd.AddCommand(statusCmd)

	statusCmd.Flags().BoolVarP(&statusForce, "force", "f", false, "Apply every fix without prompting")
	statusCmd.Flags().BoolVarP(&statusVerbose, "verbose", "v", false, "Verbose output")
	statusCmd.Flags().StringVar(&statusOnly, "only", "", "Check only specific type (paths, tools, or dotfiles)")
	statusCmd.Flags().BoolVar(&statusContinue, "continue", false, "Continue on errors")
}

func runStatus(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Validate --only flag
	if statusOnly != "" && statusOnly != "paths" && statusOnly != "tools" && statusOnly != "dotfiles" {
		return fmt.Errorf("invalid --only value: %s (must be 'paths', 'tools', or 'dotfiles')", statusOnly)
	}

	opts := status.Options{
		Force:    statusForce,
		Verbose:  statusVerbose,
		Only:     statusOnly,
		Continue: statusContinue,
	}

	fmt.Println("[status] Checking environment drift...")
	fmt.Println()

	result, err := status.Check(cfg, opts)
	if err != nil {
		return fmt.Errorf("status check failed: %w", err)
	}

	status.PrintResult(result, opts)

	totalIssues := len(result.PathIssues) + len(result.ToolIssues) + len(result.DotfilesIssues)
	if totalIssues > 0 {
		fmt.Println()
		if err := status.ApplyFixes(cfg, result, opts); err != nil {
			return fmt.Errorf("failed to apply fixes: %w", err)
		}
	}

	return nil
}
