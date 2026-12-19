package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yyYank/goodbye/internal/config"
	"github.com/yyYank/goodbye/internal/mise"
)

var brewCmd = &cobra.Command{
	Use:   "brew",
	Short: "Migrate tools from Homebrew to other package managers",
	Long: `Migrate tools from Homebrew to other package managers.

Use --mise to migrate Homebrew-managed tools that can be replaced by mise.
Migration candidates are shown first, then the migration runs after a [y/N] prompt.`,
	Example: `  # Preview candidates, confirm [y/N], then migrate
  goodbye brew --mise

  # Migrate without confirmation
  goodbye brew --mise -f`,
	RunE: runBrew,
}

var (
	brewMise    bool
	brewForce   bool
	brewVerbose bool
)

func init() {
	rootCmd.AddCommand(brewCmd)

	brewCmd.Flags().BoolVar(&brewMise, "mise", false, "Migrate tools from Homebrew to mise")
	addForceFlag(brewCmd, &brewForce)
	brewCmd.Flags().BoolVarP(&brewVerbose, "verbose", "v", false, "Verbose output")
}

func runBrew(cmd *cobra.Command, args []string) error {
	if !brewMise {
		return fmt.Errorf("please specify a migration target (e.g., --mise)")
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	opts := mise.MigrateOptions{
		Verbose: brewVerbose,
	}

	return previewAndRun(cmd, brewForce, func(dryRun bool) error {
		opts.DryRun = dryRun
		err := mise.Migrate(cfg, opts)
		if errors.Is(err, mise.ErrNoCandidates) {
			return errNothingToDo
		}
		return err
	})
}
