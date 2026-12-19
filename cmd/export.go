package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/yyYank/goodbye/internal/agenthistory"
	"github.com/yyYank/goodbye/internal/brew"
	"github.com/yyYank/goodbye/internal/config"
	"github.com/yyYank/goodbye/internal/mise"
	"github.com/yyYank/goodbye/internal/npm"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export package manager configurations",
	Long:  `Export package manager configurations to files for backup or migration.`,
}

var exportBrewCmd = &cobra.Command{
	Use:   "brew",
	Short: "Export Homebrew configuration",
	Long: `Export the current Homebrew environment to files.

By default, exports:
  - formula: brew list --installed-on-request
  - cask: brew list --cask
  - tap: brew tap

These commands can be customized in ~/.goodbye.toml`,
	Example: `  # Preview, confirm [y/N], then export
  goodbye export brew --dir ~/goodbye-export

  # Export without confirmation
  goodbye export brew --dir ~/goodbye-export -f`,
	RunE: runExportBrew,
}

var exportNpmCmd = &cobra.Command{
	Use:   "npm",
	Short: "Export npm global packages",
	Long:  `Export globally installed npm packages to a file.`,
	Example: `  # Preview, confirm [y/N], then export
  goodbye export npm --dir ~/npm-export

  # Export without confirmation
  goodbye export npm --dir ~/npm-export -f`,
	RunE: runExportNpm,
}

var exportMiseCmd = &cobra.Command{
	Use:   "mise",
	Short: "Export mise configuration",
	Long: `Export the current mise environment to a configuration file.

Exports all installed mise tools to either:
  - .mise.toml (default)
  - .tool-versions`,
	Example: `  # Preview, confirm [y/N], then export
  goodbye export mise --dir ~/goodbye-export

  # Export as .tool-versions format
  goodbye export mise --format tool-versions

  # Export without confirmation
  goodbye export mise --dir ~/goodbye-export -f`,
	RunE: runExportMise,
}

func newExportAgentHistoryCmd(agent agenthistory.Agent) *cobra.Command {
	var source string
	c := &cobra.Command{
		Use:   agent.Name,
		Short: fmt.Sprintf("Export %s history (history.jsonl and %s/**/*.jsonl)", agent.Name, agent.SessionDir),
		Example: fmt.Sprintf(`  # Preview, confirm [y/N], then export to ~/goodbye-export/%[1]s/
  goodbye export %[1]s --dir ~/goodbye-export

  # Export without confirmation
  goodbye export %[1]s --dir ~/goodbye-export -f`, agent.Name),
		RunE: func(cmd *cobra.Command, args []string) error {
			return previewAndRun(cmd, exportForce, func(dryRun bool) error {
				return agenthistory.Export(agent, agenthistory.ExportOptions{
					Source: source,
					Dir:    exportDir,
					DryRun: dryRun,
					Out:    cmd.OutOrStdout(),
				})
			})
		},
	}
	c.Flags().StringVar(&exportDir, "dir", ".", "Output directory for exported files")
	addForceFlag(c, &exportForce)
	c.Flags().StringVar(&source, "source", "", fmt.Sprintf("Source directory (default ~/%s)", agent.DefaultSource))
	return c
}

var (
	exportDir        string
	exportForce      bool
	exportVerbose    bool
	exportMiseFormat string
	exportNpmFormat  string
)

func init() {
	rootCmd.AddCommand(exportCmd)
	exportCmd.AddCommand(exportBrewCmd)
	exportCmd.AddCommand(exportNpmCmd)
	exportCmd.AddCommand(exportMiseCmd)
	exportCmd.AddCommand(newExportAgentHistoryCmd(agenthistory.Claude))
	exportCmd.AddCommand(newExportAgentHistoryCmd(agenthistory.Codex))

	exportBrewCmd.Flags().StringVar(&exportDir, "dir", ".", "Output directory for exported files")
	addForceFlag(exportBrewCmd, &exportForce)
	exportBrewCmd.Flags().BoolVarP(&exportVerbose, "verbose", "v", false, "Verbose output")

	exportNpmCmd.Flags().StringVar(&exportDir, "dir", ".", "Output directory for exported files")
	addForceFlag(exportNpmCmd, &exportForce)
	exportNpmCmd.Flags().BoolVarP(&exportVerbose, "verbose", "v", false, "Verbose output")
	exportNpmCmd.Flags().StringVar(&exportNpmFormat, "format", "text", "Output format (text or mise; mise uses npm JSON output and merges into .mise.toml)")

	exportMiseCmd.Flags().StringVar(&exportDir, "dir", ".", "Output directory for exported files")
	addForceFlag(exportMiseCmd, &exportForce)
	exportMiseCmd.Flags().BoolVarP(&exportVerbose, "verbose", "v", false, "Verbose output")
	exportMiseCmd.Flags().StringVar(&exportMiseFormat, "format", "toml", "Output format (toml or tool-versions)")
}

func runExportBrew(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load config: %v\n", err)
		cfg = config.DefaultConfig()
	}

	opts := brew.ExportOptions{
		Dir:     exportDir,
		Verbose: exportVerbose,
	}

	return previewAndRun(cmd, exportForce, func(dryRun bool) error {
		opts.DryRun = dryRun
		return brew.Export(cfg, opts)
	})
}

func runExportNpm(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load config: %v\n", err)
		cfg = config.DefaultConfig()
	}

	npmCfg := &npm.NpmExportConfig{
		GlobalCmd: cfg.Npm.Export.GlobalCmd,
	}

	opts := npm.ExportOptions{
		Dir:     exportDir,
		Verbose: exportVerbose,
		Format:  exportNpmFormat,
		Out:     cmd.OutOrStdout(),
	}

	return previewAndRun(cmd, exportForce, func(dryRun bool) error {
		opts.DryRun = dryRun
		return npm.Export(npmCfg, opts)
	})
}

func runExportMise(cmd *cobra.Command, args []string) error {
	opts := mise.ExportOptions{
		Dir:     exportDir,
		Verbose: exportVerbose,
		Format:  exportMiseFormat,
	}

	return previewAndRun(cmd, exportForce, func(dryRun bool) error {
		opts.DryRun = dryRun
		return mise.Export(opts)
	})
}
