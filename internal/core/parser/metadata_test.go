package parser

import (
	"fmt"
	"reflect"
	"testing"
)

// F-06: 依存宣言を要素に分け、前後の空白を除いて位置つきで取り出す。空の要素も残す（E009 の元）。
func TestF06_ParseFrontmatter_Deps(t *testing.T) {
	item := func(name string, line, col int) DepItem {
		return DepItem{Name: name, Pos: Pos{Line: line, Column: col}}
	}
	tests := []struct {
		name string
		meta string // metadata: の下の行
		want map[string][]DepItem
	}{
		{name: "plain", meta: "  deps.requires: a,b\n",
			want: map[string][]DepItem{DepsRequires: {item("a", 5, 18), item("b", 5, 20)}}},
		{name: "spaces are trimmed", meta: "  deps.requires: \" a ,  b \"\n",
			want: map[string][]DepItem{DepsRequires: {item("a", 5, 20), item("b", 5, 25)}}},
		{name: "single quoted", meta: "  deps.related: 'a, b'\n",
			want: map[string][]DepItem{DepsRelated: {item("a", 5, 18), item("b", 5, 21)}}},
		{name: "multibyte column counts characters", meta: "  deps.ignore: \"あ,mention\"\n",
			want: map[string][]DepItem{DepsIgnore: {item("あ", 5, 17), item("mention", 5, 19)}}},
		{name: "empty items are kept", meta: "  deps.requires: \",a,,\"\n",
			want: map[string][]DepItem{DepsRequires: {item("", 5, 19), item("a", 5, 20), item("", 5, 22), item("", 5, 23)}}},
		{name: "blank value has no items", meta: "  deps.requires: \"  \"\n",
			want: map[string][]DepItem{DepsRequires: nil}},
		{name: "escape uses value position", meta: "  deps.requires: \"a,\\x62\"\n",
			want: map[string][]DepItem{DepsRequires: {item("a", 5, 18), item("b", 5, 18)}}},
		{name: "block scalar uses value position", meta: "  deps.requires: |-\n    a, b\n",
			want: map[string][]DepItem{DepsRequires: {item("a", 5, 18), item("b", 5, 18)}}},
		{name: "unknown and non-string values are not declarations", meta: "  deps.require: a\n  deps.related: [a]\n  deps.ignore:\n  owner: a\n",
			want: map[string][]DepItem{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fm, err := ParseFrontmatter([]byte("---\nname: x\ndescription: d\nmetadata:\n" + tt.meta + "---\n"))
			if err != nil {
				t.Fatalf("ParseFrontmatter: %v", err)
			}
			got := map[string][]DepItem{}
			for _, d := range fm.Deps {
				got[d.Key.Name] = d.Items
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Deps = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// E009 の元：metadata の形と、キー・値の種類と位置を取り出す。
func TestE009_ParseFrontmatter_Metadata(t *testing.T) {
	entry := func(key string, keyCol int, stringKey bool, kind ValueKind, text string, line, col int) MetadataEntry {
		return MetadataEntry{Key: Key{Name: key, Pos: Pos{Line: line, Column: keyCol}}, StringKey: stringKey,
			Value: Value{Kind: kind, Text: text, Pos: Pos{Line: line, Column: col}}}
	}
	tests := []struct {
		name string
		src  string
		want *Metadata
	}{
		{name: "no metadata", src: "---\nname: x\n---\n", want: nil},
		{name: "map", src: "---\nmetadata:\n  a: b\n  v: 1.0\n  1: c\n  n:\n---\n",
			want: &Metadata{IsMap: true, Value: Value{Kind: KindOther, Pos: Pos{Line: 2, Column: 1}}, Entries: []MetadataEntry{
				entry("a", 3, true, KindString, "b", 3, 6),
				entry("v", 3, true, KindOther, "1.0", 4, 6),
				entry("1", 3, false, KindString, "c", 5, 6),
				entry("n", 3, true, KindNull, "", 6, 3),
			}}},
		{name: "flow map", src: "---\nmetadata: {deps.related: a}\n---\n",
			want: &Metadata{IsMap: true, Value: Value{Kind: KindOther, Pos: Pos{Line: 2, Column: 1}}, Entries: []MetadataEntry{
				entry("deps.related", 12, true, KindString, "a", 2, 26),
			}}},
		{name: "string", src: "---\nmetadata: abc\n---\n",
			want: &Metadata{Value: Value{Kind: KindString, Text: "abc", Pos: Pos{Line: 2, Column: 11}}}},
		{name: "null", src: "---\nmetadata:\n---\n",
			want: &Metadata{Value: Value{Kind: KindNull, Pos: Pos{Line: 2, Column: 1}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fm, err := ParseFrontmatter([]byte(tt.src))
			if err != nil {
				t.Fatalf("ParseFrontmatter: %v", err)
			}
			if !reflect.DeepEqual(fm.Metadata, tt.want) {
				t.Errorf("Metadata =\n%s\nwant\n%s", dumpMetadata(fm.Metadata), dumpMetadata(tt.want))
			}
		})
	}
}

// F-06: 別名で書いた metadata は、値の位置でキーの辞書順に取り出す。
func TestF06_ParseFrontmatter_MetadataAlias(t *testing.T) {
	fm, err := ParseFrontmatter([]byte("---\nx: &m\n  deps.requires: b, a\n  c: 1\nmetadata: *m\n---\n"))
	if err != nil {
		t.Fatalf("ParseFrontmatter: %v", err)
	}
	p := Pos{Line: 5, Column: 11}
	want := []MetadataEntry{
		{Key: Key{Name: "c", Pos: p}, StringKey: true, Value: Value{Kind: KindOther, Text: "1", Pos: p}},
		{Key: Key{Name: "deps.requires", Pos: p}, StringKey: true, Value: Value{Kind: KindString, Text: "b, a", Pos: p}},
	}
	if fm.Metadata == nil || !fm.Metadata.IsMap || !reflect.DeepEqual(fm.Metadata.Entries, want) {
		t.Fatalf("Metadata = %s", dumpMetadata(fm.Metadata))
	}
	wantItems := []DepItem{{Name: "b", Pos: p}, {Name: "a", Pos: p}}
	if len(fm.Deps) != 1 || !reflect.DeepEqual(fm.Deps[0].Items, wantItems) {
		t.Errorf("Deps = %+v, want items %+v", fm.Deps, wantItems)
	}
}

func dumpMetadata(m *Metadata) string {
	if m == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%+v", *m)
}
