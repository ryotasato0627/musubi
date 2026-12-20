package rules

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/parser"
)

// E006: description が空、または 1024 文字超（requirements.md 3・7 章）。
func init() {
	register(Rule{ID: "E006", Severity: index.SeverityError, Check: checkE006})
}

// maxDescriptionLen は description の最大文字数。
const maxDescriptionLen = 1024

func checkE006(idx *index.Index, _ Options) []Finding {
	var fs []Finding
	for _, fm := range idx.Frontmatters {
		if fm.Err != nil {
			continue // E001 で報告する
		}
		v := fm.Fields.Description
		msg := e006Message(v)
		if msg == "" {
			continue
		}
		p := frontmatterStart
		if v != nil {
			p = v.Pos
		}
		fs = append(fs, Finding{SkillID: fm.SkillID, Message: msg, Location: at(fm.File, p)})
	}
	return fs
}

// e006Message は description の違反を説明する。違反が無ければ空文字列。
// 空白だけのものも空とみなす。文字数は Unicode のコードポイントで数える。
func e006Message(v *parser.Value) string {
	switch {
	case v == nil:
		return "description がありません"
	case v.Kind == parser.KindNull:
		return "description が空です"
	case v.Kind != parser.KindString:
		return fmt.Sprintf("description が文字列ではありません（%s）", v.Text)
	case strings.TrimSpace(v.Text) == "":
		return "description が空です"
	}
	if n := utf8.RuneCountInString(v.Text); n > maxDescriptionLen {
		return fmt.Sprintf("description が %d 文字を超えています（%d 文字）", maxDescriptionLen, n)
	}
	return ""
}
