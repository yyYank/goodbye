// Package agenthistory exports and imports AI coding agent histories
// (Claude Code and Codex) stored as JSONL files.
package agenthistory

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Agent describes where an agent keeps its history files.
type Agent struct {
	// Name is the subdirectory name used inside the export directory.
	Name string
	// DefaultSource is the agent's home directory relative to the user's home.
	DefaultSource string
	// HistoryFile is the prompt history file name.
	HistoryFile string
	// SessionDir is the directory holding conversation JSONL files.
	SessionDir string
}

var (
	Claude = Agent{Name: "claude", DefaultSource: ".claude", HistoryFile: "history.jsonl", SessionDir: "projects"}
	Codex  = Agent{Name: "codex", DefaultSource: ".codex", HistoryFile: "history.jsonl", SessionDir: "sessions"}
)

// expandHome expands a leading "~" to the user's home directory.
func expandHome(path string) (string, error) {
	if !strings.HasPrefix(path, "~") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, path[1:]), nil
}

// resolveSource returns the agent's source directory, defaulting to ~/<DefaultSource>.
func resolveSource(agent Agent, source string) (string, error) {
	if source == "" {
		source = filepath.Join("~", agent.DefaultSource)
	}
	return expandHome(source)
}

// listSessionFiles returns JSONL file paths under root, relative to root.
// A missing root yields no files.
func listSessionFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && path == root {
				return filepath.SkipDir
			}
			return err
		}
		if d.IsDir() || !d.Type().IsRegular() || filepath.Ext(path) != ".jsonl" {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, rel)
		return nil
	})
	return files, err
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// copyFile copies src to dst with owner-only permissions, creating parent directories.
func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
