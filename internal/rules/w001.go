package rules

import (
	"fmt"
	"path"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// W001: SKILL.md が 500 行超（requirements.md 3・7 章）。行数は frontmatter を含むファイル全体で数え、
// 位置はファイル全体にする（ADR-0012）。
func init() {
	register(Rule{ID: "W001", Severity: index.SeverityWarn, Check: checkW001})
}

// maxSkillFileLines は SKILL ファイルの推奨の最大行数。
const maxSkillFileLines = 500

func checkW001(idx *index.Index, _ Options) []Finding {
	var fs []Finding
	for _, fm := range idx.Frontmatters {
		if fm.Lines <= maxSkillFileLines {
			continue
		}
		fs = append(fs, Finding{
			SkillID:  fm.SkillID,
			Message:  fmt.Sprintf("%s が %d 行を超えています（%d 行）", path.Base(fm.File), maxSkillFileLines, fm.Lines),
			Location: &index.Location{File: fm.File},
		})
	}
	return fs
}
