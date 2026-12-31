package rules

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/scanner"
)

// E007: 探索ルートの中を指すリンクで、リンク先が無いもの・大文字小文字だけが違うものに出る。
// 外部 URL・アンカー・コード・HTML コメント・存在するリポジトリ内のファイル・絶対パスには出ない（testdata/links-e007）。
func TestE007_Links(t *testing.T) {
	root := fixtureRoot("links-e007")
	file := root + "/alpha/SKILL.md"
	e007 := func(line, col int, msg string) index.Diagnostic {
		return index.Diagnostic{RuleID: "E007", Severity: index.SeverityError, SkillID: root + "/alpha",
			Message: msg, Location: &index.Location{File: file, Line: line, Column: col}}
	}
	want := []index.Diagnostic{
		e007(31, 3, "リンク先のファイルがありません（references/missing.md）"),
		e007(32, 3, "リンク先のファイルがありません（references/checklist.MD。大文字小文字が実ファイル名 "+root+"/alpha/references/checklist.md と一致しません）"),
		e007(33, 3, "リンク先のファイルがありません（References/checklist.md。大文字小文字が実ファイル名 "+root+"/alpha/references/checklist.md と一致しません）"),
		e007(34, 3, "リンク先のファイルがありません（references/ref-missing.md）"),
		e007(35, 3, "リンク先のファイルがありません（assets/missing.png）"),
		e007(36, 3, "リンク先のファイルがありません（SKILL.md/x.md）"),
		e007(37, 3, "リンク先のファイルがありません（../beta/references/missing.md）"),
		e007(38, 3, "リンク先のファイルがありません（../Beta/references/x.md。大文字小文字が実ファイル名 "+root+"/beta/references/x.md と一致しません）"),
		e007(39, 3, "リンク先のファイルがありません（../shared/missing.md）"),
	}
	if got := diagnosticsOf(scanFixture(t, "links-e007"), "E007"); !reflect.DeepEqual(got, want) {
		t.Errorf("E007 =\n%+v\nwant\n%+v", got, want)
	}
}

// E007: 探索ルートの外でも、リポジトリの中を指すリンクは存在を確かめる。リポジトリの外は確かめない。
// .git が無ければ探索ルートの外はリポジトリの外になる（design.md 3 章、ADR-0016）。
func TestE007_RepoRange(t *testing.T) {
	files := map[string]string{
		"README.md": "# repo\n",
		".claude/skills/a/SKILL.md": skillMD("a", "d") +
			"[readme](../../../README.md) [missing](../../../MISSING.md) [outside](../../../../outside.md)\n",
	}
	idx, repo := repoIndex(t, true, files)
	want := []index.Diagnostic{{RuleID: "E007", Severity: index.SeverityError, SkillID: repo + "/.claude/skills/a",
		Message:  "リンク先のファイルがありません（../../../MISSING.md）",
		Location: &index.Location{File: repo + "/.claude/skills/a/SKILL.md", Line: 6, Column: 30}}}
	if got := diagnosticsOf(idx, "E007"); !reflect.DeepEqual(got, want) {
		t.Errorf("E007 =\n%+v\nwant\n%+v", got, want)
	}
	idx, _ = repoIndex(t, false, files)
	if got := diagnosticsOf(idx, "E007"); len(got) != 0 {
		t.Errorf("E007 (without .git) = %+v, want none", got)
	}
}

// E007 は、リンクの無い SKILL・リンク先がすべて存在する SKILL には出ない。
func TestE007_NotReported(t *testing.T) {
	idx, _ := tempIndex(t, map[string]string{
		"a": skillMD("a", "d") + "[self](SKILL.md) [other](../b/SKILL.md) [page](#x) [url](https://example.com/x.md)\n",
		"b": skillMD("b", "d"),
	})
	if got := diagnosticsOf(idx, "E007"); len(got) != 0 {
		t.Errorf("E007 = %+v, want none", got)
	}
	if got := diagnosticsOf(scanFixture(t, "scan-standard"), "E007"); len(got) != 0 {
		t.Errorf("E007 (scan-standard) = %+v, want none", got)
	}
}

// frontmatter が読めない SKILL でも本文のリンクは確かめる（E001 と E007 の両方が出る）。
func TestE007_InvalidFrontmatter(t *testing.T) {
	idx, _ := tempIndex(t, map[string]string{"a": "---\nname: [\n---\n[x](missing.md)\n"})
	if got := diagnosticsOf(idx, "E007"); len(got) != 1 || got[0].Location.Line != 4 {
		t.Errorf("E007 = %+v, want one at line 4", got)
	}
	if got := diagnosticsOf(idx, "E001"); len(got) != 1 {
		t.Errorf("E001 = %+v, want one", got)
	}
}

// 存在を確かめる途中で読めないディレクトリは E007 にせず、E008 を 1 件だけ出す（同じディレクトリへのリンクが複数でも）。
func TestE007_UnreadableIsE008(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("Windows と root では読めないディレクトリを作れない")
	}
	dir := t.TempDir()
	locked := filepath.Join(dir, "a", "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	src := skillMD("a", "d") + "[x](locked/x.md) [y](locked/y.md)\n"
	if err := os.WriteFile(filepath.Join(dir, "a", "SKILL.md"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	res, err := scanner.Scan(dir, scanner.Options{SkillFile: "SKILL.md"})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	idx, root := index.Build(res), filepath.ToSlash(dir)
	if got := diagnosticsOf(idx, "E007"); len(got) != 0 {
		t.Errorf("E007 = %+v, want none", got)
	}
	got := diagnosticsOf(idx, "E008")
	if len(got) != 1 || got[0].Location.File != root+"/a/locked" {
		t.Errorf("E008 = %+v, want one for %s/a/locked", got, root)
	}
}

// E007・W004: SKILL.md からリンクでたどれる同じ SKILL 内の .md のリンクも調べ、位置はその .md の行・列にする（D15）。
// SKILL.md からたどれない .md の中のリンクは調べない。
func TestE007_FollowedMarkdown(t *testing.T) {
	idx, repo := repoIndex(t, true, map[string]string{
		".claude/skills/a/SKILL.md":            skillMD("a", "d") + "[guide](references/guide.md)\n",
		".claude/skills/a/references/guide.md": "# guide\n\n[gone](gone.md) [shared](../../shared/x.md)\n",
		".claude/skills/a/draft.md":            "[never](never.md) [abs](/etc/hosts)\n",
		".claude/skills/shared/x.md":           "# x\n",
	})
	file := repo + "/.claude/skills/a/references/guide.md"
	if got := diagnosticsOf(idx, "E007"); len(got) != 1 || got[0].Message != "リンク先のファイルがありません（gone.md）" ||
		*got[0].Location != (index.Location{File: file, Line: 3, Column: 1}) {
		t.Errorf("E007 = %+v, want one at %s:3:1", got, file)
	}
	if got := diagnosticsOf(idx, "W004"); len(got) != 1 || *got[0].Location != (index.Location{File: file, Line: 3, Column: 17}) {
		t.Errorf("W004 = %+v, want one at %s:3:17", got, file)
	}
}
