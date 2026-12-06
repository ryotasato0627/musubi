package rules

import (
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/adapters/claude"
	"github.com/ryotasato0627/musubi/internal/core/index"
)

// 許可リスト外の最上位キーごとに 1 件、位置はキー。大文字小文字は区別する。
// claude-code プロファイルのキー・metadata の中のキー・frontmatter を読めない SKILL（E001）には出さない。
func TestW003_UnknownKey(t *testing.T) {
	root := fixtureRoot("frontmatter-w003")
	diag := func(key string, line int) index.Diagnostic {
		return index.Diagnostic{RuleID: "W003", Severity: index.SeverityWarn, SkillID: root + "/unknown",
			Message:  `frontmatter のキー "` + key + `" は claude-code プロファイルで許可されていません（独自の情報は metadata の下に書いてください）`,
			Location: &index.Location{File: root + "/unknown/SKILL.md", Line: line, Column: 1}}
	}
	want := []index.Diagnostic{diag("version", 4), diag("Name", 5), diag("tags", 6)}
	idx := scanFixture(t, "frontmatter-w003")
	if got := diagnosticsOf(idx, "W003"); !reflect.DeepEqual(got, want) {
		t.Errorf("W003 =\n%+v\nwant\n%+v", got, want)
	}
	if got := diagnosticsOf(idx, "E001"); len(got) != 1 || got[0].SkillID != root+"/broken" {
		t.Errorf("E001 = %+v, want one for broken", got)
	}
}

func TestW003_NotReported(t *testing.T) {
	if got := diagnosticsOf(scanFixture(t, "scan-standard"), "W003"); len(got) != 0 {
		t.Errorf("W003 = %+v, want none", got)
	}
}

// claude-code プロファイルのキーはすべて許可する。
func TestW003_ProfileKeys(t *testing.T) {
	src := "---\n"
	for _, k := range claude.FrontmatterKeys() {
		src += k + ": x\n"
	}
	src += "---\n"
	idx, _ := tempIndex(t, map[string]string{"x": src})
	if got := diagnosticsOf(idx, "W003"); len(got) != 0 {
		t.Errorf("W003 = %+v, want none", got)
	}
}
