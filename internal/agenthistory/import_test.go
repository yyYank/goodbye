package agenthistory

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// エクスポート済みのhistoryとセッションjsonlがインポート先へコピーされること
func TestImport_CopiesIntoTarget(t *testing.T) {
	exp := t.TempDir()
	target := t.TempDir()
	writeFile(t, filepath.Join(exp, "claude", "history.jsonl"), "{\"a\":1}\n")
	writeFile(t, filepath.Join(exp, "claude", "projects", "-Users-me-repo", "s1.jsonl"), "{\"s\":1}\n")

	if err := Import(Claude, ImportOptions{Dir: exp, Target: target, Out: &bytes.Buffer{}}); err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if got := readFile(t, filepath.Join(target, "history.jsonl")); got != "{\"a\":1}\n" {
		t.Errorf("history = %q", got)
	}
	if got := readFile(t, filepath.Join(target, "projects", "-Users-me-repo", "s1.jsonl")); got != "{\"s\":1}\n" {
		t.Errorf("session = %q", got)
	}
}

// 既に存在するセッションファイルは上書きせずスキップすること
func TestImport_SkipsExistingSession(t *testing.T) {
	exp := t.TempDir()
	target := t.TempDir()
	writeFile(t, filepath.Join(exp, "codex", "sessions", "r.jsonl"), "new\n")
	writeFile(t, filepath.Join(target, "sessions", "r.jsonl"), "old\n")

	if err := Import(Codex, ImportOptions{Dir: exp, Target: target, Out: &bytes.Buffer{}}); err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if got := readFile(t, filepath.Join(target, "sessions", "r.jsonl")); got != "old\n" {
		t.Errorf("existing session was overwritten: %q", got)
	}
}

// history.jsonlは既存行と重複しない行だけを末尾に追記すること
func TestImport_MergesHistoryWithoutDuplicates(t *testing.T) {
	exp := t.TempDir()
	target := t.TempDir()
	writeFile(t, filepath.Join(exp, "claude", "history.jsonl"), "{\"a\":1}\n{\"b\":2}\n")
	// 既存ファイルが改行で終わっていなくても行が連結されないこと
	writeFile(t, filepath.Join(target, "history.jsonl"), "{\"a\":1}\n{\"z\":0}")

	if err := Import(Claude, ImportOptions{Dir: exp, Target: target, Out: &bytes.Buffer{}}); err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	want := "{\"a\":1}\n{\"z\":0}\n{\"b\":2}\n"
	if got := readFile(t, filepath.Join(target, "history.jsonl")); got != want {
		t.Errorf("history = %q, want %q", got, want)
	}
}

// インポート元の中の重複行は落とさず、空のインポート先には元と同じ内容になること
func TestImport_KeepsDuplicatesWithinSource(t *testing.T) {
	exp := t.TempDir()
	target := t.TempDir()
	content := "{\"a\":1}\n{\"a\":1}\n{\"b\":2}\n"
	writeFile(t, filepath.Join(exp, "claude", "history.jsonl"), content)

	if err := Import(Claude, ImportOptions{Dir: exp, Target: target, Out: &bytes.Buffer{}}); err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if got := readFile(t, filepath.Join(target, "history.jsonl")); got != content {
		t.Errorf("history = %q, want %q", got, content)
	}
}

// dry-runではインポート先を一切変更しないこと
func TestImport_DryRunWritesNothing(t *testing.T) {
	exp := t.TempDir()
	target := filepath.Join(t.TempDir(), "home")
	writeFile(t, filepath.Join(exp, "claude", "history.jsonl"), "{}\n")
	writeFile(t, filepath.Join(exp, "claude", "projects", "p", "s.jsonl"), "{}\n")

	if err := Import(Claude, ImportOptions{Dir: exp, Target: target, DryRun: true, Out: &bytes.Buffer{}}); err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Errorf("dry-run should not create target, stat err = %v", err)
	}
}

// エクスポートデータ(<dir>/<agent>)が無い場合はエラーにすること
func TestImport_MissingExportIsError(t *testing.T) {
	if err := Import(Claude, ImportOptions{Dir: t.TempDir(), Target: t.TempDir(), Out: &bytes.Buffer{}}); err == nil {
		t.Fatal("Import() error = nil, want error")
	}
}
