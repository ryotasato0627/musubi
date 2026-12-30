package rules

import (
	"fmt"
	"strings"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// I002: どこからも参照されない references/ のファイル（requirements.md 7 章）。位置はそのファイル全体にする。
func init() {
	register(Rule{ID: "I002", Severity: index.SeverityInfo, Check: checkI002})
}

func checkI002(in Input) []Finding {
	var fs []Finding
	for _, f := range in.Analysis.References.Unreferenced {
		fs = append(fs, Finding{
			SkillID:  f.SkillID,
			Message:  fmt.Sprintf("%s はどこからも参照されていません（リンクするか、不要なら削除してください）", strings.TrimPrefix(f.File, f.SkillID+"/")),
			Location: &index.Location{File: f.File},
		})
	}
	return fs
}
