package cmd

import (
	"bufio"
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// y / yes（大文字小文字を問わない）だけを承認とし、それ以外・空入力・EOFは中止とすること
func TestConfirm(t *testing.T) {
	tests := map[string]bool{
		"y\n":   true,
		"YES\n": true,
		"n\n":   false,
		"\n":    false,
		"":      false, // EOF（標準入力が端末でない場合など）
		"yy\n":  false,
	}
	for in, want := range tests {
		got, err := confirm(bufio.NewReader(strings.NewReader(in)), &bytes.Buffer{}, "Proceed?")
		if err != nil {
			t.Fatalf("confirm(%q) error = %v", in, err)
		}
		if got != want {
			t.Errorf("confirm(%q) = %v, want %v", in, got, want)
		}
	}
}

func newConfirmTestCmd(input string) (*cobra.Command, *bytes.Buffer) {
	c := &cobra.Command{}
	out := &bytes.Buffer{}
	c.SetIn(strings.NewReader(input))
	c.SetOut(out)
	return c, out
}

// 承認した場合は dry-run → 本実行 の順に呼ばれること
func TestPreviewAndRun_Confirmed(t *testing.T) {
	c, _ := newConfirmTestCmd("y\n")
	var calls []bool
	err := previewAndRun(c, false, func(dryRun bool) error { calls = append(calls, dryRun); return nil })
	if err != nil {
		t.Fatalf("previewAndRun() error = %v", err)
	}
	if want := []bool{true, false}; !reflect.DeepEqual(calls, want) {
		t.Errorf("calls = %v, want %v", calls, want)
	}
}

// 拒否した場合は dry-run だけで終わり、中止したことを表示すること
func TestPreviewAndRun_Cancelled(t *testing.T) {
	c, out := newConfirmTestCmd("n\n")
	var calls []bool
	if err := previewAndRun(c, false, func(dryRun bool) error { calls = append(calls, dryRun); return nil }); err != nil {
		t.Fatalf("previewAndRun() error = %v", err)
	}
	if want := []bool{true}; !reflect.DeepEqual(calls, want) {
		t.Errorf("calls = %v, want %v", calls, want)
	}
	if !strings.Contains(out.String(), "Cancelled") {
		t.Errorf("output = %q, want Cancelled", out.String())
	}
}

// -f 指定時は確認も dry-run も行わず、本実行だけを1回行うこと
func TestPreviewAndRun_Force(t *testing.T) {
	c, out := newConfirmTestCmd("")
	var calls []bool
	if err := previewAndRun(c, true, func(dryRun bool) error { calls = append(calls, dryRun); return nil }); err != nil {
		t.Fatalf("previewAndRun() error = %v", err)
	}
	if want := []bool{false}; !reflect.DeepEqual(calls, want) {
		t.Errorf("calls = %v, want %v", calls, want)
	}
	if strings.Contains(out.String(), "[y/N]") {
		t.Errorf("force should not prompt, output = %q", out.String())
	}
}

// dry-run がエラーなら確認せずにそのエラーを返すこと
func TestPreviewAndRun_PreviewError(t *testing.T) {
	c, out := newConfirmTestCmd("y\n")
	want := errors.New("boom")
	var calls []bool
	err := previewAndRun(c, false, func(dryRun bool) error { calls = append(calls, dryRun); return want })
	if !errors.Is(err, want) {
		t.Fatalf("previewAndRun() error = %v, want %v", err, want)
	}
	if len(calls) != 1 || strings.Contains(out.String(), "[y/N]") {
		t.Errorf("should stop after preview: calls = %v, output = %q", calls, out.String())
	}
}

// dry-run が「やることなし」を返したら確認を出さず、本実行もせずに正常終了すること
func TestPreviewAndRun_NothingToDo(t *testing.T) {
	c, out := newConfirmTestCmd("y\n")
	var calls []bool
	err := previewAndRun(c, false, func(dryRun bool) error { calls = append(calls, dryRun); return errNothingToDo })
	if err != nil {
		t.Fatalf("previewAndRun() error = %v", err)
	}
	if len(calls) != 1 || strings.Contains(out.String(), "[y/N]") {
		t.Errorf("should not prompt: calls = %v, output = %q", calls, out.String())
	}
}

// -f 指定時に「やることなし」が返ってもエラーにしないこと
func TestPreviewAndRun_ForceNothingToDo(t *testing.T) {
	c, _ := newConfirmTestCmd("")
	if err := previewAndRun(c, true, func(bool) error { return errNothingToDo }); err != nil {
		t.Fatalf("previewAndRun() error = %v", err)
	}
}
