package rules

import (
	"fmt"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/parser"
)

// E001: frontmatter が無い、または YAML として不正（requirements.md 7 章）。
func init() {
	register(Rule{ID: "E001", Severity: index.SeverityError, Check: checkE001})
}

func checkE001(idx *index.Index, _ Options) []Finding {
	var fs []Finding
	for _, fm := range idx.Frontmatters {
		if fm.Err == nil {
			continue
		}
		fs = append(fs, Finding{
			SkillID:  fm.SkillID,
			Message:  e001Message(fm.Err),
			Location: at(fm.File, fm.Err.Pos),
		})
	}
	return fs
}

func e001Message(e *parser.Error) string {
	switch e.Kind {
	case parser.ErrMissing:
		return "frontmatter がありません（1 行目を --- にしてください）"
	case parser.ErrUnclosed:
		return "frontmatter が --- で閉じられていません"
	case parser.ErrNotMapping:
		return "frontmatter がキーと値のマップではありません"
	default:
		return fmt.Sprintf("frontmatter の YAML が不正です（%s）", e.Message)
	}
}

// at は frontmatter 上の位置を診断の位置にする。
func at(file string, p parser.Pos) *index.Location {
	return &index.Location{File: file, Line: p.Line, Column: p.Column}
}
