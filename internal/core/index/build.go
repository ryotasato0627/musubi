package index

import (
	"path"
	"path/filepath"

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

// Build は走査の結果から Index を作る。
func Build(scan scanner.Result) *Index {
	root := filepath.ToSlash(scan.Root)
	idx := &Index{
		Root:       root,
		Skills:     make([]Skill, 0, len(scan.SkillDirs)),
		Misplaced:  make([]string, 0, len(scan.Misplaced)),
		ScanErrors: make([]ScanError, 0, len(scan.Errors)),
		Links:      make([]Link, 0, len(scan.Links)),
		Duplicates: make([]Duplicate, 0, len(scan.Duplicates)),
	}
	for _, dir := range scan.SkillDirs {
		id := path.Join(root, dir)
		idx.Skills = append(idx.Skills, Skill{ID: id, Name: path.Base(dir), Dir: id, Root: root})
	}
	for _, f := range scan.Misplaced {
		idx.Misplaced = append(idx.Misplaced, path.Join(root, f))
	}
	for _, e := range scan.Errors {
		idx.ScanErrors = append(idx.ScanErrors, ScanError{File: filepath.ToSlash(e.Path), Kind: e.Kind, Err: e.Err})
	}
	for _, l := range scan.Links {
		idx.Links = append(idx.Links, Link{Path: path.Join(root, l.Rel), Target: filepath.ToSlash(l.Target), OutsideRepo: l.OutsideRepo, Allowed: l.Allowed})
	}
	for _, d := range scan.Duplicates {
		idx.Duplicates = append(idx.Duplicates, Duplicate{Path: path.Join(root, d.Rel), Of: path.Join(root, d.Of)})
	}
	return idx
}
