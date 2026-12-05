package render

import (
	"bytes"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

func TestF04_Diagnostics_Table(t *testing.T) {
	snap := index.IndexSnapshot{
		Skills: []index.Skill{{ID: ".claude/skills/api-review", Name: "api-review"}},
		Diagnostics: []index.Diagnostic{
			{RuleID: "E003", Severity: index.SeverityError, SkillID: ".claude/skills/api-review", Message: "requires \"x\" が見つかりません"},
			{RuleID: "W006", Severity: index.SeverityWarn, Message: "標準配置外\nです", Location: &index.Location{File: ".claude/skills/SKILL.md"}},
			{RuleID: "W004", Severity: index.SeverityWarn, Message: "m", Location: &index.Location{File: "a.md", Line: 3}},
			{RuleID: "I002", Severity: index.SeverityInfo, Message: "n"},
		},
	}
	var buf bytes.Buffer
	if err := Diagnostics(&buf, snap); err != nil {
		t.Fatal(err)
	}
	want := `error  E003  api-review               requires "x" が見つかりません
warn   W006  .claude/skills/SKILL.md  標準配置外 です
warn   W004  a.md:3                   m
info   I002  -                        n
1 error, 2 warnings, 1 info
`
	if buf.String() != want {
		t.Errorf("got\n%s\nwant\n%s", buf.String(), want)
	}
}

func TestF04_Summary(t *testing.T) {
	tests := []struct {
		name  string
		diags []index.Diagnostic
		want  string
	}{
		{name: "none", diags: nil, want: "0 errors, 0 warnings"},
		{name: "plural", diags: []index.Diagnostic{
			{Severity: index.SeverityError}, {Severity: index.SeverityError},
			{Severity: index.SeverityWarn},
		}, want: "2 errors, 1 warning"},
		{name: "info", diags: []index.Diagnostic{{Severity: index.SeverityInfo}, {Severity: index.SeverityInfo}}, want: "0 errors, 0 warnings, 2 infos"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Summary(tt.diags); got != tt.want {
				t.Errorf("Summary = %q, want %q", got, tt.want)
			}
		})
	}
}
