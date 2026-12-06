package rules

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// skillMDLines は frontmatter を含めてちょうど n 行（最後は改行で終わる）の SKILL.md を返す。
func skillMDLines(name string, n int) string {
	head := skillMD(name, "d") // 5 行
	return head + strings.Repeat("line\n", n-strings.Count(head, "\n"))
}

// 境界値：500 行は出ず、501 行で W001。行数は frontmatter を含むファイル全体で数える。
func TestW001_LineCount(t *testing.T) {
	idx, root := tempIndex(t, map[string]string{
		"at-limit":   skillMDLines("at-limit", 500),
		"over-limit": skillMDLines("over-limit", 501),
		"short":      skillMD("short", "d"),
	})
	want := []index.Diagnostic{{RuleID: "W001", Severity: index.SeverityWarn, SkillID: root + "/over-limit",
		Message:  "SKILL.md が 500 行を超えています（501 行）",
		Location: &index.Location{File: root + "/over-limit/SKILL.md"}}}
	if got := diagnosticsOf(idx, "W001"); !reflect.DeepEqual(got, want) {
		t.Errorf("W001 =\n%+v\nwant\n%+v", got, want)
	}
}

// 最後の行が改行で終わらなくても 1 行と数える。
func TestW001_NoTrailingNewline(t *testing.T) {
	src := strings.TrimSuffix(skillMDLines("a", 501), "\n")
	idx, _ := tempIndex(t, map[string]string{"a": src})
	if got := diagnosticsOf(idx, "W001"); len(got) != 1 || got[0].Message != "SKILL.md が 500 行を超えています（501 行）" {
		t.Errorf("W001 = %+v, want one diagnostic for 501 lines", got)
	}
}

// frontmatter を読めない SKILL も行数は数える（E001 と W001 の両方が出る）。
func TestW001_InvalidFrontmatter(t *testing.T) {
	idx, _ := tempIndex(t, map[string]string{"a": strings.Repeat("line\n", 501)})
	if got := diagnosticsOf(idx, "W001"); len(got) != 1 {
		t.Errorf("W001 = %+v, want one", got)
	}
	if got := diagnosticsOf(idx, "E001"); len(got) != 1 {
		t.Errorf("E001 = %+v, want one", got)
	}
}

func TestW001_NotReported(t *testing.T) {
	if got := diagnosticsOf(scanFixture(t, "scan-standard"), "W001"); len(got) != 0 {
		t.Errorf("W001 = %+v, want none", got)
	}
}
