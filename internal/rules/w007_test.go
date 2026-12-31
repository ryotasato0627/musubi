package rules

import (
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

func TestW007_OutsideRepository(t *testing.T) {
	idx := &index.Index{
		Skills: []index.Skill{{ID: "r/ext"}, {ID: "r/in-repo"}, {ID: "r/ok"}},
		Links: []index.Link{
			{Path: "r/dup", Target: "/outside/ext", OutsideRepo: true}, // 二重検出で除いたリンク
			{Path: "r/ext", Target: "/outside/ext", OutsideRepo: true},
			{Path: "r/in-repo", Target: "/repo/shared/in-repo"},
			{Path: "r/ok", Target: "/outside/allowed/ok", OutsideRepo: true, Allowed: true},
		},
	}
	msg := "SKILL へのシンボリックリンクがリポジトリ外の /outside/ext を指しています（意図したリンク先なら [symlinks].allowed_targets に追加してください）"
	want := []Finding{
		{Message: msg, Location: &index.Location{File: "r/dup"}},
		{SkillID: "r/ext", Message: msg, Location: &index.Location{File: "r/ext"}},
	}
	if got := checkW007(Input{Index: idx}); !reflect.DeepEqual(got, want) {
		t.Errorf("checkW007 = %+v, want %+v", got, want)
	}
	if got := checkW007(Input{Index: &index.Index{}}); len(got) != 0 {
		t.Errorf("checkW007 (no links) = %+v, want none", got)
	}
}

func TestW007_Snapshot(t *testing.T) {
	snap := Snapshot(&index.Index{Links: []index.Link{{Path: "r/ext", Target: "/x", OutsideRepo: true}}}, Options{})
	if len(snap.Diagnostics) != 1 {
		t.Fatalf("Diagnostics = %+v, want 1", snap.Diagnostics)
	}
	if d := snap.Diagnostics[0]; d.RuleID != "W007" || d.Severity != index.SeverityWarn || d.Location.Line != 0 {
		t.Errorf("diagnostic = %+v", d)
	}
}
