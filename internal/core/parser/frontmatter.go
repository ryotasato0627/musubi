package parser

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	yamlparser "github.com/goccy/go-yaml/parser"
)

// Pos は SKILL.md 上の位置。Line と Column は 1 始まりで、0 はファイル全体を指す（ADR-0012）。
type Pos struct {
	Line   int
	Column int
}

// ValueKind は frontmatter の値の種類。
type ValueKind int

// 値の種類。YAML のタグや別名を解決したあとの型で分ける。
const (
	// KindString は文字列。
	KindString ValueKind = iota
	// KindNull は null（`name:` のように値が無いものを含む）。
	KindNull
	// KindOther は数値・真偽値・リスト・マップなど、文字列でも null でもないもの。
	KindOther
)

// Value は frontmatter のキー 1 つの値。
type Value struct {
	Kind ValueKind
	// Text は KindString なら文字列そのもの。それ以外は YAML 上の表記（メッセージ用）。
	Text string
	// Pos は値の位置。KindNull ならキーの位置。
	Pos Pos
}

// Frontmatter は SKILL.md の frontmatter から取り出した事実。検証はしない（Rules 層が行う）。
type Frontmatter struct {
	// Name は name キーの値。キーが無ければ nil。
	Name *Value
	// Description は description キーの値。キーが無ければ nil。
	Description *Value
	// Keys は最上位のキー。書かれた順に並ぶ（W003 の元）。入れ子のキー（metadata の中など）は含まない。
	Keys []Key
	// Metadata は metadata キーの値（E009 の元）。キーが無ければ nil。
	Metadata *Metadata
	// Deps は metadata の依存宣言（deps.requires・deps.related・deps.ignore）のうち値が文字列のもの。書かれた順（F-06）。
	Deps []DepDecl
}

// Key は frontmatter の最上位のキー 1 つ。
type Key struct {
	// Name はキーの文字列。文字列でないキー（数値など）は YAML 上の表記。
	Name string
	// Pos はキーの位置。
	Pos Pos
}

// ErrorKind は frontmatter を読めなかった理由の種類。
type ErrorKind string

// frontmatter を読めなかった理由（E001 の元になる事実）。
const (
	// ErrMissing は 1 行目が `---` でなく、frontmatter が無いことを表す。
	ErrMissing ErrorKind = "missing"
	// ErrUnclosed は閉じる `---` が無いことを表す。
	ErrUnclosed ErrorKind = "unclosed"
	// ErrSyntax は YAML として不正（構文エラー、キーの重複など）なことを表す。
	ErrSyntax ErrorKind = "syntax"
	// ErrNotMapping は frontmatter がキーと値のマップでないことを表す。
	ErrNotMapping ErrorKind = "not-mapping"
)

// Error は frontmatter を読めなかったこと 1 件。診断にはしない（Rules 層が E001 に変換する）。
type Error struct {
	Kind ErrorKind
	// Message は YAML ライブラリの説明（ErrSyntax のときだけ）。
	Message string
	Pos     Pos
}

func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("frontmatter %s at %d:%d: %s", e.Kind, e.Pos.Line, e.Pos.Column, e.Message)
	}
	return fmt.Sprintf("frontmatter %s at %d:%d", e.Kind, e.Pos.Line, e.Pos.Column)
}

const delimiter = "---"

// start は frontmatter の先頭（1 行目の `---`）の位置。
var start = Pos{Line: 1, Column: 1}

// ParseFrontmatter は SKILL.md の内容 src から frontmatter を読む（F-06、design.md 8 章）。
// frontmatter は 1 行目の `---` から次の `---` の行までの YAML のマップ。先頭の UTF-8 BOM と行末の CR は無視する。
// 読めなければ *Error を返す。位置は src 上の行・列。
func ParseFrontmatter(src []byte) (Frontmatter, error) {
	body, ok, closed := split(src)
	if !ok {
		return Frontmatter{}, &Error{Kind: ErrMissing}
	}
	if !closed {
		return Frontmatter{}, &Error{Kind: ErrUnclosed, Pos: start}
	}

	file, err := yamlparser.ParseBytes(body, 0)
	if err != nil {
		return Frontmatter{}, syntaxError(err)
	}
	var root ast.Node
	if len(file.Docs) > 0 {
		root = file.Docs[0].Body
	}
	if root == nil {
		return Frontmatter{}, nil // 空の frontmatter はキーの無いマップとみなす
	}
	var values []*ast.MappingValueNode
	switch n := root.(type) {
	case *ast.MappingNode:
		values = n.Values
	case *ast.MappingValueNode:
		values = []*ast.MappingValueNode{n}
	default:
		return Frontmatter{}, &Error{Kind: ErrNotMapping, Pos: pos(root)}
	}

	// 値の型は、タグと別名を解決したあとの Go の型で決める。位置は AST から取る。
	var decoded map[string]any
	if err := yaml.NodeToValue(root, &decoded); err != nil {
		return Frontmatter{}, syntaxError(err)
	}
	var fm Frontmatter
	for _, mv := range values {
		key, ok := keyString(mv.Key)
		if !ok {
			fm.Keys = append(fm.Keys, Key{Name: mv.Key.String(), Pos: pos(mv.Key)})
			continue
		}
		fm.Keys = append(fm.Keys, Key{Name: key, Pos: pos(mv.Key)})
		switch key {
		case "name":
			fm.Name = value(mv, decoded[key])
		case "description":
			fm.Description = value(mv, decoded[key])
		case "metadata":
			fm.Metadata, fm.Deps = parseMetadata(mv, decoded[key])
		}
	}
	return fm, nil
}

// split は src から frontmatter の YAML 部分を取り出す。YAML の 1 行目が src の 2 行目になるよう、先頭に空行を 1 つ置く。
// ok は 1 行目が `---` であること、closed は閉じる `---` があることを表す。
func split(src []byte) (body []byte, ok, closed bool) {
	src = bytes.TrimPrefix(src, []byte{0xEF, 0xBB, 0xBF})
	first, rest, _ := bytes.Cut(src, []byte("\n"))
	if !isDelimiter(first) {
		return nil, false, false
	}
	n := 0
	for len(rest) > 0 {
		line, next, _ := bytes.Cut(rest, []byte("\n"))
		if isDelimiter(line) {
			yaml := src[len(first)+1 : len(first)+1+n]
			return append([]byte("\n"), yaml...), true, true
		}
		n += len(line) + 1
		rest = next
	}
	return nil, true, false
}

func isDelimiter(line []byte) bool {
	return string(bytes.TrimRight(line, " \t\r")) == delimiter
}

// syntaxError は YAML ライブラリのエラーを位置つきの *Error にする。
func syntaxError(err error) *Error {
	e := &Error{Kind: ErrSyntax, Message: err.Error(), Pos: start}
	var ye yaml.Error
	if errors.As(err, &ye) {
		e.Message = ye.GetMessage()
		if tk := ye.GetToken(); tk != nil && tk.Position != nil && tk.Position.Line > 0 {
			e.Pos = Pos{Line: tk.Position.Line, Column: tk.Position.Column}
		}
	}
	return e
}

// keyString はマップのキーが文字列ならその値を返す。
func keyString(k ast.MapKeyNode) (string, bool) {
	var v any
	if err := yaml.NodeToValue(k, &v); err != nil {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

// value はキーの値を種類と位置つきで取り出す。x は値を Go の型に解決したもの。
func value(mv *ast.MappingValueNode, x any) *Value {
	v := &Value{Kind: KindOther, Pos: pos(mv)}
	if mv.Value != nil {
		v.Text, v.Pos = mv.Value.String(), pos(mv.Value)
	}
	switch s := x.(type) {
	case nil:
		// 値を省いた null は位置が定まらないので、キーの位置にする。
		v.Kind, v.Text, v.Pos = KindNull, "", pos(mv.Key)
	case string:
		v.Kind, v.Text = KindString, s
	}
	return v
}

func pos(n ast.Node) Pos {
	tk := n.GetToken()
	if tk == nil || tk.Position == nil {
		return start
	}
	return Pos{Line: tk.Position.Line, Column: tk.Position.Column}
}
