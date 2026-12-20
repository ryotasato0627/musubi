package rules

import (
	"fmt"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// W007: SKILL へのシンボリックリンクがリポジトリ外を指している（[symlinks].allowed_targets に書いたリンク先は除く）
// （requirements.md 7 章、design.md 2 章）。
func init() {
	register(Rule{ID: "W007", Severity: index.SeverityWarn, Check: checkW007})
}

func checkW007(idx *index.Index, _ Options) []Finding {
	skills := make(map[string]bool, len(idx.Skills))
	for _, s := range idx.Skills {
		skills[s.ID] = true
	}
	fs := []Finding{}
	for _, l := range idx.Links {
		if !l.OutsideRepo || l.Allowed {
			continue
		}
		f := Finding{
			Message:  fmt.Sprintf("SKILL へのシンボリックリンクがリポジトリ外の %s を指しています（意図したリンク先なら [symlinks].allowed_targets に追加してください）", l.Target),
			Location: &index.Location{File: l.Path},
		}
		if skills[l.Path] { // 二重検出で除いたリンクは SKILL に属さない
			f.SkillID = l.Path
		}
		fs = append(fs, f)
	}
	return fs
}
