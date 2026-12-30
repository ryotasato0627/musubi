package index

import (
	"bytes"
	"errors"
	"io/fs"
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
	// Documents は本文のリンクを調べたファイル（SKILL ファイルと、そこからリンクでたどれる同じ SKILL 内の .md。W002 の元）。
	// SkillID の昇順、同じ SKILL では SKILL ファイルを先頭に、たどった順（幅優先）。
	Documents []Document
	// References は Documents の本文のリンクと、その解決結果（F-04。E007・W004 の元）。SkillID の昇順、
	// 同じ SKILL では Documents の順、同じファイルでは書かれた順。
	References []Reference
	// ReferenceFiles は各 SKILL の references/ 以下の通常のファイル（I002 の元）。File の昇順。
	ReferenceFiles []ReferenceFile
}

// ReferenceFile は SKILL の references/ 以下にあるファイル 1 つ。
type ReferenceFile struct {
	SkillID string
	// File はファイルのパス（探索ルートを含む、/ 区切り）。
	File string
}

// Document は本文のリンクを調べたファイル 1 つ。
type Document struct {
	SkillID string
	// File はファイルのパス（探索ルートを含む、/ 区切り）。
	File string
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
		Root:           root,
		Skills:         make([]Skill, 0, len(scan.SkillDirs)),
		Misplaced:      make([]string, 0, len(scan.Misplaced)),
		ScanErrors:     make([]ScanError, 0, len(scan.Errors)),
		Links:          make([]Link, 0, len(scan.Links)),
		Duplicates:     make([]Duplicate, 0, len(scan.Duplicates)),
		Frontmatters:   make([]Frontmatter, 0, len(scan.SkillDirs)),
		Declarations:   []Declaration{},
		Documents:      []Document{},
		References:     []Reference{},
		ReferenceFiles: make([]ReferenceFile, 0, len(scan.ReferenceFiles)),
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
		b := linkWalker{idx: idx, res: res, root: root, scanRoot: scan.Root, skill: dir, readErrs: readErrs}
		b.walk(id, path.Join(dir, scan.SkillFile), src)
	}
	for _, f := range scan.ReferenceFiles {
		dir, _, _ := strings.Cut(f, "/")
		idx.ReferenceFiles = append(idx.ReferenceFiles, ReferenceFile{SkillID: path.Join(root, dir), File: path.Join(root, f)})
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

// linkWalker は SKILL 1 つの本文のリンクを、SKILL ファイルから同じ SKILL 内の .md へたどって集める（design.md 3 章）。
type linkWalker struct {
	idx      *Index
	res      *resolver.Resolver
	root     string // 探索ルート（/ 区切り）
	scanRoot string // 探索ルート（OS のパス）
	skill    string // SKILL のディレクトリ（探索ルートからの相対）
	readErrs map[string]bool
}

// walk は SKILL ファイル（探索ルートからの相対 rel、内容 src）から幅優先でリンクをたどる。
// たどるのは、同じ SKILL の中にあって存在する .md のうち、SKILL の中でシンボリックリンクを経由しない通常のファイルだけ。
// 循環していても 1 ファイル 1 回だけ読む。読めなかったファイルは探索エラー（E008）として記録し、続ける。
func (w *linkWalker) walk(id, rel string, src []byte) {
	seen := map[string]bool{rel: true}
	queue := []string{rel}
	for len(queue) > 0 {
		rel, queue = queue[0], queue[1:]
		file := path.Join(w.root, rel)
		if src == nil {
			var err error
			src, err = os.ReadFile(filepath.Join(w.scanRoot, filepath.FromSlash(rel)))
			if err != nil {
				w.recordErr(file, err)
				continue
			}
		}
		w.idx.Documents = append(w.idx.Documents, Document{SkillID: id, File: file})
		for _, l := range parser.ParseLinks(src) {
			r := Reference{SkillID: id, File: file, Dest: l.Dest, Pos: l.Pos, Target: w.res.Resolve(w.skill, path.Dir(rel), l.Dest)}
			w.idx.References = append(w.idx.References, r)
			// 存在を確かめる途中で読めなかったディレクトリは探索エラー（E008）として 1 回だけ記録する
			if e := r.Target.Err; e != nil {
				w.recordErr(e.Path, e.Err)
			}
			if next, ok := w.follow(r.Target); ok && !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
		src = nil
	}
}

// follow は、リンク先 t をたどるときに、その探索ルートからの相対パスを返す。
func (w *linkWalker) follow(t resolver.Result) (string, bool) {
	if t.Class != resolver.ClassSelf || !t.Exists || path.Ext(t.Path) != ".md" {
		return "", false
	}
	rel := t.Path
	if w.root != "." {
		rel = strings.TrimPrefix(t.Path, strings.TrimSuffix(w.root, "/")+"/")
	}
	inner := strings.TrimPrefix(rel, w.skill+"/")
	if inner == rel || !plainFile(filepath.Join(w.scanRoot, filepath.FromSlash(w.skill)), inner) {
		return "", false
	}
	return rel, true
}

func (w *linkWalker) recordErr(p string, err error) {
	if w.readErrs[p] {
		return
	}
	w.readErrs[p] = true
	w.idx.ScanErrors = append(w.idx.ScanErrors, ScanError{File: p, Kind: scanner.ErrUnreadable, Err: err})
}

// plainFile は SKILL のディレクトリ dir の中の inner（/ 区切り）が、シンボリックリンクを経由しない通常のファイルかを返す
// （SKILL の中のシンボリックリンクはたどらない。design.md 2 章）。
func plainFile(dir, inner string) bool {
	p := dir
	names := strings.Split(inner, "/")
	for i, name := range names {
		p = filepath.Join(p, name)
		fi, err := os.Lstat(p)
		if err != nil || fi.Mode()&fs.ModeSymlink != 0 {
			return false
		}
		if i == len(names)-1 {
			return fi.Mode().IsRegular()
		}
	}
	return false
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
