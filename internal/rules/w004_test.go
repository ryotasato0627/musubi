package rules

import (
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// W004: design.md 3 章の分類表のうち、自分の SKILL の外を指すもの（他 SKILL・どの SKILL でもない探索ルート内と
// リポジトリ内のパス・リポジトリ外・絶対パス）に出る。リンク先の存在は問わない。自分の SKILL の中・外部 URL・
// アンカーには出ない。.git を持つ一時ディレクトリをリポジトリにする（.git は testdata にコミットできない）。
func TestW004_Links(t *testing.T) {
	idx, repo := repoIndex(t, true, map[string]string{
		"README.md":                      "# repo\n",
		".claude/skills/shared/notes.md": "# notes\n",
		".claude/skills/b/SKILL.md":      skillMD("b", "d"),
		".claude/skills/a/SKILL.md": skillMD("a", "d") +
			"[self](SKILL.md) [url](https://example.com) [page](#x)\n" +
			"[other](../b/SKILL.md)\n" +
			"[shared](../shared/notes.md)\n" +
			"[readme](../../../README.md)\n" +
			"[missing](../../../MISSING.md)\n" +
			"[outside](../../../../outside.md)\n" +
			"[abs](/etc/hosts)\n",
	})
	file := repo + "/.claude/skills/a/SKILL.md"
	w004 := func(line int, msg string) index.Diagnostic {
		return index.Diagnostic{RuleID: "W004", Severity: index.SeverityWarn, SkillID: repo + "/.claude/skills/a",
			Message: msg, Location: &index.Location{File: file, Line: line, Column: 1}}
	}
	want := []index.Diagnostic{
		w004(7, "../b/SKILL.md を直接参照しています（他の SKILL b のファイルです。頼るなら deps.requires で宣言してください）"),
		w004(8, "../shared/notes.md を直接参照しています（どの SKILL にも属さないファイルです）"),
		w004(9, "../../../README.md を直接参照しています（どの SKILL にも属さないファイルです）"),
		w004(10, "../../../MISSING.md を直接参照しています（どの SKILL にも属さないファイルです）"),
		w004(11, "../../../../outside.md を直接参照しています（リポジトリの外のファイルです）"),
		w004(12, "/etc/hosts を直接参照しています（絶対パスです）"),
	}
	if got := diagnosticsOf(idx, "W004"); !reflect.DeepEqual(got, want) {
		t.Errorf("W004 =\n%+v\nwant\n%+v", got, want)
	}
	// 他の SKILL への参照は file-ref エッジとして IndexSnapshot に入る
	if got := Snapshot(idx, Options{}).Edges; len(got) != 1 || got[0].Kind != index.EdgeFileRef || got[0].ToName != "b" {
		t.Errorf("Edges = %+v, want one file-ref edge to b", got)
	}
}

// W004: .git が無ければ、探索ルートの外はリポジトリの外として扱う（ADR-0016）。
func TestW004_WithoutRepository(t *testing.T) {
	idx, _ := repoIndex(t, false, map[string]string{
		"README.md":                 "# repo\n",
		".claude/skills/a/SKILL.md": skillMD("a", "d") + "[readme](../../../README.md)\n",
	})
	got := diagnosticsOf(idx, "W004")
	if len(got) != 1 || got[0].Message != "../../../README.md を直接参照しています（リポジトリの外のファイルです）" {
		t.Errorf("W004 = %+v, want one outside the repository", got)
	}
}
