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
	DryRun bool
	Out    io.Writer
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
	var toCopy, skipped []string
	for _, rel := range sessions {
		if fileExists(filepath.Join(target, agent.SessionDir, rel)) {
			skipped = append(skipped, rel)
		} else {
			toCopy = append(toCopy, rel)
		}
	}

	historySrc := filepath.Join(src, agent.HistoryFile)
	historyDst := filepath.Join(target, agent.HistoryFile)
	var newLines []string
	if fileExists(historySrc) {
		if newLines, err = newHistoryLines(historySrc, historyDst); err != nil {
			return err
		}
	}

	if opts.DryRun {
		fmt.Fprintf(opts.Out, "[dry-run] Would import %s history from %s to %s\n", agent.Name, src, target)
		fmt.Fprintf(opts.Out, "[dry-run] %s: %d new lines\n", agent.HistoryFile, len(newLines))
		fmt.Fprintf(opts.Out, "[dry-run] sessions: %d to copy, %d skipped (already exist)\n", len(toCopy), len(skipped))
		return nil
	}

	for _, rel := range toCopy {
		if err := copyFile(filepath.Join(src, agent.SessionDir, rel), filepath.Join(target, agent.SessionDir, rel)); err != nil {
			return fmt.Errorf("failed to copy %s: %w", rel, err)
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

// newHistoryLines returns lines in src that do not exist in dst, in src order.
// Duplicates within src are kept so that importing into an empty target
// reproduces the exported file.
func newHistoryLines(src, dst string) ([]string, error) {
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
	for _, l := range splitLines(string(srcContent)) {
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
