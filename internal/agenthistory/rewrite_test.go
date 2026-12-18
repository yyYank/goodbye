package agenthistory

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// "旧=新" 形式を解析できること
func TestParseRewrite(t *testing.T) {
	r, err := ParseRewrite("/Users/old=/Users/new")
	if err != nil {
		t.Fatalf("ParseRewrite() error = %v", err)
	}
	if r.Old != "/Users/old" || r.New != "/Users/new" {
		t.Errorf("ParseRewrite() = %+v", r)
	}
}

// "=" が無い、または旧パスが空の指定はエラーにすること
func TestParseRewrite_Invalid(t *testing.T) {
	for _, s := range []string{"/Users/old", "=/Users/new", ""} {
		if _, err := ParseRewrite(s); err == nil {
			t.Errorf("ParseRewrite(%q) error = nil, want error", s)
		}
	}
}

// --rewrite指定時、セッションとhistoryのjsonl内のパス、projectsのディレクトリ名が置き換わること
func TestImport_RewritesPathsAndDirNames(t *testing.T) {
	exp := t.TempDir()
	target := t.TempDir()
	writeFile(t, filepath.Join(exp, "claude", "history.jsonl"), "{\"project\":\"/Users/old_me/repo\"}\n")
	writeFile(t, filepath.Join(exp, "claude", "projects", "-Users-old-me-repo", "s1.jsonl"), "{\"cwd\":\"/Users/old_me/repo\"}\n")

	opts := ImportOptions{
		Dir:      exp,
		Target:   target,
		Rewrites: []Rewrite{{Old: "/Users/old_me", New: "/Users/new.me"}},
		Out:      &bytes.Buffer{},
	}
	if err := Import(Claude, opts); err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if got := readFile(t, filepath.Join(target, "history.jsonl")); got != "{\"project\":\"/Users/new.me/repo\"}\n" {
		t.Errorf("history = %q", got)
	}
	if got := readFile(t, filepath.Join(target, "projects", "-Users-new-me-repo", "s1.jsonl")); got != "{\"cwd\":\"/Users/new.me/repo\"}\n" {
		t.Errorf("session = %q", got)
	}
	if _, err := os.Stat(filepath.Join(target, "projects", "-Users-old-me-repo")); !os.IsNotExist(err) {
		t.Errorf("old dir name should not exist, stat err = %v", err)
	}
}

// 旧パスと前方一致するだけの別パス（/Users/meme）は置き換えないこと
func TestRewriteContent_RespectsPathBoundary(t *testing.T) {
	rs := []Rewrite{{Old: "/Users/me", New: "/home/me"}}
	in := `{"a":"/Users/me","b":"/Users/me/x","c":"/Users/meme/x"}`
	want := `{"a":"/home/me","b":"/home/me/x","c":"/Users/meme/x"}`
	if got := rewriteContent(in, rs); got != want {
		t.Errorf("rewriteContent() = %q, want %q", got, want)
	}
}

// ディレクトリ名は旧パスのエンコード形と境界まで一致する場合だけ置き換えること
func TestRewriteDirName(t *testing.T) {
	rs := []Rewrite{{Old: "/Users/me", New: "/home/me"}}
	tests := map[string]string{
		"-Users-me":        "-home-me",
		"-Users-me-repo":   "-home-me-repo",
		"-Users-meme-repo": "-Users-meme-repo",
		"-Other-me":        "-Other-me",
	}
	for in, want := range tests {
		if got := rewriteDirName(in, rs); got != want {
			t.Errorf("rewriteDirName(%q) = %q, want %q", in, got, want)
		}
	}
}
