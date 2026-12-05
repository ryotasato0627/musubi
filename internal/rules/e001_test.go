package rules

import (
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

func TestE001_Frontmatter(t *testing.T) {
	root := fixtureRoot("frontmatter-e001")
	want := []index.Diagnostic{
		{RuleID: "E001", Severity: index.SeverityError, SkillID: root + "/invalid-yaml",
			Message:  "frontmatter の YAML が不正です（sequence end token ']' not found）",
			Location: &index.Location{File: root + "/invalid-yaml/SKILL.md", Line: 3, Column: 14}},
		{RuleID: "E001", Severity: index.SeverityError, SkillID: root + "/missing",
			Message:  "frontmatter がありません（1 行目を --- にしてください）",
			Location: &index.Location{File: root + "/missing/SKILL.md"}},
		{RuleID: "E001", Severity: index.SeverityError, SkillID: root + "/not-mapping",
			Message:  "frontmatter がキーと値のマップではありません",
			Location: &index.Location{File: root + "/not-mapping/SKILL.md", Line: 2, Column: 1}},
		{RuleID: "E001", Severity: index.SeverityError, SkillID: root + "/unclosed",
			Message:  "frontmatter が --- で閉じられていません",
			Location: &index.Location{File: root + "/unclosed/SKILL.md", Line: 1, Column: 1}},
	}
	idx := scanFixture(t, "frontmatter-e001")
	if got := diagnosticsOf(idx, "E001"); !reflect.DeepEqual(got, want) {
		t.Errorf("E001 =\n%+v\nwant\n%+v", got, want)
	}
	// frontmatter を読めない SKILL には、name と description の診断を重ねない。
	for _, id := range []string{"E002", "E005", "E006"} {
		if got := diagnosticsOf(idx, id); len(got) != 0 {
			t.Errorf("%s = %+v, want none", id, got)
		}
	}
}

func TestE001_NotReported(t *testing.T) {
	if got := diagnosticsOf(scanFixture(t, "scan-standard"), "E001"); len(got) != 0 {
		t.Errorf("E001 = %+v, want none", got)
	}
}
