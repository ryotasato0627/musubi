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
	return idx
}
