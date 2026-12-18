package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yyYank/goodbye/internal/agenthistory"
	"github.com/yyYank/goodbye/internal/brew"
	"github.com/yyYank/goodbye/internal/config"
	"github.com/yyYank/goodbye/internal/dotfiles"
	"github.com/yyYank/goodbye/internal/mise"
	"github.com/yyYank/goodbye/internal/npm"
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import package manager configurations",
	Long:  `Import package manager configurations from exported files.`,
}

var importBrewCmd = &cobra.Command{
	Use:   "brew",
	Short: "Import Homebrew configuration",
	Long: `Import a Homebrew environment from exported files.

Reads the files created by 'goodbye export brew' and installs
the packages on the current system.`,
	Example: `  # Dry-run (default) - preview what will be imported
  goodbye import brew --dir ~/goodbye-export

  # Actually import
  goodbye import brew --dir ~/goodbye-export --apply

  # Import only formulas
  goodbye import brew --dir ~/goodbye-export --only formula --apply

  # Import without taps
  goodbye import brew --dir ~/goodbye-export --skip-taps --apply

  # Continue on errors
  goodbye import brew --dir ~/goodbye-export --apply --continue`,
	RunE: runImportBrew,
}

var importMiseCmd = &cobra.Command{
	Use:   "mise",
	Short: "Import mise configuration",
	Long: `Import mise tools from a configuration file.

Reads .mise.toml or .tool-versions files and installs
the tools on the current system.`,
	Example: `  # Dry-run (default) - preview what will be imported
  goodbye import mise --dir ~/goodbye-export

  # Actually import
  goodbye import mise --dir ~/goodbye-export --apply

  # Import from specific file
  goodbye import mise --dir ~/goodbye-export --file .tool-versions --apply

  # Import and set as global
  goodbye import mise --dir ~/goodbye-export --apply --global

  # Continue on errors
  goodbye import mise --dir ~/goodbye-export --apply --continue`,
	RunE: runImportMise,
}

var importNpmCmd = &cobra.Command{
	Use:   "npm",
	Short: "Import npm global packages",
	Long: `Import globally installed npm packages from an exported file.

Reads npm-global.txt created by 'goodbye export npm' and installs
the packages on the current system.`,
	Example: `  # Dry-run (default) - preview what will be imported
  goodbye import npm --dir ~/npm-export

  # Actually import
  goodbye import npm --dir ~/npm-export --apply

  # Continue on errors
  goodbye import npm --dir ~/npm-export --apply --continue`,
	RunE: runImportNpm,
}

var importDotfilesCmd = &cobra.Command{
	Use:   "dotfiles",
	Short: "Import dotfiles to home directory",
	Long: `Import dotfiles from a synced repository to your home directory.

Reads dotfiles from the local repository and copies or symlinks them
to your home directory.

When --url is specified, the repository will be cloned or updated first
(equivalent to the old 'goodbye sync' command).

Files to import are configured in ~/.goodbye.toml under [dotfiles].`,
	Example: `  # Dry-run (default) - preview what will be imported
  goodbye import dotfiles

  # Actually import
  goodbye import dotfiles --apply

  # Clone/sync repository and import (replaces 'goodbye sync')
  goodbye import dotfiles --url https://github.com/username/dotfiles --apply

  # Specify custom local path for repository
  goodbye import dotfiles --url https://github.com/username/dotfiles --path ~/my-dotfiles --apply

  # Use copy instead of symlink
  goodbye import dotfiles --apply --copy

  # Import without backup
  goodbye import dotfiles --apply --no-backup

  # Continue on errors
  goodbye import dotfiles --apply --continue`,
	RunE: runImportDotfiles,
}

var importDotfilesBackupCmd = &cobra.Command{
	Use:   "dotfiles-backup",
	Short: "Recover dotfiles from backups",
	Long: `Recover dotfiles from backup files created during import.

When 'goodbye import dotfiles --apply' is run with backup enabled,
existing files are saved as <filename>.backup.<timestamp>.
This command recovers those backups to their original locations.`,
	Example: `  # Dry-run (default) - preview what will be recovered
  goodbye import dotfiles-backup

  # Actually recover
  goodbye import dotfiles-backup --apply

  # Recover from a specific timestamp
  goodbye import dotfiles-backup --apply --timestamp 20260215071045

  # Recover latest backups (default)
  goodbye import dotfiles-backup --apply --timestamp latest

  # Continue on errors
  goodbye import dotfiles-backup --apply --continue`,
	RunE: runImportDotfilesBackup,
}

var (
	importDir            string
	importApply          bool
	importVerbose        bool
	importOnly           string
	importSkipTaps       bool
	importContinue       bool
	importMiseFile       string
	importMiseGlobal     bool
	importDotfilesCopy   bool
	importDotfilesNoBack bool
	importDotfilesURL    string
	importDotfilesPath   string
	importBackupTS      string
)

func newImportAgentHistoryCmd(agent agenthistory.Agent) *cobra.Command {
	var (
		dir      string
		apply    bool
		target   string
		rewrites []string
	)
	c := &cobra.Command{
		Use:   agent.Name,
		Short: fmt.Sprintf("Import %s history exported by 'goodbye export %s'", agent.Name, agent.Name),
		Long: fmt.Sprintf(`Import %[1]s history from <dir>/%[1]s/.

Existing session files are skipped. %[2]s is merged by appending
only lines that are not already present.`, agent.Name, agent.HistoryFile),
		Example: fmt.Sprintf(`  # Dry-run (default)
  goodbye import %[1]s --dir ~/goodbye-export

  # Actually import
  goodbye import %[1]s --dir ~/goodbye-export --apply

  # Import from another machine whose home directory differs
  goodbye import %[1]s --dir ~/goodbye-export --rewrite /Users/old=/Users/new --apply`, agent.Name),
		RunE: func(cmd *cobra.Command, args []string) error {
			var rs []agenthistory.Rewrite
			for _, s := range rewrites {
				r, err := agenthistory.ParseRewrite(s)
				if err != nil {
					return err
				}
				rs = append(rs, r)
			}
			return agenthistory.Import(agent, agenthistory.ImportOptions{
				Dir:      dir,
				Target:   target,
				Rewrites: rs,
				DryRun:   !apply,
				Out:      cmd.OutOrStdout(),
			})
		},
	}
	c.Flags().StringVar(&dir, "dir", ".", "Directory containing exported files")
	c.Flags().BoolVar(&apply, "apply", false, "Actually perform the import (default is dry-run)")
	c.Flags().StringVar(&target, "target", "", fmt.Sprintf("Target directory (default ~/%s)", agent.DefaultSource))
	c.Flags().StringArrayVar(&rewrites, "rewrite", nil, "Rewrite paths in contents and project directory names: <old>=<new> (repeatable)")
	return c
}

func init() {
	rootCmd.AddCommand(importCmd)
	importCmd.AddCommand(importBrewCmd)
	importCmd.AddCommand(importNpmCmd)
	importCmd.AddCommand(importMiseCmd)
	importCmd.AddCommand(importDotfilesCmd)
	importCmd.AddCommand(importDotfilesBackupCmd)
	importCmd.AddCommand(newImportAgentHistoryCmd(agenthistory.Claude))
	importCmd.AddCommand(newImportAgentHistoryCmd(agenthistory.Codex))

	importBrewCmd.Flags().StringVar(&importDir, "dir", ".", "Directory containing exported files")
	importBrewCmd.Flags().BoolVar(&importApply, "apply", false, "Actually perform the import (default is dry-run)")
	importBrewCmd.Flags().BoolVarP(&importVerbose, "verbose", "v", false, "Verbose output")
	importBrewCmd.Flags().StringVar(&importOnly, "only", "", "Import only specific type (formula, cask, or tap)")
	importBrewCmd.Flags().BoolVar(&importSkipTaps, "skip-taps", false, "Skip importing taps")
	importBrewCmd.Flags().BoolVar(&importContinue, "continue", false, "Continue on errors")

	importNpmCmd.Flags().StringVar(&importDir, "dir", ".", "Directory containing exported files")
	importNpmCmd.Flags().BoolVar(&importApply, "apply", false, "Actually perform the import (default is dry-run)")
	importNpmCmd.Flags().BoolVarP(&importVerbose, "verbose", "v", false, "Verbose output")
	importNpmCmd.Flags().BoolVar(&importContinue, "continue", false, "Continue on errors")

	importMiseCmd.Flags().StringVar(&importDir, "dir", ".", "Directory containing exported files")
	importMiseCmd.Flags().BoolVar(&importApply, "apply", false, "Actually perform the import (default is dry-run)")
	importMiseCmd.Flags().BoolVarP(&importVerbose, "verbose", "v", false, "Verbose output")
	importMiseCmd.Flags().StringVar(&importMiseFile, "file", "", "Specific file to import (e.g., .mise.toml or .tool-versions)")
	importMiseCmd.Flags().BoolVar(&importMiseGlobal, "global", false, "Set imported tools as global")
	importMiseCmd.Flags().BoolVar(&importContinue, "continue", false, "Continue on errors")

	importDotfilesCmd.Flags().BoolVar(&importApply, "apply", false, "Actually perform the import (default is dry-run)")
	importDotfilesCmd.Flags().BoolVarP(&importVerbose, "verbose", "v", false, "Verbose output")
	importDotfilesCmd.Flags().BoolVar(&importDotfilesCopy, "copy", false, "Copy files instead of creating symlinks")
	importDotfilesCmd.Flags().BoolVar(&importDotfilesNoBack, "no-backup", false, "Do not backup existing files")
	importDotfilesCmd.Flags().BoolVar(&importContinue, "continue", false, "Continue on errors")
	importDotfilesCmd.Flags().StringVar(&importDotfilesURL, "url", "", "Repository URL to clone/sync (replaces 'goodbye sync')")
	importDotfilesCmd.Flags().StringVar(&importDotfilesPath, "path", "", "Local path to clone/store dotfiles (default: ~/.dotfiles)")

	importDotfilesBackupCmd.Flags().BoolVar(&importApply, "apply", false, "Actually perform the recovery (default is dry-run)")
	importDotfilesBackupCmd.Flags().BoolVarP(&importVerbose, "verbose", "v", false, "Verbose output")
	importDotfilesBackupCmd.Flags().StringVar(&importBackupTS, "timestamp", "latest", "Backup timestamp to recover (default: latest)")
	importDotfilesBackupCmd.Flags().BoolVar(&importContinue, "continue", false, "Continue on errors")
}

func runImportBrew(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	opts := brew.ImportOptions{
		Dir:      importDir,
		DryRun:   !importApply,
		Verbose:  importVerbose,
		Only:     importOnly,
		SkipTaps: importSkipTaps,
		Continue: importContinue,
	}

	return brew.Import(cfg, opts)
}

func runImportNpm(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	npmCfg := &npm.NpmImportConfig{
		GlobalInstallCmd: cfg.Npm.Import.GlobalInstallCmd,
	}

	opts := npm.ImportOptions{
		Dir:      importDir,
		DryRun:   !importApply,
		Verbose:  importVerbose,
		Continue: importContinue,
	}

	return npm.Import(npmCfg, opts)
}

func runImportMise(cmd *cobra.Command, args []string) error {
	opts := mise.ImportOptions{
		Dir:      importDir,
		File:     importMiseFile,
		DryRun:   !importApply,
		Verbose:  importVerbose,
		Continue: importContinue,
		Global:   importMiseGlobal,
	}

	return mise.Import(opts)
}

func runImportDotfiles(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// If --url is specified, sync (clone/pull) the repository first
	if importDotfilesURL != "" {
		localPath := importDotfilesPath
		if localPath == "" {
			localPath = cfg.Dotfiles.LocalPath
		}

		syncOpts := dotfiles.SyncOptions{
			Repository: importDotfilesURL,
			LocalPath:  localPath,
			DryRun:     !importApply,
			Verbose:    importVerbose,
		}

		if err := dotfiles.Sync(cfg, syncOpts); err != nil {
			return fmt.Errorf("failed to sync repository: %w", err)
		}

		// If dry-run, don't proceed to import
		if !importApply {
			fmt.Println()
			fmt.Println("Run with --apply to sync the repository and import dotfiles.")
			return nil
		}
	}

	// Determine symlink setting: config default, unless --copy flag is set
	useSymlink := cfg.Dotfiles.Symlink
	if importDotfilesCopy {
		useSymlink = false
	}

	// Determine backup setting: config default, unless --no-backup flag is set
	useBackup := cfg.Dotfiles.Backup
	if importDotfilesNoBack {
		useBackup = false
	}

	opts := dotfiles.ImportOptions{
		DryRun:   !importApply,
		Verbose:  importVerbose,
		Symlink:  useSymlink,
		Backup:   useBackup,
		Files:    cfg.Dotfiles.Files,
		Continue: importContinue,
	}

	return dotfiles.Import(cfg, opts)
}

func runImportDotfilesBackup(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	opts := dotfiles.BackupOptions{
		DryRun:    !importApply,
		Verbose:   importVerbose,
		Timestamp: importBackupTS,
		Continue:  importContinue,
	}

	return dotfiles.Backup(cfg, opts)
}
