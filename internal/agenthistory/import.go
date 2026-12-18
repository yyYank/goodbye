package agenthistory

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ImportOptions controls Import.
type ImportOptions struct {
	// Dir is the export root that contains <agent name>/.
	Dir string
	// Target is the agent's home directory. Empty means ~/.claude or ~/.codex.
	Target string
	// Rewrites replace old paths with new ones in file contents and
	// project directory names. Empty means import as-is.
	Rewrites []Rewrite
	DryRun   bool
	Out      io.Writer
}

// Import copies exported history into the agent's home directory.
// Session files that already exist are skipped; history.jsonl is merged by
// appending only lines that are not already present.
func Import(agent Agent, opts ImportOptions) error {
	target, err := resolveSource(agent, opts.Target)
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
	src := filepath.Join(dir, agent.Name)
	if info, err := os.Stat(src); err != nil || !info.IsDir() {
		return fmt.Errorf("export data not found: %s", src)
	}

	sessions, err := listSessionFiles(filepath.Join(src, agent.SessionDir))
	if err != nil {
		return fmt.Errorf("failed to list exported %s sessions: %w", agent.Name, err)
	}
	var toCopy, skipped [][2]string // {exported rel, target rel}
	for _, rel := range sessions {
		dstRel := rewriteRelPath(rel, opts.Rewrites)
		if fileExists(filepath.Join(target, agent.SessionDir, dstRel)) {
			skipped = append(skipped, [2]string{rel, dstRel})
		} else {
			toCopy = append(toCopy, [2]string{rel, dstRel})
		}
	}

	historySrc := filepath.Join(src, agent.HistoryFile)
	historyDst := filepath.Join(target, agent.HistoryFile)
	var newLines []string
	if fileExists(historySrc) {
		if newLines, err = newHistoryLines(historySrc, historyDst, opts.Rewrites); err != nil {
			return err
		}
	}

	if opts.DryRun {
		fmt.Fprintf(opts.Out, "[dry-run] Would import %s history from %s to %s\n", agent.Name, src, target)
		fmt.Fprintf(opts.Out, "[dry-run] %s: %d new lines\n", agent.HistoryFile, len(newLines))
		fmt.Fprintf(opts.Out, "[dry-run] sessions: %d to copy, %d skipped (already exist)\n", len(toCopy), len(skipped))
		return nil
	}

	for _, c := range toCopy {
		if err := copyFileRewriting(filepath.Join(src, agent.SessionDir, c[0]), filepath.Join(target, agent.SessionDir, c[1]), opts.Rewrites); err != nil {
			return fmt.Errorf("failed to copy %s: %w", c[0], err)
		}
	}
	if len(newLines) > 0 {
		if err := appendLines(historyDst, newLines); err != nil {
			return fmt.Errorf("failed to update %s: %w", historyDst, err)
		}
	}
	fmt.Fprintf(opts.Out, "Imported %s: %d history lines, %d sessions (%d skipped)\n",
		agent.Name, len(newLines), len(toCopy), len(skipped))
	return nil
}

// splitLines splits content into non-empty lines.
func splitLines(content string) []string {
	var lines []string
	for _, l := range strings.Split(content, "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

// newHistoryLines returns lines in src (after rewrites) that do not exist in dst, in src order.
// Duplicates within src are kept so that importing into an empty target
// reproduces the exported file.
func newHistoryLines(src, dst string, rewrites []Rewrite) ([]string, error) {
	srcContent, err := os.ReadFile(src)
	if err != nil {
		return nil, err
	}
	existing := map[string]bool{}
	if dstContent, err := os.ReadFile(dst); err == nil {
		for _, l := range splitLines(string(dstContent)) {
			existing[l] = true
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	var lines []string
	for _, l := range splitLines(rewriteContent(string(srcContent), rewrites)) {
		if !existing[l] {
			lines = append(lines, l)
		}
	}
	return lines, nil
}

// appendLines appends lines to path, adding a newline first if the file
// does not already end with one.
func appendLines(path string, lines []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	prefix := ""
	if content, err := os.ReadFile(path); err == nil && len(content) > 0 && content[len(content)-1] != '\n' {
		prefix = "\n"
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(prefix + strings.Join(lines, "\n") + "\n"); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
