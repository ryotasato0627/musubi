package rules

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

func TestE002_Name(t *testing.T) {
	root := fixtureRoot("frontmatter-e002")
	diag := func(skill, msg string, line, col int) index.Diagnostic {
		return index.Diagnostic{RuleID: "E002", Severity: index.SeverityError, SkillID: root + "/" + skill, Message: msg,
			Location: &index.Location{File: root + "/" + skill + "/SKILL.md", Line: line, Column: col}}
	}
	want := []index.Diagnostic{
		diag("double--hyphen", `name "double--hyphen" にハイフンを続けて使えません`, 2, 7),
		diag("edge-hyphen", `name "-edge-hyphen" の先頭と末尾にはハイフンを使えません`, 2, 7),
		diag("mismatch", `name "other-name" がディレクトリ名 "mismatch" と一致しません`, 2, 7),
		diag("no-name", "name がありません", 1, 1),
		diag("upper", `name "Upper" に使えるのは小文字英数字とハイフンだけです`, 2, 7),
	}
	if got := diagnosticsOf(scanFixture(t, "frontmatter-e002"), "E002"); !reflect.DeepEqual(got, want) {
		t.Errorf("E002 =\n%+v\nwant\n%+v", got, want)
	}
}

func TestE002_NotReported(t *testing.T) {
	if got := diagnosticsOf(scanFixture(t, "scan-standard"), "E002"); len(got) != 0 {
		t.Errorf("E002 = %+v, want none", got)
	}
}

// 境界値：64 文字は通り、65 文字は E002。ディレクトリ名も同じ長さにして、不一致と区別する。
func TestE002_NameLength(t *testing.T) {
	name64 := strings.Repeat("a", 64)
	name65 := strings.Repeat("b", 65)
	idx, root := tempIndex(t, map[string]string{
		name64: skillMD(name64, "64 文字"),
		name65: skillMD(name65, "65 文字"),
	})
	want := []index.Diagnostic{{RuleID: "E002", Severity: index.SeverityError, SkillID: root + "/" + name65,
		Message:  "name が 64 文字を超えています（65 文字）",
		Location: &index.Location{File: root + "/" + name65 + "/SKILL.md", Line: 2, Column: 7}}}
	if got := diagnosticsOf(idx, "E002"); !reflect.DeepEqual(got, want) {
		t.Errorf("E002 =\n%+v\nwant\n%+v", got, want)
	}
}

func TestE002_Message(t *testing.T) {
	tests := []struct {
		name string
		src  string
		dir  string
		want string
	}{
		{name: "valid", src: "a-1", dir: "a-1"},
		{name: "single char", src: "a", dir: "a"},
		{name: "digits only", src: "'123'", dir: "123"},
		{name: "null", src: "", dir: "x", want: "name が空です"},
		{name: "empty string", src: `""`, dir: "x", want: "name が空です"},
		{name: "number", src: "123", dir: "123", want: "name が文字列ではありません（123）"},
		{name: "underscore", src: "a_b", dir: "a_b", want: `name "a_b" に使えるのは小文字英数字とハイフンだけです`},
		{name: "non-ascii", src: "スキル", dir: "スキル", want: `name "スキル" に使えるのは小文字英数字とハイフンだけです`},
		{name: "trailing hyphen", src: "a-", dir: "a-", want: `name "a-" の先頭と末尾にはハイフンを使えません`},
		{name: "case mismatch with dir", src: "abc", dir: "ABC", want: `name "abc" がディレクトリ名 "ABC" と一致しません`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idx, _ := tempIndex(t, map[string]string{tt.dir: "---\nname: " + tt.src + "\ndescription: d\n---\n"})
			got := diagnosticsOf(idx, "E002")
			if tt.want == "" {
				if len(got) != 0 {
					t.Errorf("E002 = %+v, want none", got)
				}
				return
			}
			if len(got) != 1 || got[0].Message != tt.want {
				t.Errorf("E002 = %+v, want message %q", got, tt.want)
			}
		})
	}
}
