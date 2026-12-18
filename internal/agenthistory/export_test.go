package agenthistory

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

// historyとprojects配下のjsonlが、ディレクトリ構造を保ったままエクスポートされること
func TestExport_CopiesHistoryAndSessionJSONL(t *testing.T) {
	src := t.TempDir()
	out := t.TempDir()
	writeFile(t, filepath.Join(src, "history.jsonl"), "{\"a\":1}\n")
	writeFile(t, filepath.Join(src, "projects", "-Users-me-repo", "s1.jsonl"), "{\"s\":1}\n")
	writeFile(t, filepath.Join(src, "projects", "-Users-me-repo", "s1", "subagents", "x.jsonl"), "{\"x\":1}\n")

	err := Export(Claude, ExportOptions{Source: src, Dir: out, Out: &bytes.Buffer{}})
	if err != nil {
		t.Fatalf("Export() error = %v", err)
	}

	if got := readFile(t, filepath.Join(out, "claude", "history.jsonl")); got != "{\"a\":1}\n" {
		t.Errorf("history = %q", got)
	}
	if got := readFile(t, filepath.Join(out, "claude", "projects", "-Users-me-repo", "s1.jsonl")); got != "{\"s\":1}\n" {
		t.Errorf("session = %q", got)
	}
	if got := readFile(t, filepath.Join(out, "claude", "projects", "-Users-me-repo", "s1", "subagents", "x.jsonl")); got != "{\"x\":1}\n" {
		t.Errorf("subagent = %q", got)
	}
}

// codexはsessions配下がエクスポート対象になること
func TestExport_CodexUsesSessionsDir(t *testing.T) {
	src := t.TempDir()
	out := t.TempDir()
	writeFile(t, filepath.Join(src, "sessions", "2026", "03", "03", "rollout.jsonl"), "{}\n")

	if err := Export(Codex, ExportOptions{Source: src, Dir: out, Out: &bytes.Buffer{}}); err != nil {
		t.Fatalf("Export() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(out, "codex", "sessions", "2026", "03", "03", "rollout.jsonl")); err != nil {
		t.Errorf("codex session not exported: %v", err)
	}
}

// jsonl以外のファイル（memoryの.mdなど）はエクスポートしないこと
func TestExport_SkipsNonJSONL(t *testing.T) {
	src := t.TempDir()
	out := t.TempDir()
	writeFile(t, filepath.Join(src, "projects", "p", "memory", "MEMORY.md"), "secret")

	if err := Export(Claude, ExportOptions{Source: src, Dir: out, Out: &bytes.Buffer{}}); err != nil {
		t.Fatalf("Export() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(out, "claude", "projects", "p", "memory", "MEMORY.md")); !os.IsNotExist(err) {
		t.Errorf("non-jsonl file should not be exported, stat err = %v", err)
	}
}

// dry-runでは出力先に何も作らないこと
func TestExport_DryRunWritesNothing(t *testing.T) {
	src := t.TempDir()
	out := filepath.Join(t.TempDir(), "export")
	writeFile(t, filepath.Join(src, "history.jsonl"), "{}\n")

	if err := Export(Claude, ExportOptions{Source: src, Dir: out, DryRun: true, Out: &bytes.Buffer{}}); err != nil {
		t.Fatalf("Export() error = %v", err)
	}

	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("dry-run should not create output dir, stat err = %v", err)
	}
}

// 元のhistory.jsonlやprojectsが無くてもエラーにしないこと
func TestExport_MissingSourceIsNotError(t *testing.T) {
	src := t.TempDir()
	out := t.TempDir()

	if err := Export(Claude, ExportOptions{Source: src, Dir: out, Out: &bytes.Buffer{}}); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
}
