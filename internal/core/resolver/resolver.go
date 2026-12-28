package resolver

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Class はリンクの分類（design.md 3 章の分類表）。
type Class string

// リンクの分類。
const (
	// ClassExternal は外部 URL（`https:` などのスキームを持つ、または `//` で始まる）。検証しない（NFR-03）。
	ClassExternal Class = "external"
	// ClassAnchor はページ内アンカー（`#usage`）と、`#`・`?` 以降を除くと空になるリンク。検証しない。
	ClassAnchor Class = "anchor"
	// ClassSelf はリンク元と同じ SKILL の中を指すパス。
	ClassSelf Class = "self"
	// ClassOtherSkill は他の SKILL の中を指すパス。
	ClassOtherSkill Class = "other-skill"
	// ClassNoSkill は探索ルートの中だが、どの SKILL の中でもないパス（探索ルートそのものを含む）。
	ClassNoSkill Class = "no-skill"
	// ClassInRepo は `..` で探索ルートの外に出るが、リポジトリの中にとどまるパス（`../../../README.md`）。
	ClassInRepo Class = "in-repo"
	// ClassOutsideRepo は `..` でリポジトリの外に出るパス。
	ClassOutsideRepo Class = "outside-repo"
	// ClassAbsolute は絶対パス（`/etc/hosts`、`C:/x`、`\\server\x`）。
	ClassAbsolute Class = "absolute"
)

// Checked は、その分類のリンクで存在を確かめることを表す。リポジトリの中を指す相対パスだけを確かめ、
// リポジトリの外と絶対パスは確かめない（design.md 3 章）。
func (c Class) Checked() bool {
	return c == ClassSelf || c == ClassOtherSkill || c == ClassNoSkill || c == ClassInRepo
}

// Result はリンク 1 つを解決した結果。診断にはしない（Rules 層が E007 に変換する）。
type Result struct {
	Class Class
	// Path は正規化したリンク先（/ 区切り）。リポジトリの中なら探索ルートを含むパス（探索ルートの外なら `..` を
	// 解いたもの）、ClassOutsideRepo なら探索ルートからの相対（`../x`）、ClassAbsolute なら絶対パス。
	// 外部 URL とアンカーは空。
	Path string
	// Skill は ClassSelf・ClassOtherSkill のとき、指す SKILL のディレクトリ（探索ルートからの相対）。
	Skill string
	// Exists はリンク先が存在すること。Class.Checked() でなければ確かめず false のまま。
	// 大文字小文字だけが違う名前は存在しないとみなす（design.md 3 章の手順 5）。
	Exists bool
	// CaseMismatch は、大文字小文字を区別しなければ見つかる場合の実際のパス（Path と同じ形）。無ければ空。
	CaseMismatch string
	// Err は存在を確かめる途中の読み取りエラー（存在しないこと以外）。あれば Exists は確定していない。
	Err *ReadError
}

// ReadError は存在の確認中に読めなかったディレクトリ。
type ReadError struct {
	Path string // 読めなかったパス（/ 区切り、探索ルートを含む）
	Err  error
}

// Resolver は探索ルート・リポジトリの範囲・SKILL の一覧をもとにリンクを解決する。
type Resolver struct {
	root   string
	ups    int // 探索ルートからリポジトリのルートまでの `..` の数
	skills map[string]bool
}

// New は Resolver を作る。root は探索ルート（/ 区切り）、repo はリポジトリのルートの探索ルートからの相対パス
// （/ 区切り。scanner.Result.Repo のように `..` だけからなる。"." か空なら探索ルートと同じ）、
// skills は SKILL のディレクトリ（探索ルートからの相対、ルート直下の名前）。
func New(root, repo string, skills []string) *Resolver {
	m := make(map[string]bool, len(skills))
	for _, s := range skills {
		m[s] = true
	}
	return &Resolver{root: root, ups: leadingUps(path.Clean(repo)), skills: m}
}

// leadingUps は正規化済みの相対パス rel の先頭に続く `..` の数を返す。
func leadingUps(rel string) int {
	n := 0
	for _, name := range strings.Split(rel, "/") {
		if name != ".." {
			break
		}
		n++
	}
	return n
}

// Resolve は SKILL skill（探索ルートからの相対）の中のディレクトリ fromDir（探索ルートからの相対）にある
// ファイルのリンク先 dest を、design.md 3 章の手順で分類・正規化し、リポジトリの中なら存在を確かめる。
func (r *Resolver) Resolve(skill, fromDir, dest string) Result {
	if isExternal(dest) {
		return Result{Class: ClassExternal}
	}
	// 1. `#` 以降と `?` 以降を取り除く
	if i := strings.IndexAny(dest, "#?"); i >= 0 {
		dest = dest[:i]
	}
	if dest == "" {
		return Result{Class: ClassAnchor}
	}
	// 2. URL エンコードを戻す。戻せない書き方（`%zz` など）は書かれたままのファイル名として扱う
	if d, err := url.PathUnescape(dest); err == nil {
		dest = d
	}
	if isAbsolute(dest) {
		return Result{Class: ClassAbsolute, Path: path.Clean(dest)}
	}
	// 3. リンク元のディレクトリを基準に結合し、`..` を正規化する
	rel := path.Join(fromDir, dest)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		if leadingUps(rel) > r.ups {
			return Result{Class: ClassOutsideRepo, Path: rel}
		}
		res := Result{Class: ClassInRepo, Path: path.Join(r.root, rel)}
		r.check(&res, rel)
		return res
	}
	// 4. 自分の SKILL／他の SKILL／どの SKILL でもない、を判定する。SKILL のディレクトリ名は大文字小文字まで比べる
	res := Result{Class: ClassNoSkill, Path: path.Join(r.root, rel)}
	if first, _, _ := strings.Cut(rel, "/"); first != "." && r.skills[first] {
		res.Skill = first
		res.Class = ClassOtherSkill
		if first == skill {
			res.Class = ClassSelf
		}
	}
	// 5. 実ファイル名と大文字小文字まで一致するかを確かめる
	r.check(&res, rel)
	return res
}

// check は探索ルートからの相対パス rel の各要素が、実際のディレクトリの項目名と完全に一致するかを確かめる。
// macOS・Windows で大文字小文字だけが違うパスが見つかってしまうのを避けるため、os.Stat ではなく項目名で比べる。
// 先頭の `..` は探索ルートの祖先へ字句的にたどり、その先の要素から比べる（リポジトリの範囲の判定とそろえる）。
func (r *Resolver) check(res *Result, rel string) {
	actual := r.root // 実際の項目名でたどったパス
	names := strings.Split(rel, "/")
	if rel == "." {
		names = nil
	}
	for len(names) > 0 && names[0] == ".." {
		actual = path.Join(actual, "..")
		names = names[1:]
	}
	if len(names) == 0 {
		res.Exists = true // 探索ルートそのもの、またはリポジトリの中にあるその祖先
		return
	}
	folded := false
	for _, name := range names {
		entries, err := os.ReadDir(filepath.FromSlash(actual))
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) && !isNotDir(err) {
				res.Err = &ReadError{Path: actual, Err: err}
			}
			return
		}
		match, fold := "", ""
		for _, e := range entries {
			if e.Name() == name {
				match = name
				break
			}
			if fold == "" && strings.EqualFold(e.Name(), name) {
				fold = e.Name()
			}
		}
		switch {
		case match != "":
			actual = path.Join(actual, match)
		case fold != "":
			actual = path.Join(actual, fold)
			folded = true
		default:
			return
		}
	}
	// 項目が壊れたシンボリックリンクなら、リンク先は存在しない
	if _, err := os.Stat(filepath.FromSlash(actual)); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			res.Err = &ReadError{Path: actual, Err: err}
		}
		return
	}
	if folded {
		res.CaseMismatch = actual
		return
	}
	res.Exists = true
}

// isNotDir は、パスの途中の要素がディレクトリでないために読めなかったことを表す。リンク先が存在しないのと同じに扱う。
func isNotDir(err error) bool {
	var pe *fs.PathError
	if !errors.As(err, &pe) {
		return false
	}
	fi, statErr := os.Stat(pe.Path)
	return statErr == nil && !fi.IsDir()
}

// isExternal は dest がスキーム（2 文字以上。1 文字は Windows のドライブ名とみなす）を持つか、`//` で始まることを表す。
func isExternal(dest string) bool {
	if strings.HasPrefix(dest, "//") {
		return true
	}
	i := strings.IndexByte(dest, ':')
	if i < 2 {
		return false
	}
	for j, c := range dest[:i] {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case j > 0 && (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'):
		default:
			return false
		}
	}
	return true
}

// isAbsolute は dest が OS によらず絶対パスとみなせることを表す（`/x`、`\x`、`C:x`）。
func isAbsolute(dest string) bool {
	if strings.HasPrefix(dest, "/") || strings.HasPrefix(dest, `\`) {
		return true
	}
	return len(dest) >= 2 && dest[1] == ':' && (dest[0] >= 'a' && dest[0] <= 'z' || dest[0] >= 'A' && dest[0] <= 'Z')
}
