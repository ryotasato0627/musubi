package resolver

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

// fixture は testdata/links-e007 の探索ルート（/ 区切り）。
const fixture = "../../../testdata/links-e007/.claude/skills"

// F-04: design.md 3 章の正規化の 5 手順と分類表。alpha の SKILL ファイルからのリンクとして解決する。
// リポジトリのルートは探索ルートと同じとする（.git が無いとき）。探索ルートの外はリポジトリの外になる。
func TestF04_Resolve(t *testing.T) {
	r := New(fixture, ".", []string{"alpha", "beta"})
	in := func(p string) string { return fixture + "/" + p }
	tests := []struct {
		name string
		dest string
		want Result
	}{
		// 分類表：外部 URL・ページ内アンカーは検証しない
		{"external https", "https://example.com/missing.md", Result{Class: ClassExternal}},
		{"external mailto", "mailto:someone@example.com", Result{Class: ClassExternal}},
		{"external scheme-relative", "//example.com/x.md", Result{Class: ClassExternal}},
		{"anchor", "#usage", Result{Class: ClassAnchor}},
		{"query only", "?v=1", Result{Class: ClassAnchor}},
		{"empty", "", Result{Class: ClassAnchor}},
		// 分類表：SKILL 内の相対パス
		{"self exists", "references/checklist.md", Result{Class: ClassSelf, Path: in("alpha/references/checklist.md"), Skill: "alpha", Exists: true}},
		{"self dot prefix", "./references/checklist.md", Result{Class: ClassSelf, Path: in("alpha/references/checklist.md"), Skill: "alpha", Exists: true}},
		{"self directory", "references/", Result{Class: ClassSelf, Path: in("alpha/references"), Skill: "alpha", Exists: true}},
		{"self missing", "references/missing.md", Result{Class: ClassSelf, Path: in("alpha/references/missing.md"), Skill: "alpha"}},
		// 手順 1：`#` 以降と `?` 以降を取り除く
		{"step1 anchor", "references/checklist.md#usage", Result{Class: ClassSelf, Path: in("alpha/references/checklist.md"), Skill: "alpha", Exists: true}},
		{"step1 query and anchor", "references/checklist.md?v=1#usage", Result{Class: ClassSelf, Path: in("alpha/references/checklist.md"), Skill: "alpha", Exists: true}},
		{"step1 anchor before query", "references/checklist.md#a?b", Result{Class: ClassSelf, Path: in("alpha/references/checklist.md"), Skill: "alpha", Exists: true}},
		// 手順 2：URL エンコードを戻す。戻せないものは書かれたまま
		{"step2 decoded", "references/with%20space.md", Result{Class: ClassSelf, Path: in("alpha/references/with space.md"), Skill: "alpha", Exists: true}},
		{"step2 invalid escape", "references/%zz.md", Result{Class: ClassSelf, Path: in("alpha/references/%zz.md"), Skill: "alpha"}},
		{"step2 encoded hash stays in name", "references/a%23b.md", Result{Class: ClassSelf, Path: in("alpha/references/a#b.md"), Skill: "alpha"}},
		// 手順 3：`..` を正規化する
		{"step3 dotdot inside", "references/../references/checklist.md", Result{Class: ClassSelf, Path: in("alpha/references/checklist.md"), Skill: "alpha", Exists: true}},
		{"step3 dotdot to SKILL root file", "references/../SKILL.md", Result{Class: ClassSelf, Path: in("alpha/SKILL.md"), Skill: "alpha", Exists: true}},
		// 手順 4：自分／他の SKILL／どの SKILL でもない
		{"step4 other skill", "../beta/references/x.md", Result{Class: ClassOtherSkill, Path: in("beta/references/x.md"), Skill: "beta", Exists: true}},
		{"step4 other skill missing", "../beta/references/missing.md", Result{Class: ClassOtherSkill, Path: in("beta/references/missing.md"), Skill: "beta"}},
		{"step4 other skill directory", "../beta", Result{Class: ClassOtherSkill, Path: in("beta"), Skill: "beta", Exists: true}},
		{"step4 no skill", "../shared/notes.md", Result{Class: ClassNoSkill, Path: in("shared/notes.md"), Exists: true}},
		{"step4 no skill missing", "../shared/missing.md", Result{Class: ClassNoSkill, Path: in("shared/missing.md")}},
		{"step4 root itself", "..", Result{Class: ClassNoSkill, Path: fixture, Exists: true}},
		{"step4 outside root", "../../x.md", Result{Class: ClassOutsideRepo, Path: "../x.md"}},
		{"step4 far outside root", "../../../../outside-missing.md", Result{Class: ClassOutsideRepo, Path: "../../../outside-missing.md"}},
		{"step4 absolute", "/etc/../etc/hosts", Result{Class: ClassAbsolute, Path: "/etc/hosts"}},
		{"step4 absolute backslash", `\\server\share`, Result{Class: ClassAbsolute, Path: `\\server\share`}},
		{"step4 windows drive", "C:/x.md", Result{Class: ClassAbsolute, Path: "C:/x.md"}},
		{"step4 encoded absolute", "%2Fetc%2Fhosts", Result{Class: ClassAbsolute, Path: "/etc/hosts"}},
		// 手順 5：大文字小文字だけが違うものは存在しないとみなす（OS によらない）
		{"step5 file name case", "references/checklist.MD", Result{Class: ClassSelf, Path: in("alpha/references/checklist.MD"), Skill: "alpha", CaseMismatch: in("alpha/references/checklist.md")}},
		{"step5 directory case", "References/checklist.md", Result{Class: ClassSelf, Path: in("alpha/References/checklist.md"), Skill: "alpha", CaseMismatch: in("alpha/references/checklist.md")}},
		{"step5 skill directory case", "../Beta/references/x.md", Result{Class: ClassNoSkill, Path: in("Beta/references/x.md"), CaseMismatch: in("beta/references/x.md")}},
		{"step5 case mismatch and missing", "References/missing.md", Result{Class: ClassSelf, Path: in("alpha/References/missing.md"), Skill: "alpha"}},
		// 途中の要素がファイルなら存在しない
		{"through a file", "SKILL.md/x.md", Result{Class: ClassSelf, Path: in("alpha/SKILL.md/x.md"), Skill: "alpha"}},
		// Markdown 上の `\` は区切りにしない（OS によらず同じ結果にする）
		{"backslash is not a separator", `references\checklist.md`, Result{Class: ClassSelf, Path: in(`alpha/references\checklist.md`), Skill: "alpha"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.Resolve("alpha", "alpha", tt.dest); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Resolve(%q) =\n%+v\nwant\n%+v", tt.dest, got, tt.want)
			}
		})
	}
}

// F-04: 探索ルートの外でも、リポジトリの範囲（testdata/links-e007）の中なら存在を確かめる。
// リポジトリの外に出る相対パスは確かめない（design.md 3 章）。
func TestF04_Resolve_RepoRange(t *testing.T) {
	r := New(fixture, "../..", []string{"alpha", "beta"})
	repo := "../../../testdata/links-e007"
	tests := []struct {
		name string
		dest string
		want Result
	}{
		{"in repo exists", "../../../README.md", Result{Class: ClassInRepo, Path: repo + "/README.md", Exists: true}},
		{"in repo missing", "../../../missing.md", Result{Class: ClassInRepo, Path: repo + "/missing.md"}},
		{"in repo case", "../../../readme.md", Result{Class: ClassInRepo, Path: repo + "/readme.md", CaseMismatch: repo + "/README.md"}},
		{"repo root itself", "../../..", Result{Class: ClassInRepo, Path: repo, Exists: true}},
		{"outside repo", "../../../../x.md", Result{Class: ClassOutsideRepo, Path: "../../../x.md"}},
		{"inside root is unchanged", "../shared/notes.md", Result{Class: ClassNoSkill, Path: fixture + "/shared/notes.md", Exists: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.Resolve("alpha", "alpha", tt.dest); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Resolve(%q) =\n%+v\nwant\n%+v", tt.dest, got, tt.want)
			}
		})
	}
}

// F-04: Checked はリポジトリの中を指す相対パスの分類だけ。
func TestF04_ClassChecked(t *testing.T) {
	for c, want := range map[Class]bool{
		ClassExternal: false, ClassAnchor: false, ClassOutsideRepo: false, ClassAbsolute: false,
		ClassSelf: true, ClassOtherSkill: true, ClassNoSkill: true, ClassInRepo: true,
	} {
		if got := c.Checked(); got != want {
			t.Errorf("%s.Checked() = %v, want %v", c, got, want)
		}
	}
}

// E007: 壊れたシンボリックリンクを指すリンクは存在しないとみなす。
func TestE007_Resolve_BrokenSymlink(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("nowhere.md", filepath.Join(root, "a", "broken.md")); err != nil {
		t.Skipf("シンボリックリンクを作れない環境: %v", err)
	}
	r := filepath.ToSlash(root)
	got := New(r, ".", []string{"a"}).Resolve("a", "a", "broken.md")
	want := Result{Class: ClassSelf, Path: r + "/a/broken.md", Skill: "a"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Resolve = %+v, want %+v", got, want)
	}
}

// E008: 存在を確かめる途中で読めないディレクトリは、存在しないとはせず Err に記録する。
func TestE008_Resolve_Unreadable(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("Windows と root では読めないディレクトリを作れない")
	}
	root := t.TempDir()
	locked := filepath.Join(root, "a", "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	r := filepath.ToSlash(root)
	got := New(r, ".", []string{"a"}).Resolve("a", "a", "locked/x.md")
	if got.Exists || got.Err == nil || got.Err.Path != r+"/a/locked" {
		t.Errorf("Resolve = %+v, want Err for %s/a/locked", got, r)
	}
}
