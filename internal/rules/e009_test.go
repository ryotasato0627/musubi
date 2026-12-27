package rules

import (
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

func TestE009_DepsDeclaration(t *testing.T) {
	root := fixtureRoot("deps-e009")
	loc := func(skill string, line, col int) index.Location {
		return index.Location{File: root + "/" + skill + "/SKILL.md", Line: line, Column: col}
	}
	diag := func(skill, msg string, line, col int, related ...index.Location) index.Diagnostic {
		l := loc(skill, line, col)
		return index.Diagnostic{RuleID: "E009", Severity: index.SeverityError, SkillID: root + "/" + skill, Message: msg,
			Location: &l, Related: related}
	}
	unknown := "は未知の依存宣言です（deps.requires・deps.related・deps.ignore のいずれかにしてください）"
	want := []index.Diagnostic{
		// 重複は 2 回目以降の要素ごとに 1 件。最初の要素を関連位置にする
		diag("duplicate", `deps.requires で "alpha" が重複しています`, 5, 32, loc("duplicate", 5, 19)),
		diag("duplicate", `deps.requires で "alpha" が重複しています`, 5, 39, loc("duplicate", 5, 19)),
		// 空の要素は要素ごとに 1 件。位置はカンマの直後
		diag("empty-item", "deps.requires に空の要素があります", 5, 25),
		diag("empty-item", "deps.related に空の要素があります", 6, 23),
		// 空文字列・空白だけ・null は「空」
		diag("empty", "deps.requires の値が空です", 5, 18),
		diag("empty", "deps.related の値が空です", 6, 17),
		diag("empty", "deps.ignore の値が空です", 7, 3),
		diag("not-map", "metadata が文字列→文字列のマップではありません（deps.requires: alpha）", 4, 11),
		diag("not-string", `metadata の "version" の値が文字列ではありません（1.0）`, 5, 12),
		diag("not-string", `metadata の "deps.requires" の値が文字列ではありません（[alpha, beta]）`, 6, 18),
		diag("not-string", `metadata の "owner" の値が文字列ではありません（null）`, 7, 3),
		diag("not-string", "metadata のキー 1 が文字列ではありません", 8, 3),
		diag("unknown-key", `metadata のキー "deps.require" `+unknown, 5, 3),
		diag("unknown-key", `metadata のキー "deps." `+unknown, 6, 3),
	}
	if got := diagnosticsOf(scanFixture(t, "deps-e009"), "E009"); !reflect.DeepEqual(got, want) {
		t.Errorf("E009 =\n%+v\nwant\n%+v", got, want)
	}
}

// 前後の空白は取り除いてから比べる。deps. で始まらないキー（Deps.requires など）と、値の無い metadata は対象外。
func TestE009_NotReported(t *testing.T) {
	for _, fixture := range []string{"scan-standard", "frontmatter-w003"} {
		if got := diagnosticsOf(scanFixture(t, fixture), "E009"); len(got) != 0 {
			t.Errorf("%s: E009 = %+v, want none", fixture, got)
		}
	}
	for _, d := range diagnosticsOf(scanFixture(t, "deps-e009"), "E009") {
		switch d.SkillID {
		case fixtureRoot("deps-e009") + "/valid", fixtureRoot("deps-e009") + "/null-metadata":
			t.Errorf("E009 = %+v, want none for %s", d, d.SkillID)
		}
	}
}

// 境界値：1 要素・空白入りの要素は通り、末尾のカンマ 1 つで E009。大文字小文字が違う名前は重複にしない。
func TestE009_Boundary(t *testing.T) {
	md := func(name, deps string) string {
		return "---\nname: " + name + "\ndescription: d\nmetadata:\n  deps.requires: \"" + deps + "\"\n---\n"
	}
	idx, root := tempIndex(t, map[string]string{
		"one":      md("one", "a"),
		"spaces":   md("spaces", " \ta\t , b "),
		"case":     md("case", "a,A"),
		"trailing": md("trailing", "a,"),
		"comma":    md("comma", ","),
	})
	var got []string
	for _, d := range diagnosticsOf(idx, "E009") {
		got = append(got, d.SkillID[len(root)+1:]+": "+d.Message)
	}
	want := []string{
		"comma: deps.requires に空の要素があります",
		"comma: deps.requires に空の要素があります",
		"trailing: deps.requires に空の要素があります",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("E009 = %q, want %q", got, want)
	}
}
