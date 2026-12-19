package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yyYank/goodbye/internal/transfer"
)

func Test移行コマンドはdry_run後に確認し_fで確認を飛ばす(t *testing.T) {
	for _, direction := range []string{"import", "export"} {
		t.Run(direction, func(t *testing.T) {
			var calls []transfer.Options
			cmd := newToolTransferCommand("test", direction, func(opts transfer.Options) error { calls = append(calls, opts); return nil })
			var out bytes.Buffer
			cmd.SetOut(&out)

			// 確認で y を入力すると dry-run → 本実行 の順に呼ばれる
			cmd.SetIn(strings.NewReader("y\n"))
			if err := cmd.RunE(cmd, nil); err != nil {
				t.Fatal(err)
			}
			if len(calls) != 2 || !calls[0].DryRun || calls[1].DryRun || calls[0].Dir != "." || calls[0].Out != &out {
				t.Fatalf("%+v", calls)
			}

			// 確認を拒否（EOF）すると dry-run だけで終わる
			calls = nil
			cmd.SetIn(strings.NewReader(""))
			if err := cmd.RunE(cmd, nil); err != nil {
				t.Fatal(err)
			}
			if len(calls) != 1 || !calls[0].DryRun {
				t.Fatalf("%+v", calls)
			}

			// -f 指定時は確認せず本実行だけを行う
			calls = nil
			args := []string{"--dir", "/tmp/tools", "-f", "-v"}
			if direction == "import" {
				args = append(args, "--continue")
			}
			if err := cmd.ParseFlags(args); err != nil {
				t.Fatal(err)
			}
			if err := cmd.RunE(cmd, nil); err != nil {
				t.Fatal(err)
			}
			if len(calls) != 1 || calls[0].DryRun || !calls[0].Verbose || calls[0].Dir != "/tmp/tools" || calls[0].Continue != (direction == "import") {
				t.Fatalf("%+v", calls)
			}
			if cmd.Args(cmd, []string{"unexpected"}) == nil {
				t.Fatal("accepted extra argument")
			}
		})
	}
}

func Test全ツールのCLIから正しいインストール引数を渡す(t *testing.T) {
	for _, tc := range []struct {
		name, file, spec string
		args             []string
	}{
		{"pnpm", "pnpm-global.txt", "@scope/tool@1.2.3", []string{"add", "-g", "--", "@scope/tool@1.2.3"}},
		{"go", "go-tools.txt", "example.com/tool@v1.2.3", []string{"install", "example.com/tool@v1.2.3"}},
		{"cargo", "cargo-tools.txt", "ripgrep@14.1.1", []string{"install", "ripgrep", "--version", "=14.1.1"}},
		{"uv", "uv-tools.txt", "ruff==0.9.1", []string{"tool", "install", "--", "ruff==0.9.1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			log := filepath.Join(dir, "calls")
			t.Setenv("GOODBYE_TEST_CALLS", log)
			t.Setenv("PATH", dir)
			if err := os.WriteFile(filepath.Join(dir, tc.name), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$GOODBYE_TEST_CALLS\"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, tc.file), []byte(tc.spec+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			cmd, _, err := rootCmd.Find([]string{"import", tc.name})
			if err != nil || cmd.Name() != tc.name || cmd.Parent() != importCmd {
				t.Fatalf("command not registered: %v", err)
			}
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetIn(strings.NewReader("n\n"))
			if err := cmd.ParseFlags([]string{"--dir", dir}); err != nil {
				t.Fatal(err)
			}
			if err := cmd.RunE(cmd, nil); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(log); !os.IsNotExist(err) {
				t.Fatal("dry-run executed installer")
			}
			if err := cmd.ParseFlags([]string{"--force"}); err != nil {
				t.Fatal(err)
			}
			if err := cmd.RunE(cmd, nil); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			want := bytes.Join(func() [][]byte {
				var v [][]byte
				for _, arg := range tc.args {
					v = append(v, []byte(arg))
				}
				return v
			}(), []byte("\n"))
			if !reflect.DeepEqual(data, append(want, '\n')) {
				t.Fatalf("%q want %q", data, want)
			}
			exp, _, err := rootCmd.Find([]string{"export", tc.name})
			if err != nil || exp.Name() != tc.name || exp.Parent() != exportCmd {
				t.Fatalf("export not registered: %v", err)
			}
		})
	}
}
