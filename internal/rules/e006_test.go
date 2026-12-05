package rules

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

func TestE006_Description(t *testing.T) {
	root := fixtureRoot("frontmatter-e006")
	diag := func(skill, msg string, line, col int) index.Diagnostic {
		return index.Diagnostic{RuleID: "E006", Severity: index.SeverityError, SkillID: root + "/" + skill, Message: msg,
			Location: &index.Location{File: root + "/" + skill + "/SKILL.md", Line: line, Column: col}}
	}
	want := []index.Diagnostic{
		diag("blank", "description が空です", 3, 1),
		diag("empty", "description が空です", 3, 14),
		diag("no-description", "description がありません", 1, 1),
		diag("not-string", "description が文字列ではありません（[a, b]）", 3, 14),
	}
	if got := diagnosticsOf(scanFixture(t, "frontmatter-e006"), "E006"); !reflect.DeepEqual(got, want) {
		t.Errorf("E006 =\n%+v\nwant\n%+v", got, want)
	}
}

func TestE006_NotReported(t *testing.T) {
	if got := diagnosticsOf(scanFixture(t, "scan-standard"), "E006"); len(got) != 0 {
		t.Errorf("E006 = %+v, want none", got)
	}
}

// 境界値：1024 文字は通り、1025 文字は E006。文字数はバイト数ではなく文字で数える。
func TestE006_DescriptionLength(t *testing.T) {
	idx, root := tempIndex(t, map[string]string{
		"ascii-1024":    skillMD("ascii-1024", strings.Repeat("a", 1024)),
		"ascii-1025":    skillMD("ascii-1025", strings.Repeat("a", 1025)),
		"japanese-1024": skillMD("japanese-1024", strings.Repeat("あ", 1024)),
		"japanese-1025": skillMD("japanese-1025", strings.Repeat("あ", 1025)),
		"one-char":      skillMD("one-char", "a"),
	})
	var got []string
	for _, d := range diagnosticsOf(idx, "E006") {
		got = append(got, strings.TrimPrefix(d.SkillID, root+"/")+": "+d.Message)
	}
	want := []string{
		"ascii-1025: description が 1024 文字を超えています（1025 文字）",
		"japanese-1025: description が 1024 文字を超えています（1025 文字）",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("E006 = %q, want %q", got, want)
	}
}
