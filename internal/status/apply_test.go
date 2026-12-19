package status

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yyYank/goodbye/internal/config"
)

// Force指定時は入力を待たずに修正を適用すること
func TestApplyFixesForceAppliesWithoutPrompt(t *testing.T) {
	file := filepath.Join(t.TempDir(), ".zshrc")
	if err := os.WriteFile(file, []byte("export OLD=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result := &Result{PathIssues: []Issue{{Type: "path", File: file, Line: 1, Current: "export OLD=1", Suggestion: "export NEW=1"}}}

	if err := ApplyFixes(config.DefaultConfig(), result, Options{Force: true}); err != nil {
		t.Fatalf("ApplyFixes() error = %v", err)
	}

	got, _ := os.ReadFile(file)
	if string(got) != "export NEW=1\n" {
		t.Errorf("file = %q", got)
	}
}
