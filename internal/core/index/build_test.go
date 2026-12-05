package index

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/scanner"
)

var errBoom = errors.New("boom")

func TestF01_Build(t *testing.T) {
	scan := scanner.Result{
		Root:      filepath.Join("repo", ".claude", "skills"),
		SkillDirs: []string{"alpha", "beta"},
		Misplaced: []string{"SKILL.md", "group/x/SKILL.md"},
		Errors:    []scanner.ScanError{{Path: filepath.Join("repo", ".claude", "skills", "locked"), Kind: scanner.ErrUnreadable, Err: errBoom}},
		Links: []scanner.Link{
			{Rel: "beta", Target: filepath.Join(string(filepath.Separator)+"shared", "beta"), OutsideRepo: true, Allowed: true},
			{Rel: "gamma", Target: filepath.Join(string(filepath.Separator)+"repo", "alpha")},
		},
		Duplicates: []scanner.Duplicate{{Rel: "gamma", Of: "alpha"}},
	}
	got := Build(scan)
	want := &Index{
		Root: "repo/.claude/skills",
		Skills: []Skill{
			{ID: "repo/.claude/skills/alpha", Name: "alpha", Dir: "repo/.claude/skills/alpha", Root: "repo/.claude/skills"},
			{ID: "repo/.claude/skills/beta", Name: "beta", Dir: "repo/.claude/skills/beta", Root: "repo/.claude/skills"},
		},
		Misplaced:  []string{"repo/.claude/skills/SKILL.md", "repo/.claude/skills/group/x/SKILL.md"},
		ScanErrors: []ScanError{{File: "repo/.claude/skills/locked", Kind: scanner.ErrUnreadable, Err: errBoom}},
		Links: []Link{
			{Path: "repo/.claude/skills/beta", Target: "/shared/beta", OutsideRepo: true, Allowed: true},
			{Path: "repo/.claude/skills/gamma", Target: "/repo/alpha"},
		},
		Duplicates: []Duplicate{{Path: "repo/.claude/skills/gamma", Of: "repo/.claude/skills/alpha"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build = %+v, want %+v", got, want)
	}
}
