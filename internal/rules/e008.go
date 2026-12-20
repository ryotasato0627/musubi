package rules

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/scanner"
)

// E008: 探索エラー（読み取り権限が無い、リンク切れのシンボリックリンクなど）。探索は続行する（requirements.md 7 章、design.md 2 章）。
func init() {
	register(Rule{ID: "E008", Severity: index.SeverityError, Check: checkE008})
}

func checkE008(idx *index.Index, _ Options) []Finding {
	fs := make([]Finding, 0, len(idx.ScanErrors))
	for _, e := range idx.ScanErrors {
		fs = append(fs, Finding{
			Message:  e008Message(e),
			Location: &index.Location{File: e.File},
		})
	}
	return fs
}

func e008Message(e index.ScanError) string {
	switch e.Kind {
	case scanner.ErrBrokenLink:
		return "シンボリックリンクのリンク先がありません"
	case scanner.ErrNotDirectory:
		return "探索ルートがディレクトリではありません"
	default:
		return fmt.Sprintf("読み込めません（%s）", reason(e.Err))
	}
}

// reason はエラーの理由だけを返す。パスは位置に出すので、PathError の Op と Path は除く。
func reason(err error) string {
	if err == nil {
		return "不明なエラー"
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err.Error()
	}
	return err.Error()
}
