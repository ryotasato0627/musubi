package rules

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/scanner"
)

func scanFixture(t *testing.T, name string) *index.Index {
	t.Helper()
	root := filepath.Join("..", "..", "testdata", name, ".claude", "skills")
	res, err := scanner.Scan(root, scanner.Options{SkillFile: "SKILL.md"})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	return index.Build(res)
}

func TestW006_Misplaced(t *testing.T) {
	tests := []struct {
		name      string
		fixture   string
		wantFiles []string
	}{
		{name: "standard has none", fixture: "scan-standard", wantFiles: nil},
		{name: "root level", fixture: "scan-root-level", wantFiles: []string{"../../testdata/scan-root-level/.claude/skills/SKILL.md"}},
		{name: "nested two or more levels", fixture: "scan-nested", wantFiles: []string{
			"../../testdata/scan-nested/.claude/skills/internal/deep/er/SKILL.md",
			"../../testdata/scan-nested/.claude/skills/internal/security/SKILL.md",
		}},
		{name: "ignored nested file is not reported", fixture: "scan-gitignore", wantFiles: []string{
			"../../testdata/scan-gitignore/.claude/skills/group/visible/SKILL.md",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snap := Snapshot(scanFixture(t, tt.fixture), Options{})
			var files []string
			for _, d := range snap.Diagnostics {
				if d.RuleID != "W006" {
					continue
				}
				if d.Severity != index.SeverityWarn || d.SkillID != "" || d.Location == nil || d.Location.Line != 0 {
					t.Errorf("unexpected diagnostic: %+v", d)
					continue
				}
				files = append(files, d.Location.File)
			}
			if !reflect.DeepEqual(files, tt.wantFiles) {
				t.Errorf("W006 files = %q, want %q", files, tt.wantFiles)
			}
		})
	}
}

func TestW006_Message(t *testing.T) {
	idx := &index.Index{Root: ".claude/skills", Misplaced: []string{".claude/skills/SKILL.md"}}
	got := checkW006(Input{Index: idx})
	want := "標準配置外の SKILL.md のため SKILL として扱いません（.claude/skills/<name>/SKILL.md に置いてください）"
	if len(got) != 1 || got[0].Message != want {
		t.Errorf("checkW006 = %+v, want message %q", got, want)
	}
}
