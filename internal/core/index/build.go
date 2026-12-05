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
}

// Build は走査の結果から Index を作る。
func Build(scan scanner.Result) *Index {
	root := filepath.ToSlash(scan.Root)
	idx := &Index{Root: root, Skills: make([]Skill, 0, len(scan.SkillDirs)), Misplaced: make([]string, 0, len(scan.Misplaced))}
	for _, dir := range scan.SkillDirs {
		id := path.Join(root, dir)
		idx.Skills = append(idx.Skills, Skill{ID: id, Name: path.Base(dir), Dir: id, Root: root})
	}
	for _, f := range scan.Misplaced {
		idx.Misplaced = append(idx.Misplaced, path.Join(root, f))
	}
	return idx
}
