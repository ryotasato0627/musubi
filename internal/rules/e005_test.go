package rules

import (
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// 同じ name のまとまりごとに 1 件。主な位置は ID が最小の SKILL、他は関連位置。
func TestE005_DuplicateName(t *testing.T) {
	root := fixtureRoot("frontmatter-e005")
	loc := func(skill string) index.Location {
		return index.Location{File: root + "/" + skill + "/SKILL.md", Line: 2, Column: 7}
	}
	alpha := loc("alpha")
	want := []index.Diagnostic{{
		RuleID: "E005", Severity: index.SeverityError, SkillID: root + "/alpha",
		Message:  `name "alpha" が 3 個の SKILL で重複しています（` + root + "/alpha, " + root + "/beta, " + root + "/gamma）",
		Location: &alpha,
		Related:  []index.Location{loc("beta"), loc("gamma")},
	}}
	idx := scanFixture(t, "frontmatter-e005")
	if got := diagnosticsOf(idx, "E005"); !reflect.DeepEqual(got, want) {
		t.Errorf("E005 =\n%+v\nwant\n%+v", got, want)
	}
	// 重複したものは name とディレクトリ名も一致しないので、E002 も出る。
	if got := diagnosticsOf(idx, "E002"); len(got) != 2 {
		t.Errorf("E002 = %+v, want 2 (beta, gamma)", got)
	}
}

func TestE005_NotReported(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{name: "distinct names", files: map[string]string{"a": skillMD("a", "d"), "b": skillMD("b", "d")}},
		// 境界：大文字小文字だけが違う name は別の name（E002 にはなる）。
		{name: "case differs", files: map[string]string{"a": skillMD("a", "d"), "b": skillMD("A", "d")}},
		// name が無い・文字列でないものは重複として数えない（E002 で報告する）。
		{name: "missing names", files: map[string]string{"a": "---\ndescription: d\n---\n", "b": "---\ndescription: d\n---\n"}},
		{name: "null names", files: map[string]string{"a": skillMD("", "d"), "b": skillMD("", "d")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idx, _ := tempIndex(t, tt.files)
			if got := diagnosticsOf(idx, "E005"); len(got) != 0 {
				t.Errorf("E005 = %+v, want none", got)
			}
		})
	}
}

// 境界：2 個で重複になる。
func TestE005_TwoSkills(t *testing.T) {
	idx, root := tempIndex(t, map[string]string{"a": skillMD("a", "d"), "b": skillMD("a", "d")})
	got := diagnosticsOf(idx, "E005")
	if len(got) != 1 || got[0].SkillID != root+"/a" || len(got[0].Related) != 1 || got[0].Related[0].File != root+"/b/SKILL.md" {
		t.Errorf("E005 = %+v, want one diagnostic on a with b related", got)
	}
}
