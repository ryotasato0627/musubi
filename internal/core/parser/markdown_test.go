package parser

import (
	"reflect"
	"testing"
)

// F-04: インラインリンク・参照形式リンク・画像を書かれた順に取り出す。位置はファイル全体の行・列（列は文字数）。
func TestF04_ParseLinks(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []Link
	}{
		{
			name: "inline, image and reference after frontmatter",
			src: "---\nname: a\ndescription: d\n---\n# A\n\n" +
				"see [check](references/checklist.md) and ![logo](assets/logo.png).\n\n" +
				"[ref link][r] and [shortcut]\n\n" +
				"[r]: references/ref.md\n[shortcut]: references/short.md \"title\"\n",
			want: []Link{
				{Dest: "references/checklist.md", Pos: Pos{Line: 7, Column: 5}},
				{Dest: "assets/logo.png", Pos: Pos{Line: 7, Column: 42}},
				{Dest: "references/ref.md", Pos: Pos{Line: 9, Column: 1}},
				{Dest: "references/short.md", Pos: Pos{Line: 9, Column: 19}},
			},
		},
		{
			name: "column counts characters, not bytes",
			src:  "---\nname: a\n---\n日本語の[リンク](x.md)\n",
			want: []Link{{Dest: "x.md", Pos: Pos{Line: 4, Column: 5}}},
		},
		{
			name: "anchor, query and URL encoding are kept as written",
			src:  "[a](x.md#usage) [b](y.md?v=1) [c](a%20b.md) [d](#top) [e](https://example.com)\n",
			want: []Link{
				{Dest: "x.md#usage", Pos: Pos{Line: 1, Column: 1}},
				{Dest: "y.md?v=1", Pos: Pos{Line: 1, Column: 17}},
				{Dest: "a%20b.md", Pos: Pos{Line: 1, Column: 31}},
				{Dest: "#top", Pos: Pos{Line: 1, Column: 45}},
				{Dest: "https://example.com", Pos: Pos{Line: 1, Column: 55}},
			},
		},
		{
			name: "backslash escapes and character references are resolved",
			src:  "[a](foo\\_bar.md) [b](a&amp;b.md) [c](<with space.md>)\n",
			want: []Link{
				{Dest: "foo_bar.md", Pos: Pos{Line: 1, Column: 1}},
				{Dest: "a&b.md", Pos: Pos{Line: 1, Column: 18}},
				{Dest: "with space.md", Pos: Pos{Line: 1, Column: 34}},
			},
		},
		{
			name: "image inside link text",
			src:  "[![badge](img/b.png)](docs/x.md)\n",
			want: []Link{
				{Dest: "docs/x.md", Pos: Pos{Line: 1, Column: 1}},
				{Dest: "img/b.png", Pos: Pos{Line: 1, Column: 2}},
			},
		},
		{
			name: "empty destination and empty text",
			src:  "[](e.md) [z]()\n",
			want: []Link{
				{Dest: "e.md", Pos: Pos{Line: 1, Column: 1}},
				{Dest: "", Pos: Pos{Line: 1, Column: 10}},
			},
		},
		{
			name: "code, HTML comments, raw HTML and autolinks are excluded",
			src: "`[c](code.md)` <!-- [h](inline-comment.md) -->\n\n" +
				"```\n[f](fenced.md)\n```\n\n" +
				"    [i](indented.md)\n\n" +
				"<!--\n[b](block-comment.md)\n-->\n\n" +
				"<a href=\"raw.md\">raw</a> <https://example.com>\n\n" +
				"[ok](ok.md)\n",
			want: []Link{{Dest: "ok.md", Pos: Pos{Line: 15, Column: 1}}},
		},
		{
			name: "links in frontmatter are not body",
			src:  "---\nname: a\ndescription: \"[x](fm.md)\"\n---\n[y](body.md)\n",
			want: []Link{{Dest: "body.md", Pos: Pos{Line: 5, Column: 1}}},
		},
		{
			name: "no frontmatter: whole file is body, BOM is skipped",
			src:  "\ufeff[a](a.md)\n",
			want: []Link{{Dest: "a.md", Pos: Pos{Line: 1, Column: 1}}},
		},
		{
			name: "unclosed frontmatter: whole file is body",
			src:  "---\nname: a\n[a](a.md)\n",
			want: []Link{{Dest: "a.md", Pos: Pos{Line: 3, Column: 1}}},
		},
		{
			name: "CRLF line endings",
			src:  "---\r\nname: a\r\n---\r\n\r\ntext [a](a.md)\r\n",
			want: []Link{{Dest: "a.md", Pos: Pos{Line: 5, Column: 6}}},
		},
		{
			name: "no links",
			src:  "---\nname: a\n---\n",
			want: []Link{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseLinks([]byte(tt.src)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseLinks =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}
