package rules

import (
	"fmt"
	"strings"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/parser"
)

// E009: metadata の値が文字列でない、deps.* の値が空・重複を含む、または未知の deps.* キー（requirements.md 7 章）。
// 違反ごとに 1 件。metadata がマップでなければその 1 件だけにする。
func init() {
	register(Rule{ID: "E009", Severity: index.SeverityError, Check: checkE009})
}

func checkE009(idx *index.Index, _ Options) []Finding {
	var fs []Finding
	for _, fm := range idx.Frontmatters {
		if fm.Err != nil || fm.Fields.Metadata == nil {
			continue // E001 で報告する。metadata が無ければ対象外
		}
		add := func(msg string, p parser.Pos, related ...index.Location) {
			fs = append(fs, Finding{SkillID: fm.SkillID, Message: msg, Location: at(fm.File, p), Related: related})
		}
		md := fm.Fields.Metadata
		if !md.IsMap {
			if md.Value.Kind != parser.KindNull { // 値の無い metadata はキーの無いマップとみなす
				add(fmt.Sprintf("metadata が文字列→文字列のマップではありません（%s）", md.Value.Text), md.Value.Pos)
			}
			continue
		}
		for _, e := range md.Entries {
			checkMetadataEntry(e, add)
		}
		for _, d := range fm.Fields.Deps {
			checkDepDecl(d, fm.File, add)
		}
	}
	return fs
}

// checkMetadataEntry は metadata のキー 1 つの、キーと値の型、未知の deps.* キーを確かめる。
// 既知の deps.* キーで値が文字列のものの中身は checkDepDecl が確かめる。
func checkMetadataEntry(e parser.MetadataEntry, add func(string, parser.Pos, ...index.Location)) {
	switch {
	case !e.StringKey:
		add(fmt.Sprintf("metadata のキー %s が文字列ではありません", e.Key.Name), e.Key.Pos)
	case strings.HasPrefix(e.Key.Name, parser.DepsPrefix) && !parser.IsKnownDepsKey(e.Key.Name):
		add(fmt.Sprintf("metadata のキー %q は未知の依存宣言です（%s・%s・%s のいずれかにしてください）",
			e.Key.Name, parser.DepsRequires, parser.DepsRelated, parser.DepsIgnore), e.Key.Pos)
	case e.Value.Kind == parser.KindNull && parser.IsKnownDepsKey(e.Key.Name):
		add(fmt.Sprintf("%s の値が空です", e.Key.Name), e.Value.Pos)
	case e.Value.Kind == parser.KindNull:
		add(fmt.Sprintf("metadata の %q の値が文字列ではありません（null）", e.Key.Name), e.Value.Pos)
	case e.Value.Kind != parser.KindString:
		add(fmt.Sprintf("metadata の %q の値が文字列ではありません（%s）", e.Key.Name, e.Value.Text), e.Value.Pos)
	}
}

// checkDepDecl は依存宣言の値が空でないこと、空の要素と重複が無いことを確かめる。
// 空の要素と重複は要素ごとに 1 件。重複は 2 回目以降の要素を指し、最初の要素を関連位置にする。
func checkDepDecl(d parser.DepDecl, file string, add func(string, parser.Pos, ...index.Location)) {
	if len(d.Items) == 0 {
		add(fmt.Sprintf("%s の値が空です", d.Key.Name), d.Value.Pos)
		return
	}
	first := map[string]parser.Pos{}
	for _, it := range d.Items {
		if it.Name == "" {
			add(fmt.Sprintf("%s に空の要素があります", d.Key.Name), it.Pos)
			continue
		}
		if p, dup := first[it.Name]; dup {
			add(fmt.Sprintf("%s で %q が重複しています", d.Key.Name, it.Name), it.Pos, *at(file, p))
			continue
		}
		first[it.Name] = it.Pos
	}
}
