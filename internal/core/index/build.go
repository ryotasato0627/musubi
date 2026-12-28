package index

import (
	"bytes"
	"errors"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ryotasato0627/musubi/internal/core/parser"
	"github.com/ryotasato0627/musubi/internal/core/resolver"
	"github.com/ryotasato0627/musubi/internal/core/scanner"
)

// Index は Rules に渡す解析の事実。診断はまだ含まない。
type Index struct {
	// Root は探索ルート（/ 区切り）。
	Root string
	// Skills は SKILL の一覧。ID の昇順。
	Skills []Skill
	// Misplaced は標準配置外の SKILL ファイル（探索ルートを含むパス、/ 区切り）。昇順。
	Misplaced []string
	// ScanErrors は探索エラー（E008 の元）。File の昇順。
	ScanErrors []ScanError
	// Links はルート直下の SKILL へのシンボリックリンク（W007 の元）。Path の昇順。
	// 二重検出で Skills から除いたものも含む。
	Links []Link
	// Duplicates は同じ実体のため Skills から除いたもの。Path の昇順。
	Duplicates []Duplicate
	// Frontmatters は各 SKILL の SKILL ファイルと frontmatter（E001・E002・E005・E006・W001・W003 の元）。SkillID の昇順。
	// SKILL ファイルを読めなかった SKILL は含まない（ScanErrors に入る）。
	Frontmatters []Frontmatter
	// Declarations は依存宣言の要素（F-06。E003・W005 と依存エッジの元）。SkillID の昇順、同じ SKILL では書かれた順。
	// 空の要素と、同じキーの中で 2 回目以降に出てくる名前は含めない（どちらも E009 で報告する）。名前は解決しない。
	Declarations []Declaration
	// References は SKILL ファイルの本文のリンクと、その解決結果（F-04。E007 の元）。SkillID の昇順、同じ SKILL では書かれた順。
	References []Reference
}

// Reference は本文のリンク 1 つと、Path Resolver による解決結果（design.md 3 章）。
type Reference struct {
	SkillID string
	// File はリンクを書いたファイルのパス（探索ルートを含む、/ 区切り）。
	File string
	// Dest は書かれたリンク先（Markdown のエスケープを戻したもの）。
	Dest string
	// Pos はリンクの位置。
	Pos parser.Pos
	// Target は解決結果。
	Target resolver.Result
}

// DeclKind は依存宣言の種類。
type DeclKind string

// 依存宣言の種類（requirements.md 6.1・6.4）。
const (
	DeclRequires DeclKind = "requires" // metadata の deps.requires
	DeclRelated  DeclKind = "related"  // metadata の deps.related
	DeclIgnore   DeclKind = "ignore"   // metadata の deps.ignore（推論の抑制。値は推論の種別）
)

// Declaration は依存宣言の要素 1 つ。
type Declaration struct {
	SkillID string
	// File は宣言を書いた SKILL ファイルのパス（探索ルートを含む、/ 区切り）。
	File string
	Kind DeclKind
	// Name は前後の空白を除いた要素。requires・related なら SKILL の name、ignore なら推論の種別。
	Name string
	// Pos は要素の位置。
	Pos parser.Pos
}

// Frontmatter は SKILL 1 つの SKILL ファイルと frontmatter の事実。
type Frontmatter struct {
	SkillID string
	// File は SKILL ファイルのパス（探索ルートを含む、/ 区切り）。
	File string
	// Lines は SKILL ファイル全体（frontmatter を含む）の行数（W001 の元）。frontmatter を読めなくても数える。
	Lines int
	// Fields は読み取った値。Err があれば空。
	Fields parser.Frontmatter
	// Err は frontmatter を読めなかった理由（E001 の元）。読めたら nil。
	Err *parser.Error
}

// Link はルート直下の SKILL へのシンボリックリンク 1 つの事実。
type Link struct {
	Path        string // リンク自身（探索ルートを含むパス、/ 区切り）
	Target      string // リンク先の実体パス（絶対パス、/ 区切り）
	OutsideRepo bool   // リンク先がリポジトリの外
	Allowed     bool   // リンク先が [symlinks].allowed_targets に含まれる
}

// Duplicate は二重検出で除いた SKILL 1 つ。
type Duplicate struct {
	Path string // 除いたもの（探索ルートを含むパス、/ 区切り）
	Of   string // 残した SKILL の ID
}

// ScanError は探索エラー 1 件の事実。
type ScanError struct {
	// File は対象のパス（/ 区切り）。探索ルート配下なら探索ルートを含む。
	File string
	Kind scanner.ErrorKind
	// Err は元のエラー。無いこともある（ErrNotDirectory など）。
	Err error
}

// Build は走査の結果から Index を作る。各 SKILL の SKILL ファイルを読み、frontmatter を解析する。
// 読み取りに失敗した SKILL ファイルは ScanErrors に記録し、構築は続ける。
func Build(scan scanner.Result) *Index {
	root := filepath.ToSlash(scan.Root)
	idx := &Index{
		Root:         root,
		Skills:       make([]Skill, 0, len(scan.SkillDirs)),
		Misplaced:    make([]string, 0, len(scan.Misplaced)),
		ScanErrors:   make([]ScanError, 0, len(scan.Errors)),
		Links:        make([]Link, 0, len(scan.Links)),
		Duplicates:   make([]Duplicate, 0, len(scan.Duplicates)),
		Frontmatters: make([]Frontmatter, 0, len(scan.SkillDirs)),
		Declarations: []Declaration{},
		References:   []Reference{},
	}
	res := resolver.New(root, scan.Repo, scan.SkillDirs)
	readErrs := map[string]bool{}
	for _, dir := range scan.SkillDirs {
		id := path.Join(root, dir)
		skill := Skill{ID: id, Name: path.Base(dir), Dir: id, Root: root}
		file := filepath.Join(scan.Root, filepath.FromSlash(dir), scan.SkillFile)
		src, err := os.ReadFile(file)
		if err != nil {
			idx.ScanErrors = append(idx.ScanErrors, ScanError{File: filepath.ToSlash(file), Kind: scanner.ErrUnreadable, Err: err})
			idx.Skills = append(idx.Skills, skill)
			continue
		}
		fm := Frontmatter{SkillID: id, File: path.Join(id, scan.SkillFile), Lines: countLines(src)}
		fm.Fields, err = parser.ParseFrontmatter(src)
		if err != nil && !errors.As(err, &fm.Err) {
			fm.Err = &parser.Error{Kind: parser.ErrSyntax, Message: err.Error()}
		}
		if n := fm.Fields.Name; n != nil && n.Kind == parser.KindString && n.Text != "" {
			skill.Name = n.Text
		}
		idx.Skills = append(idx.Skills, skill)
		idx.Frontmatters = append(idx.Frontmatters, fm)
		if fm.Err == nil {
			idx.Declarations = append(idx.Declarations, declarations(fm)...)
		}
		for _, l := range parser.ParseLinks(src) {
			r := Reference{SkillID: id, File: fm.File, Dest: l.Dest, Pos: l.Pos, Target: res.Resolve(dir, dir, l.Dest)}
			idx.References = append(idx.References, r)
			// 存在を確かめる途中で読めなかったディレクトリは探索エラー（E008）として 1 回だけ記録する
			if e := r.Target.Err; e != nil && !readErrs[e.Path] {
				readErrs[e.Path] = true
				idx.ScanErrors = append(idx.ScanErrors, ScanError{File: e.Path, Kind: scanner.ErrUnreadable, Err: e.Err})
			}
		}
	}
	for _, f := range scan.Misplaced {
		idx.Misplaced = append(idx.Misplaced, path.Join(root, f))
	}
	for _, e := range scan.Errors {
		if f := filepath.ToSlash(e.Path); !readErrs[f] {
			idx.ScanErrors = append(idx.ScanErrors, ScanError{File: f, Kind: e.Kind, Err: e.Err})
		}
	}
	slices.SortFunc(idx.ScanErrors, func(a, b ScanError) int { return strings.Compare(a.File, b.File) })
	for _, l := range scan.Links {
		idx.Links = append(idx.Links, Link{Path: path.Join(root, l.Rel), Target: filepath.ToSlash(l.Target), OutsideRepo: l.OutsideRepo, Allowed: l.Allowed})
	}
	for _, d := range scan.Duplicates {
		idx.Duplicates = append(idx.Duplicates, Duplicate{Path: path.Join(root, d.Rel), Of: path.Join(root, d.Of)})
	}
	return idx
}

// declarations は frontmatter の依存宣言を要素ごとに並べる。空の要素と、同じキーの中の重複は除く。
func declarations(fm Frontmatter) []Declaration {
	var ds []Declaration
	for _, d := range fm.Fields.Deps {
		kind := DeclKind(strings.TrimPrefix(d.Key.Name, parser.DepsPrefix))
		seen := map[string]bool{}
		for _, it := range d.Items {
			if it.Name == "" || seen[it.Name] {
				continue
			}
			seen[it.Name] = true
			ds = append(ds, Declaration{SkillID: fm.SkillID, File: fm.File, Kind: kind, Name: it.Name, Pos: it.Pos})
		}
	}
	return ds
}

// countLines は行数を数える。最後の行が改行で終わっていなくても 1 行と数え、空のファイルは 0 行にする。
// 改行は LF で数えるので、CRLF も同じ行数になる。
func countLines(src []byte) int {
	n := bytes.Count(src, []byte("\n"))
	if len(src) > 0 && src[len(src)-1] != '\n' {
		n++
	}
	return n
}
