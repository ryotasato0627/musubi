package parser

import (
	"bytes"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Link は本文のリンク 1 つ（インラインリンク・参照形式リンク・画像）。パスの解決や存在確認はしない（design.md 3 章）。
type Link struct {
	// Dest はリンク先。Markdown のバックスラッシュエスケープと文字参照を戻したもの。
	// 参照形式なら参照先の定義に書かれたリンク先。`#` 以降・`?` 以降や URL エンコードはそのまま残す。
	Dest string
	// Pos はリンクの先頭（`[`、画像なら `!`）の位置。行・列はファイル全体（frontmatter を含む）で数え、列は文字数で数える。
	Pos Pos
}

var markdown = goldmark.New()

// ParseLinks はファイルの内容 src の本文からリンクを書かれた順に取り出す（F-04、design.md 3 章）。
// 閉じた frontmatter があれば、その後ろを本文とする（frontmatter の中身は問わない）。無ければファイル全体を本文とする。
// コードブロック・インラインコード・HTML コメント・生 HTML の中は CommonMark の規則どおりリンクにならないので含まない。
// 自動リンク（`<https://...>`）は URL か電子メールにしかならないので含まない。
func ParseLinks(src []byte) []Link {
	start := bodyStart(src)
	body := src[start:]
	line := 1 + bytes.Count(src[:start], []byte("\n"))

	links := []Link{}
	doc := markdown.Parser().Parse(text.NewReader(body))
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		var dest []byte
		switch v := n.(type) {
		case *ast.Link:
			dest = v.Destination
		case *ast.Image:
			dest = v.Destination
		default:
			return ast.WalkContinue, nil
		}
		links = append(links, Link{Dest: unescape(dest), Pos: offsetPos(body, n.Pos(), line)})
		return ast.WalkContinue, nil
	})
	return links
}

// bodyStart は本文の先頭のバイト位置を返す。先頭の UTF-8 BOM は本文に含めない。
func bodyStart(src []byte) int {
	start := 0
	if bytes.HasPrefix(src, bom) {
		start = len(bom)
	}
	first, rest, found := bytes.Cut(src[start:], []byte("\n"))
	if !found || !isDelimiter(first) {
		return start
	}
	off := start + len(first) + 1
	for len(rest) > 0 {
		l, next, found := bytes.Cut(rest, []byte("\n"))
		off += len(l)
		if found {
			off++
		}
		if isDelimiter(l) {
			return off
		}
		rest = next
	}
	return start // 閉じていない frontmatter は本文として扱う
}

var bom = []byte{0xEF, 0xBB, 0xBF}

// unescape はリンク先のバックスラッシュエスケープと文字参照を戻す（CommonMark のリンク先の規則）。
func unescape(dest []byte) string {
	b := util.UnescapePunctuations(dest)
	b = util.ResolveNumericReferences(b)
	b = util.ResolveEntityNames(b)
	return string(b)
}

// offsetPos は本文 body 上のバイト位置 off をファイル上の位置にする。firstLine は本文の 1 行目の行番号。
// 位置が分からなければ本文の先頭にする。
func offsetPos(body []byte, off, firstLine int) Pos {
	if off < 0 || off > len(body) {
		return Pos{Line: firstLine, Column: 1}
	}
	before := body[:off]
	lineStart := bytes.LastIndexByte(before, '\n') + 1
	return Pos{
		Line:   firstLine + bytes.Count(before, []byte("\n")),
		Column: utf8.RuneCount(before[lineStart:]) + 1,
	}
}
