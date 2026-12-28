package rules

import (
	"fmt"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// E007: 本文のリンク先ファイルが存在しない（大文字小文字の違いも不一致とする）（requirements.md 7 章、design.md 3 章）。
// 存在を確かめるのは探索ルートの中を指すリンクだけで、外部 URL・アンカー・探索ルートの外・絶対パスは対象外。
func init() {
	register(Rule{ID: "E007", Severity: index.SeverityError, Check: checkE007})
}

func checkE007(idx *index.Index, _ Options) []Finding {
	var fs []Finding
	for _, r := range idx.References {
		t := r.Target
		if !t.Class.Checked() || t.Exists || t.Err != nil {
			continue // 読めなかったものは E008 で報告する
		}
		msg := fmt.Sprintf("リンク先のファイルがありません（%s）", r.Dest)
		if t.CaseMismatch != "" {
			msg = fmt.Sprintf("リンク先のファイルがありません（%s。大文字小文字が実ファイル名 %s と一致しません）", r.Dest, t.CaseMismatch)
		}
		fs = append(fs, Finding{SkillID: r.SkillID, Message: msg, Location: at(r.File, r.Pos)})
	}
	return fs
}
