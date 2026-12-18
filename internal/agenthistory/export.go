package agenthistory

import (
	"fmt"
	"io"
	"path/filepath"
)

// ExportOptions controls Export.
type ExportOptions struct {
	// Source is the agent's home directory. Empty means ~/.claude or ~/.codex.
	Source string
	// Dir is the export root. Files go to <Dir>/<agent name>/.
	Dir    string
	DryRun bool
	Out    io.Writer
}

// Export copies the agent's history.jsonl and session JSONL files into
// <Dir>/<agent name>/, keeping their relative paths.
func Export(agent Agent, opts ExportOptions) error {
	src, err := resolveSource(agent, opts.Source)
	if err != nil {
		return err
	}
	dir := opts.Dir
	if dir == "" {
		dir = "."
	}
	if dir, err = expandHome(dir); err != nil {
		return err
	}
	dst := filepath.Join(dir, agent.Name)

	var copies [][2]string
	if historySrc := filepath.Join(src, agent.HistoryFile); fileExists(historySrc) {
		copies = append(copies, [2]string{historySrc, filepath.Join(dst, agent.HistoryFile)})
	}
	sessions, err := listSessionFiles(filepath.Join(src, agent.SessionDir))
	if err != nil {
		return fmt.Errorf("failed to list %s sessions: %w", agent.Name, err)
	}
	for _, rel := range sessions {
		copies = append(copies, [2]string{
			filepath.Join(src, agent.SessionDir, rel),
			filepath.Join(dst, agent.SessionDir, rel),
		})
	}

	if opts.DryRun {
		fmt.Fprintf(opts.Out, "[dry-run] Would export %s history from %s to %s\n", agent.Name, src, dst)
		fmt.Fprintf(opts.Out, "[dry-run] %d files (%s, %d session files)\n", len(copies), agent.HistoryFile, len(sessions))
		return nil
	}

	for _, c := range copies {
		if err := copyFile(c[0], c[1]); err != nil {
			return fmt.Errorf("failed to copy %s: %w", c[0], err)
		}
	}
	fmt.Fprintf(opts.Out, "Exported %d %s files to %s\n", len(copies), agent.Name, dst)
	return nil
}
