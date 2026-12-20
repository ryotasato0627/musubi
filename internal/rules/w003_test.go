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

// extra_keys（ADR-0027）に書いたキーは W003 にしない。書いていないキーは従来どおり W003。
// 照合は大文字小文字を区別する（"name" を足しても "Name" は許可しない）。extra_keys が空・未指定なら従来と同じ結果。
func TestW003_ExtraKeys(t *testing.T) {
	root := fixtureRoot("frontmatter-w003")
	diag := func(key string, line int) index.Diagnostic {
		return index.Diagnostic{RuleID: "W003", Severity: index.SeverityWarn, SkillID: root + "/unknown",
			Message:  `frontmatter のキー "` + key + `" は claude-code プロファイルで許可されていません（独自の情報は metadata の下に書いてください）`,
			Location: &index.Location{File: root + "/unknown/SKILL.md", Line: line, Column: 1}}
	}
	all := []index.Diagnostic{diag("version", 4), diag("Name", 5), diag("tags", 6)}
	tests := []struct {
		name  string
		extra []string
		want  []index.Diagnostic
	}{
		{"nil", nil, all},
		{"empty", []string{}, all},
		{"one key", []string{"version"}, []index.Diagnostic{diag("Name", 5), diag("tags", 6)}},
		{"several keys", []string{"tags", "version"}, []index.Diagnostic{diag("Name", 5)}},
		{"case sensitive", []string{"name", "VERSION"}, all},
		{"all keys", []string{"version", "Name", "tags"}, nil},
		{"unused key", []string{"owner"}, all},
	}
	idx := scanFixture(t, "frontmatter-w003")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := diagnosticsWith(idx, Options{ExtraKeys: tt.extra}, "W003"); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("W003 =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

// extra_keys は最上位のキーだけに効く。metadata の中のキーはもともと W003 の対象外で、extra_keys があっても変わらない。
// extra_keys に metadata の中のキーと同じ名前を書いても、最上位の同名キーを許可するだけ。
func TestW003_ExtraKeys_MetadataUnaffected(t *testing.T) {
	src := "---\nname: m\ndescription: d\nowner: me\nmetadata:\n  owner: me\n  version: \"1\"\n---\n"
	idx, root := tempIndex(t, map[string]string{"m": src})
	got := diagnosticsWith(idx, Options{ExtraKeys: []string{"version"}}, "W003")
	want := []index.Diagnostic{{RuleID: "W003", Severity: index.SeverityWarn, SkillID: root + "/m",
		Message:  `frontmatter のキー "owner" は claude-code プロファイルで許可されていません（独自の情報は metadata の下に書いてください）`,
		Location: &index.Location{File: root + "/m/SKILL.md", Line: 4, Column: 1}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("W003 =\n%+v\nwant\n%+v", got, want)
	}
}
