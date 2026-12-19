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
	Example: `  # Preview what will be imported, confirm [y/N], then run
  goodbye import brew --dir ~/goodbye-export

  # Import without confirmation
  goodbye import brew --dir ~/goodbye-export -f

  # Import only formulas
  goodbye import brew --dir ~/goodbye-export --only formula

  # Import without taps
  goodbye import brew --dir ~/goodbye-export --skip-taps

  # Continue on errors
  goodbye import brew --dir ~/goodbye-export --continue`,
	RunE: runImportBrew,
}

var importMiseCmd = &cobra.Command{
	Use:   "mise",
	Short: "Import mise configuration",
	Long: `Import mise tools from a configuration file.

Reads .mise.toml or .tool-versions files and installs
the tools on the current system.`,
	Example: `  # Preview what will be imported, confirm [y/N], then run
  goodbye import mise --dir ~/goodbye-export

  # Import without confirmation
  goodbye import mise --dir ~/goodbye-export -f

  # Import from specific file
  goodbye import mise --dir ~/goodbye-export --file .tool-versions

  # Import and set as global
  goodbye import mise --dir ~/goodbye-export --global

  # Continue on errors
  goodbye import mise --dir ~/goodbye-export --continue`,
	RunE: runImportMise,
}

var importNpmCmd = &cobra.Command{
	Use:   "npm",
	Short: "Import npm global packages",
	Long: `Import globally installed npm packages from an exported file.

Reads npm-global.txt created by 'goodbye export npm' and installs
the packages on the current system.`,
	Example: `  # Preview what will be imported, confirm [y/N], then run
  goodbye import npm --dir ~/npm-export

  # Import without confirmation
  goodbye import npm --dir ~/npm-export -f

  # Continue on errors
  goodbye import npm --dir ~/npm-export --continue`,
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
	Example: `  # Preview what will be imported, confirm [y/N], then run
  goodbye import dotfiles

  # Import without confirmation
  goodbye import dotfiles -f

  # Clone/sync repository and import (replaces 'goodbye sync')
  goodbye import dotfiles --url https://github.com/username/dotfiles

  # Specify custom local path for repository
  goodbye import dotfiles --url https://github.com/username/dotfiles --path ~/my-dotfiles

  # Use copy instead of symlink
  goodbye import dotfiles --copy

  # Import without backup
  goodbye import dotfiles --no-backup

  # Continue on errors
  goodbye import dotfiles --continue`,
	RunE: runImportDotfiles,
}

var importDotfilesBackupCmd = &cobra.Command{
	Use:   "dotfiles-backup",
	Short: "Recover dotfiles from backups",
	Long: `Recover dotfiles from backup files created during import.

When 'goodbye import dotfiles' is run with backup enabled,
existing files are saved as <filename>.backup.<timestamp>.
This command recovers those backups to their original locations.`,
	Example: `  # Preview what will be recovered, confirm [y/N], then run
  goodbye import dotfiles-backup

  # Recover without confirmation
  goodbye import dotfiles-backup -f

  # Recover from a specific timestamp
  goodbye import dotfiles-backup --timestamp 20260215071045

  # Recover latest backups (default)
  goodbye import dotfiles-backup --timestamp latest

  # Continue on errors
  goodbye import dotfiles-backup --continue`,
	RunE: runImportDotfilesBackup,
}

var (
	importDir            string
	importForce          bool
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
		force    bool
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

  # Import without confirmation
  goodbye import %[1]s --dir ~/goodbye-export -f

  # Import from another machine whose home directory differs
  goodbye import %[1]s --dir ~/goodbye-export --rewrite /Users/old=/Users/new`, agent.Name),
		RunE: func(cmd *cobra.Command, args []string) error {
			var rs []agenthistory.Rewrite
			for _, s := range rewrites {
				r, err := agenthistory.ParseRewrite(s)
				if err != nil {
					return err
				}
				rs = append(rs, r)
			}
			return previewAndRun(cmd, force, func(dryRun bool) error {
				return agenthistory.Import(agent, agenthistory.ImportOptions{
					Dir:      dir,
					Target:   target,
					Rewrites: rs,
					DryRun:   dryRun,
					Out:      cmd.OutOrStdout(),
				})
			})
		},
	}
	c.Flags().StringVar(&dir, "dir", ".", "Directory containing exported files")
	addForceFlag(c, &force)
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
	addForceFlag(importBrewCmd, &importForce)
	importBrewCmd.Flags().BoolVarP(&importVerbose, "verbose", "v", false, "Verbose output")
	importBrewCmd.Flags().StringVar(&importOnly, "only", "", "Import only specific type (formula, cask, or tap)")
	importBrewCmd.Flags().BoolVar(&importSkipTaps, "skip-taps", false, "Skip importing taps")
	importBrewCmd.Flags().BoolVar(&importContinue, "continue", false, "Continue on errors")

	importNpmCmd.Flags().StringVar(&importDir, "dir", ".", "Directory containing exported files")
	addForceFlag(importNpmCmd, &importForce)
	importNpmCmd.Flags().BoolVarP(&importVerbose, "verbose", "v", false, "Verbose output")
	importNpmCmd.Flags().BoolVar(&importContinue, "continue", false, "Continue on errors")

	importMiseCmd.Flags().StringVar(&importDir, "dir", ".", "Directory containing exported files")
	addForceFlag(importMiseCmd, &importForce)
	importMiseCmd.Flags().BoolVarP(&importVerbose, "verbose", "v", false, "Verbose output")
	importMiseCmd.Flags().StringVar(&importMiseFile, "file", "", "Specific file to import (e.g., .mise.toml or .tool-versions)")
	importMiseCmd.Flags().BoolVar(&importMiseGlobal, "global", false, "Set imported tools as global")
	importMiseCmd.Flags().BoolVar(&importContinue, "continue", false, "Continue on errors")

	addForceFlag(importDotfilesCmd, &importForce)
	importDotfilesCmd.Flags().BoolVarP(&importVerbose, "verbose", "v", false, "Verbose output")
	importDotfilesCmd.Flags().BoolVar(&importDotfilesCopy, "copy", false, "Copy files instead of creating symlinks")
	importDotfilesCmd.Flags().BoolVar(&importDotfilesNoBack, "no-backup", false, "Do not backup existing files")
	importDotfilesCmd.Flags().BoolVar(&importContinue, "continue", false, "Continue on errors")
	importDotfilesCmd.Flags().StringVar(&importDotfilesURL, "url", "", "Repository URL to clone/sync (replaces 'goodbye sync')")
	importDotfilesCmd.Flags().StringVar(&importDotfilesPath, "path", "", "Local path to clone/store dotfiles (default: ~/.dotfiles)")

	addForceFlag(importDotfilesBackupCmd, &importForce)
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
		Verbose:  importVerbose,
		Only:     importOnly,
		SkipTaps: importSkipTaps,
		Continue: importContinue,
	}

	return previewAndRun(cmd, importForce, func(dryRun bool) error {
		opts.DryRun = dryRun
		return brew.Import(cfg, opts)
	})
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
		Verbose:  importVerbose,
		Continue: importContinue,
	}

	return previewAndRun(cmd, importForce, func(dryRun bool) error {
		opts.DryRun = dryRun
		return npm.Import(npmCfg, opts)
	})
}

func runImportMise(cmd *cobra.Command, args []string) error {
	opts := mise.ImportOptions{
		Dir:      importDir,
		File:     importMiseFile,
		Verbose:  importVerbose,
		Continue: importContinue,
		Global:   importMiseGlobal,
	}

	return previewAndRun(cmd, importForce, func(dryRun bool) error {
		opts.DryRun = dryRun
		return mise.Import(opts)
	})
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
			Verbose:    importVerbose,
		}
		run := func(dryRun bool) error {
			syncOpts.DryRun = dryRun
			if err := dotfiles.Sync(cfg, syncOpts); err != nil {
				return fmt.Errorf("failed to sync repository: %w", err)
			}
			// The repository may not exist yet, so the import is previewed only after syncing.
			if dryRun {
				fmt.Println()
				fmt.Println("Dotfiles will be imported after the repository is synced.")
				return nil
			}
			return importDotfiles(cfg, false)
		}
		return previewAndRun(cmd, importForce, run)
	}

	return previewAndRun(cmd, importForce, func(dryRun bool) error {
		return importDotfiles(cfg, dryRun)
	})
}

func importDotfiles(cfg *config.Config, dryRun bool) error {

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
		DryRun:   dryRun,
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
		Verbose:   importVerbose,
		Timestamp: importBackupTS,
		Continue:  importContinue,
	}

	return previewAndRun(cmd, importForce, func(dryRun bool) error {
		opts.DryRun = dryRun
		return dotfiles.Backup(cfg, opts)
	})
}
