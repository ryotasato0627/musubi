package parser

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/token"
)

// 依存宣言のキー（requirements.md 6.3、design.md 12 章）。metadata 直下のフラットキーで、値はカンマ区切りの文字列。
const (
	// DepsPrefix は依存宣言のキーの接頭辞。これで始まり、下の 3 つでないキーは未知のキー（E009）。
	DepsPrefix = "deps."
	// DepsRequires は requires の宣言。
	DepsRequires = "deps.requires"
	// DepsRelated は related の宣言。
	DepsRelated = "deps.related"
	// DepsIgnore は推論の抑制（requirements.md 6.4）。
	DepsIgnore = "deps.ignore"
)

// IsKnownDepsKey は key が既知の依存宣言のキーかを返す。大文字小文字は区別する。
func IsKnownDepsKey(key string) bool {
	return key == DepsRequires || key == DepsRelated || key == DepsIgnore
}

// Metadata は metadata キーの値（requirements.md 3 章では文字列→文字列のマップ）。検証はしない（E009 は Rules 層）。
type Metadata struct {
	// IsMap は値がマップ（空のマップを含む）であること。
	IsMap bool
	// Value は値そのもの。マップでなければ種類・表記・位置を表す。マップなら Kind は KindOther、Text は空で、位置は metadata キーの位置。
	Value Value
	// Entries はマップのキーと値。書かれた順に並ぶ。
	Entries []MetadataEntry
}

// MetadataEntry は metadata のキー 1 つ。
type MetadataEntry struct {
	// Key はキー。文字列でないキーは YAML 上の表記。
	Key Key
	// StringKey はキーが文字列であること。
	StringKey bool
	// Value は値。
	Value Value
}

// DepDecl は依存宣言 1 つ。既知の deps.* キーで、値が文字列のものだけを表す（F-06）。
type DepDecl struct {
	// Key はキー（DepsRequires など）と位置。
	Key Key
	// Value は値（文字列）と位置。
	Value Value
	// Items は値をカンマで区切り、前後の空白を除いた要素。書かれた順で、空の要素は Name を空にして含める。
	// 値が空白だけなら空。
	Items []DepItem
}

// DepItem は依存宣言の要素 1 つ。
type DepItem struct {
	// Name は前後の空白を除いた要素。空の要素は空文字列。
	Name string
	// Pos は要素の位置。値が 1 行の引用符なし・引用符つき（エスケープなし）の文字列なら要素の先頭（空の要素はカンマの直後）、
	// それ以外（ブロック形式・複数行・エスケープを含むなど）は値の位置。
	Pos Pos
}

// parseMetadata は metadata キーの値を読む。x は値を Go の型に解決したもの。
// 依存宣言（既知の deps.* キーで値が文字列のもの）は deps に書かれた順で返す。
func parseMetadata(mv *ast.MappingValueNode, x any) (*Metadata, []DepDecl) {
	v := value(mv, x)
	md := &Metadata{Value: *v}
	m, ok := x.(map[string]any)
	if !ok {
		return md, nil
	}
	md.IsMap = true
	md.Value = Value{Kind: KindOther, Pos: pos(mv.Key)}
	var deps []DepDecl
	values, ok := mappingValues(mv.Value)
	if !ok {
		// 別名で書かれたマップなど、AST から位置を取れないものは値の位置で表す。キーは辞書順。
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			e := MetadataEntry{Key: Key{Name: k, Pos: v.Pos}, StringKey: true, Value: *entryValue(m[k], v.Pos)}
			md.Entries = append(md.Entries, e)
			if d, ok := depDecl(e, nil); ok {
				deps = append(deps, d)
			}
		}
		return md, deps
	}
	for _, ev := range values {
		name, isString := keyString(ev.Key)
		if !isString {
			name = ev.Key.String()
		}
		e := MetadataEntry{Key: Key{Name: name, Pos: pos(ev.Key)}, StringKey: isString, Value: *value(ev, m[name])}
		md.Entries = append(md.Entries, e)
		if d, ok := depDecl(e, ev.Value); ok {
			deps = append(deps, d)
		}
	}
	return md, deps
}

// mappingValues は n がマップならそのキーと値を返す。アンカーとタグは外して見る。
func mappingValues(n ast.Node) ([]*ast.MappingValueNode, bool) {
	for {
		switch t := n.(type) {
		case *ast.AnchorNode:
			n = t.Value
		case *ast.TagNode:
			n = t.Value
		case *ast.MappingNode:
			return t.Values, true
		case *ast.MappingValueNode:
			return []*ast.MappingValueNode{t}, true
		default:
			return nil, false
		}
	}
}

// entryValue は AST の無い値を、位置 p で表す。文字列でも null でもない値の表記は Go の既定の書式にする。
func entryValue(x any, p Pos) *Value {
	v := &Value{Kind: KindOther, Text: fmt.Sprint(x), Pos: p}
	switch s := x.(type) {
	case nil:
		v.Kind, v.Text = KindNull, ""
	case string:
		v.Kind, v.Text = KindString, s
	}
	return v
}

// depDecl は e が既知の依存宣言で値が文字列なら、要素に分けて返す。n は値の AST（無ければ nil）。
func depDecl(e MetadataEntry, n ast.Node) (DepDecl, bool) {
	if !e.StringKey || !IsKnownDepsKey(e.Key.Name) || e.Value.Kind != KindString {
		return DepDecl{}, false
	}
	d := DepDecl{Key: e.Key, Value: e.Value}
	if strings.TrimSpace(e.Value.Text) == "" {
		return d, true
	}
	start, exact := itemsStart(n, e.Value)
	offset := 0 // 値の先頭からの文字数
	for _, part := range strings.Split(e.Value.Text, ",") {
		name := strings.TrimSpace(part)
		p := e.Value.Pos
		if exact {
			lead := len(part) - len(strings.TrimLeftFunc(part, isSpace))
			p = Pos{Line: start.Line, Column: start.Column + offset + utf8.RuneCountInString(part[:lead])}
		}
		d.Items = append(d.Items, DepItem{Name: name, Pos: p})
		offset += utf8.RuneCountInString(part) + 1
	}
	return d, true
}

// isSpace は strings.TrimSpace と同じ空白の判定。
func isSpace(r rune) bool {
	return strings.TrimSpace(string(r)) == ""
}

// itemsStart は値の文字列の 1 文字目の位置を返す。exact は、値の各文字が書かれた位置を
// 先頭からの文字数で求められること（1 行で、エスケープや折り返しが無い）を表す。
func itemsStart(n ast.Node, v Value) (Pos, bool) {
	if n == nil || strings.ContainsAny(v.Text, "\r\n") {
		return v.Pos, false
	}
	tk := n.GetToken()
	if tk == nil || tk.Position == nil {
		return v.Pos, false
	}
	raw := strings.TrimSpace(tk.Origin)
	switch tk.Type {
	case token.StringType:
		if raw == v.Text {
			return v.Pos, true
		}
	case token.DoubleQuoteType:
		if raw == `"`+v.Text+`"` {
			return Pos{Line: v.Pos.Line, Column: v.Pos.Column + 1}, true
		}
	case token.SingleQuoteType:
		if raw == "'"+v.Text+"'" && !strings.Contains(v.Text, "'") {
			return Pos{Line: v.Pos.Line, Column: v.Pos.Column + 1}, true
		}
	}
	return v.Pos, false
}
