package agenthistory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Rewrite replaces an Old path prefix with New during import.
type Rewrite struct {
	Old string
	New string
}

// ParseRewrite parses "old=new".
func ParseRewrite(s string) (Rewrite, error) {
	old, new, ok := strings.Cut(s, "=")
	if !ok || old == "" {
		return Rewrite{}, fmt.Errorf("invalid rewrite %q (want <old>=<new>)", s)
	}
	return Rewrite{Old: old, New: new}, nil
}

// isPathNameChar reports whether c can continue a path component,
// i.e. whether a match ending before c would split a name in two.
func isPathNameChar(c byte) bool {
	return c == '.' || c == '_' || c == '-' ||
		('0' <= c && c <= '9') || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// rewriteContent replaces each Old path with New where the match ends at a
// path boundary, so "/Users/me" does not rewrite "/Users/meme".
func rewriteContent(s string, rewrites []Rewrite) string {
	for _, r := range rewrites {
		var b strings.Builder
		rest := s
		for {
			i := strings.Index(rest, r.Old)
			if i < 0 {
				b.WriteString(rest)
				break
			}
			end := i + len(r.Old)
			b.WriteString(rest[:i])
			if end < len(rest) && isPathNameChar(rest[end]) {
				b.WriteString(r.Old)
			} else {
				b.WriteString(r.New)
			}
			rest = rest[end:]
		}
		s = b.String()
	}
	return s
}

// encodeProjectPath converts an absolute path to the directory name form used
// under ~/.claude/projects (every non-alphanumeric character becomes '-').
func encodeProjectPath(p string) string {
	b := []byte(p)
	for i, c := range b {
		if !(('0' <= c && c <= '9') || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')) {
			b[i] = '-'
		}
	}
	return string(b)
}

// rewriteDirName rewrites an encoded project directory name whose prefix
// matches an encoded Old path at a component boundary.
func rewriteDirName(name string, rewrites []Rewrite) string {
	for _, r := range rewrites {
		old := encodeProjectPath(r.Old)
		if name == old || strings.HasPrefix(name, old+"-") {
			return encodeProjectPath(r.New) + name[len(old):]
		}
	}
	return name
}

// rewriteRelPath rewrites the top-level directory of a session path.
func rewriteRelPath(rel string, rewrites []Rewrite) string {
	if len(rewrites) == 0 {
		return rel
	}
	first, rest, found := strings.Cut(rel, string(filepath.Separator))
	if !found {
		return rel
	}
	return filepath.Join(rewriteDirName(first, rewrites), rest)
}

// copyFileRewriting copies src to dst, rewriting paths in its content.
func copyFileRewriting(src, dst string, rewrites []Rewrite) error {
	if len(rewrites) == 0 {
		return copyFile(src, dst)
	}
	content, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	return os.WriteFile(dst, []byte(rewriteContent(string(content), rewrites)), 0o600)
}
