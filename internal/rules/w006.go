package rules

import (
	"fmt"
	"path"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// W006: 標準配置外の SKILL.md（探索ルート直下、または 2 階層以上の深さ）。SKILL として扱わない（requirements.md 7 章）。
func init() {
	register(Rule{ID: "W006", Severity: index.SeverityWarn, Check: checkW006})
}

func checkW006(idx *index.Index, _ Options) []Finding {
	fs := make([]Finding, 0, len(idx.Misplaced))
	for _, file := range idx.Misplaced {
		fs = append(fs, Finding{
			Message:  fmt.Sprintf("標準配置外の %[1]s のため SKILL として扱いません（%[2]s/<name>/%[1]s に置いてください）", path.Base(file), idx.Root),
			Location: &index.Location{File: file},
		})
	}
	return fs
}
