package rules

import (
	"fmt"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/parser"
)

// E002: name の規則違反、またはディレクトリ名と不一致（requirements.md 3・7 章）。
// 規則は 1〜64 文字、小文字英数字とハイフンのみ、先頭・末尾のハイフンと -- は不可。SKILL ごとに最初に見つかった違反 1 件を出す。
func init() {
	register(Rule{ID: "E002", Severity: index.SeverityError, Check: checkE002})
}

// maxNameLen は name の最大文字数。
const maxNameLen = 64

// frontmatterStart は frontmatter の先頭（1 行目の ---）。キーが無いときの位置に使う。
var frontmatterStart = parser.Pos{Line: 1, Column: 1}

func checkE002(idx *index.Index, _ Options) []Finding {
	var fs []Finding
	for _, fm := range idx.Frontmatters {
		if fm.Err != nil {
			continue // E001 で報告する
		}
		v := fm.Fields.Name
		msg := e002Message(v, path.Base(fm.SkillID))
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

// e002Message は name の違反を説明する。違反が無ければ空文字列。
func e002Message(v *parser.Value, dir string) string {
	switch {
	case v == nil:
		return "name がありません"
	case v.Kind == parser.KindNull:
		return "name が空です"
	case v.Kind != parser.KindString:
		return fmt.Sprintf("name が文字列ではありません（%s）", v.Text)
	}
	name := v.Text
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		return "name が空です"
	case n > maxNameLen:
		return fmt.Sprintf("name が %d 文字を超えています（%d 文字）", maxNameLen, n)
	case strings.IndexFunc(name, func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' }) >= 0:
		return fmt.Sprintf("name %q に使えるのは小文字英数字とハイフンだけです", name)
	case strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-"):
		return fmt.Sprintf("name %q の先頭と末尾にはハイフンを使えません", name)
	case strings.Contains(name, "--"):
		return fmt.Sprintf("name %q にハイフンを続けて使えません", name)
	case name != dir:
		return fmt.Sprintf("name %q がディレクトリ名 %q と一致しません", name, dir)
	}
	return ""
}
