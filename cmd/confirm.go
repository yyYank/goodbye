package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

// errNothingToDo is returned by a run function when there is nothing to change,
// so previewAndRun ends successfully without asking.
var errNothingToDo = errors.New("nothing to do")

// confirm asks a [y/N] question. Only y/yes approves; anything else,
// including EOF when stdin is not a terminal, cancels.
func confirm(r *bufio.Reader, out io.Writer, prompt string) (bool, error) {
	fmt.Fprintf(out, "%s [y/N]: ", prompt)
	answer, err := r.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("read confirmation: %w", err)
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true, nil
	}
	if errors.Is(err, io.EOF) {
		fmt.Fprintln(out)
	}
	return false, nil
}

// previewAndRun shows a dry-run, asks for confirmation, then runs for real.
// With force it skips both the dry-run and the confirmation.
func previewAndRun(cmd *cobra.Command, force bool, run func(dryRun bool) error) error {
	if force {
		if err := run(false); !errors.Is(err, errNothingToDo) {
			return err
		}
		return nil
	}
	if err := run(true); err != nil {
		if errors.Is(err, errNothingToDo) {
			return nil
		}
		return err
	}
	out := cmd.OutOrStdout()
	ok, err := confirm(bufio.NewReader(cmd.InOrStdin()), out, "\nProceed?")
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(out, "Cancelled.")
		return nil
	}
	return run(false)
}

// addForceFlag registers -f/--force, which skips the confirmation prompt.
func addForceFlag(c *cobra.Command, p *bool) {
	c.Flags().BoolVarP(p, "force", "f", false, "Skip the dry-run preview and confirmation prompt")
}
