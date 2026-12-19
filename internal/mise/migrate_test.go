package mise

import (
	"errors"
	"testing"

	"github.com/yyYank/goodbye/internal/config"
)

// 移行候補が0件なら ErrNoCandidates を返すこと（呼び出し側が確認を省略できるように）
func TestMigrateReturnsErrNoCandidates(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Brew.Export.FormulaCmd = "true"
	cfg.Mise.Commands.RegistryCmd = "true"

	for _, dryRun := range []bool{true, false} {
		if err := Migrate(cfg, MigrateOptions{DryRun: dryRun}); !errors.Is(err, ErrNoCandidates) {
			t.Errorf("Migrate(dryRun=%v) error = %v, want ErrNoCandidates", dryRun, err)
		}
	}
}
