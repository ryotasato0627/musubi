package rules

import (
	"fmt"

	"github.com/ryotasato0627/musubi/internal/analyzers"
	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/resolver"
)

// W004: SKILL の境界を越えるファイル参照（他 SKILL・どの SKILL でもないリポジトリ内のパス・リポジトリ外・絶対パス）
// （requirements.md 7 章、design.md 3 章）。リンク先の存在は問わない。
func init() {
	register(Rule{ID: "W004", Severity: index.SeverityWarn, Check: checkW004})
}

func checkW004(idx *index.Index, _ Options) []Finding {
	var fs []Finding
	for _, c := range analyzers.References(idx).Crossings {
		fs = append(fs, Finding{SkillID: c.SkillID, Message: w004Message(c), Location: at(c.File, c.Pos)})
	}
	return fs
}

// w004Message は参照先の分類に応じて、何を直せばよいかを添える。
func w004Message(c analyzers.Crossing) string {
	var hint string
	switch c.Target.Class {
	case resolver.ClassOtherSkill:
		hint = fmt.Sprintf("他の SKILL %s のファイルです。頼るなら deps.requires で宣言してください", c.ToName)
	case resolver.ClassOutsideRepo:
		hint = "リポジトリの外のファイルです"
	case resolver.ClassAbsolute:
		hint = "絶対パスです"
	default:
		hint = "どの SKILL にも属さないファイルです"
	}
	return fmt.Sprintf("%s を直接参照しています（%s）", c.Dest, hint)
}
