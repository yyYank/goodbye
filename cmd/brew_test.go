package cmd

import "testing"

// brew コマンドは --apply を持たず、確認を飛ばす -f/--force を持つこと
func TestBrewCommandHasForceInsteadOfApply(t *testing.T) {
	if brewCmd.Flags().Lookup("apply") != nil {
		t.Error("--apply should be removed")
	}
	f := brewCmd.Flags().Lookup("force")
	if f == nil || f.Shorthand != "f" {
		t.Fatalf("--force/-f missing: %+v", f)
	}
}
