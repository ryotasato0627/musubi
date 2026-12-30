package rules

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/scanner"
)

// fixtureRoot は testdata/<name>/.claude/skills を / 区切りで返す（診断の位置と比べるため）。
func fixtureRoot(name string) string {
	return "../../testdata/" + name + "/.claude/skills"
}

// diagnosticsOf は idx に全ルールを既定の Options で適用し、ruleID の診断だけを返す。
func diagnosticsOf(idx *index.Index, ruleID string) []index.Diagnostic {
	return diagnosticsWith(idx, Options{}, ruleID)
}

// diagnosticsWith は idx に全ルールを opts で適用し、ruleID の診断だけを返す。
func diagnosticsWith(idx *index.Index, opts Options, ruleID string) []index.Diagnostic {
	var ds []index.Diagnostic
	for _, d := range Snapshot(idx, opts).Diagnostics {
		if d.RuleID == ruleID {
			ds = append(ds, d)
		}
	}
	return ds
}

// tempIndex は一時ディレクトリに <dir>/SKILL.md を内容 files[dir] で作り、走査して Index を返す。
// 長い文字列の境界値など、testdata に置きにくいケースに使う。
func tempIndex(t *testing.T, files map[string]string) (*index.Index, string) {
	t.Helper()
	root := t.TempDir()
	for dir, src := range files {
		d := filepath.Join(root, dir)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "SKILL.md"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := scanner.Scan(root, scanner.Options{SkillFile: "SKILL.md"})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	return index.Build(res), filepath.ToSlash(root)
}

// repoIndex は一時ディレクトリを小さなリポジトリにして走査し、Index とリポジトリのルート（/ 区切り）を返す。
// files はリポジトリのルートからの相対パスと内容。探索ルートは <repo>/.claude/skills。
// withGit なら <repo>/.git を作る（無ければ探索ルートがリポジトリの範囲になる。ADR-0016）。
func repoIndex(t *testing.T, withGit bool, files map[string]string) (*index.Index, string) {
	t.Helper()
	repo := t.TempDir()
	if withGit {
		if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for rel, src := range files {
		f := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := scanner.Scan(filepath.Join(repo, ".claude", "skills"), scanner.Options{SkillFile: "SKILL.md"})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	return index.Build(res), filepath.ToSlash(repo)
}

// skillMD は name と description を持つ SKILL.md の内容を返す。
func skillMD(name, description string) string {
	return "---\nname: " + name + "\ndescription: " + description + "\n---\n# body\n"
}
