package parser

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestF06_ParseFrontmatter(t *testing.T) {
	str := func(text string, line, col int) *Value {
		return &Value{Kind: KindString, Text: text, Pos: Pos{Line: line, Column: col}}
	}
	tests := []struct {
		name string
		src  string
		want Frontmatter
	}{
		{name: "name and description", src: "---\nname: abc\ndescription:   hi there\n---\n# body\n",
			want: Frontmatter{Name: str("abc", 2, 7), Description: str("hi there", 3, 16)}},
		{name: "other keys are ignored", src: "---\nlicense: MIT\nname: abc\n---\n",
			want: Frontmatter{Name: str("abc", 3, 7)}},
		{name: "quoted key and value", src: "---\n\"name\": 'abc'\n---\n",
			want: Frontmatter{Name: str("abc", 2, 9)}},
		{name: "block scalar", src: "---\ndescription: |\n  x\n  y\n---\n",
			want: Frontmatter{Description: str("x\ny\n", 2, 14)}},
		{name: "null value", src: "---\nname:\n---\n",
			want: Frontmatter{Name: &Value{Kind: KindNull, Pos: Pos{Line: 2, Column: 1}}}},
		{name: "explicit null", src: "---\nname: ~\n---\n",
			want: Frontmatter{Name: &Value{Kind: KindNull, Pos: Pos{Line: 2, Column: 1}}}},
		{name: "number is not a string", src: "---\nname: 123\n---\n",
			want: Frontmatter{Name: &Value{Kind: KindOther, Text: "123", Pos: Pos{Line: 2, Column: 7}}}},
		{name: "list is not a string", src: "---\nname: [a, b]\n---\n",
			want: Frontmatter{Name: &Value{Kind: KindOther, Text: "[a, b]", Pos: Pos{Line: 2, Column: 7}}}},
		{name: "str tag makes a string", src: "---\nname: !!str 123\n---\n",
			want: Frontmatter{Name: str("123", 2, 7)}},
		{name: "alias is resolved", src: "---\nx: &a abc\nname: *a\n---\n",
			want: Frontmatter{Name: str("abc", 3, 7)}},
		{name: "CRLF and BOM", src: "\xef\xbb\xbf---\r\nname: abc\r\n---\r\n",
			want: Frontmatter{Name: str("abc", 2, 7)}},
		{name: "empty frontmatter", src: "---\n---\n", want: Frontmatter{}},
		{name: "comment only", src: "---\n# c\n---\n", want: Frontmatter{}},
		{name: "delimiter with trailing spaces", src: "--- \nname: abc\n---\t\n",
			want: Frontmatter{Name: str("abc", 2, 7)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseFrontmatter([]byte(tt.src))
			if err != nil {
				t.Fatalf("ParseFrontmatter: %v", err)
			}
			got.Keys = nil // キーの一覧は TestW003_ParseFrontmatter_Keys で確かめる
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseFrontmatter =\n%s\nwant\n%s", dump(got), dump(tt.want))
			}
		})
	}
}

// W003 の元：最上位のキーを書かれた順に、キーの位置つきで取り出す。入れ子のキーは含めない。
func TestW003_ParseFrontmatter_Keys(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []Key
	}{
		{name: "in written order", src: "---\nname: a\ndescription: d\nlicense: MIT\n---\n",
			want: []Key{{Name: "name", Pos: Pos{Line: 2, Column: 1}}, {Name: "description", Pos: Pos{Line: 3, Column: 1}}, {Name: "license", Pos: Pos{Line: 4, Column: 1}}}},
		{name: "nested keys are excluded", src: "---\nmetadata:\n  deps.requires: a\n  foo: bar\nname: a\n---\n",
			want: []Key{{Name: "metadata", Pos: Pos{Line: 2, Column: 1}}, {Name: "name", Pos: Pos{Line: 5, Column: 1}}}},
		{name: "quoted key", src: "---\n\"x-y\": 1\n---\n",
			want: []Key{{Name: "x-y", Pos: Pos{Line: 2, Column: 1}}}},
		{name: "null value", src: "---\nfoo:\n---\n",
			want: []Key{{Name: "foo", Pos: Pos{Line: 2, Column: 1}}}},
		{name: "non-string key", src: "---\n123: x\n---\n",
			want: []Key{{Name: "123", Pos: Pos{Line: 2, Column: 1}}}},
		{name: "empty frontmatter", src: "---\n---\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseFrontmatter([]byte(tt.src))
			if err != nil {
				t.Fatalf("ParseFrontmatter: %v", err)
			}
			if !reflect.DeepEqual(got.Keys, tt.want) {
				t.Errorf("Keys = %+v, want %+v", got.Keys, tt.want)
			}
		})
	}
}

func TestE001_ParseFrontmatter_Error(t *testing.T) {
	tests := []struct {
		name string
		src  string
		kind ErrorKind
		pos  Pos
	}{
		{name: "empty file", src: "", kind: ErrMissing},
		{name: "no delimiter", src: "# title\n", kind: ErrMissing},
		{name: "delimiter not on line 1", src: "\n---\nname: a\n---\n", kind: ErrMissing},
		{name: "unclosed", src: "---\nname: a\n", kind: ErrUnclosed, pos: Pos{Line: 1, Column: 1}},
		{name: "syntax error", src: "---\nname: a\ndescription: [x\n---\n", kind: ErrSyntax, pos: Pos{Line: 3, Column: 14}},
		{name: "duplicate key", src: "---\nname: a\nname: b\n---\n", kind: ErrSyntax, pos: Pos{Line: 3, Column: 1}},
		{name: "list", src: "---\n- a\n---\n", kind: ErrNotMapping, pos: Pos{Line: 2, Column: 1}},
		{name: "scalar", src: "---\nhello\n---\n", kind: ErrNotMapping, pos: Pos{Line: 2, Column: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseFrontmatter([]byte(tt.src))
			var fe *Error
			if !errors.As(err, &fe) {
				t.Fatalf("ParseFrontmatter error = %v, want *Error", err)
			}
			if fe.Kind != tt.kind || fe.Pos != tt.pos {
				t.Errorf("error = %+v, want kind %q at %+v", fe, tt.kind, tt.pos)
			}
			if (tt.kind == ErrSyntax) != (fe.Message != "") {
				t.Errorf("message = %q", fe.Message)
			}
		})
	}
}

func dump(fm Frontmatter) string {
	f := func(v *Value) string {
		if v == nil {
			return "<nil>"
		}
		return fmt.Sprintf("%+v", *v)
	}
	return "name=" + f(fm.Name) + " description=" + f(fm.Description)
}
