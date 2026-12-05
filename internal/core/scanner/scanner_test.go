package scanner

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

const skillFile = "SKILL.md"

// fixture は testdata/<name>/.claude/skills を返す。
func fixture(name string) string {
	return filepath.Join("..", "..", "..", "testdata", name, ".claude", "skills")
}

// testdata/scan-gitignore の除外対象のファイルは、git add -f で追加している
// （除外の規則そのものを検証するため、.gitignore と除外されるファイルを両方コミットする）。
func TestF01_Scan(t *testing.T) {
	tests := []struct {
		name          string
		root          string
		noIgnore      bool
		wantSkills    []string
		wantMisplaced []string
	}{
		{
			// SKILL の中（alpha/examples/SKILL.md）では探さない。名前は大文字小文字まで一致させる。
			name:          "standard",
			root:          fixture("scan-standard"),
			wantSkills:    []string{"alpha", "beta"},
			wantMisplaced: []string{},
		},
		{
			name:          "W006 nested",
			root:          fixture("scan-nested"),
			wantSkills:    []string{"alpha"},
			wantMisplaced: []string{"internal/deep/er/SKILL.md", "internal/security/SKILL.md"},
		},
		{
			name:          "W006 root level",
			root:          fixture("scan-root-level"),
			wantSkills:    []string{"alpha"},
			wantMisplaced: []string{"SKILL.md"},
		},
		{
			// 探索ルート・ネストした .gitignore と、探索ルートの祖先の .gitignore に従う。
			name:          "gitignore",
			root:          fixture("scan-gitignore"),
			wantSkills:    []string{"kept"},
			wantMisplaced: []string{"group/visible/SKILL.md"},
		},
		{
			name:          "no-ignore",
			root:          fixture("scan-gitignore"),
			noIgnore:      true,
			wantSkills:    []string{"ignored-skill", "kept", "old-thing"},
			wantMisplaced: []string{"group/secret/SKILL.md", "group/visible/SKILL.md"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Scan(tt.root, Options{SkillFile: skillFile, NoIgnore: tt.noIgnore})
			if err != nil {
				t.Fatalf("Scan: %v", err)
			}
			if got.Root != filepath.Clean(tt.root) {
				t.Errorf("Root = %q, want %q", got.Root, filepath.Clean(tt.root))
			}
			if !slices.Equal(got.SkillDirs, tt.wantSkills) {
				t.Errorf("SkillDirs = %q, want %q", got.SkillDirs, tt.wantSkills)
			}
			if !slices.Equal(got.Misplaced, tt.wantMisplaced) {
				t.Errorf("Misplaced = %q, want %q", got.Misplaced, tt.wantMisplaced)
			}
		})
	}
}

// .git/info/exclude はコミットできないので、t.TempDir() に組み立てる。
func TestF01_Scan_InfoExclude(t *testing.T) {
	repo := t.TempDir()
	// 優先度は .gitignore が上。exclude で除外したものを .gitignore で戻せる。
	write(t, filepath.Join(repo, ".gitignore"), "!.claude/skills/restored/\n")
	write(t, filepath.Join(repo, ".git", "info", "exclude"), "excluded/\nrestored/\n")
	root := filepath.Join(repo, ".claude", "skills")
	for _, name := range []string{"kept", "excluded", "restored"} {
		write(t, filepath.Join(root, name, skillFile), "")
	}

	got, err := Scan(root, Options{SkillFile: skillFile})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if want := []string{"kept", "restored"}; !slices.Equal(got.SkillDirs, want) {
		t.Errorf("SkillDirs = %q, want %q", got.SkillDirs, want)
	}

	got, err = Scan(root, Options{SkillFile: skillFile, NoIgnore: true})
	if err != nil {
		t.Fatalf("Scan --no-ignore: %v", err)
	}
	if want := []string{"excluded", "kept", "restored"}; !slices.Equal(got.SkillDirs, want) {
		t.Errorf("SkillDirs (no-ignore) = %q, want %q", got.SkillDirs, want)
	}
}

// .git が無ければ、探索ルート以下の .gitignore だけに従う。
func TestF01_Scan_WithoutRepository(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, ".gitignore"), "draft-*/\n")
	write(t, filepath.Join(root, "draft-x", skillFile), "")
	write(t, filepath.Join(root, "final", skillFile), "")

	got, err := Scan(root, Options{SkillFile: skillFile})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if want := []string{"final"}; !slices.Equal(got.SkillDirs, want) {
		t.Errorf("SkillDirs = %q, want %q", got.SkillDirs, want)
	}
}

// 除外された SKILL ファイルを持つディレクトリは SKILL ではない。
func TestF01_Scan_IgnoredSkillFile(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, ".gitignore"), "a/SKILL.md\n")
	write(t, filepath.Join(root, "a", skillFile), "")
	write(t, filepath.Join(root, "b", skillFile), "")

	got, err := Scan(root, Options{SkillFile: skillFile})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if want := []string{"b"}; !slices.Equal(got.SkillDirs, want) {
		t.Errorf("SkillDirs = %q, want %q", got.SkillDirs, want)
	}
}

// 探索ルートが存在しなければ、エラーにせず SKILL 0 件として扱う（ADR-0014）。
func TestF01_Scan_MissingRoot(t *testing.T) {
	dir := t.TempDir()
	for name, noIgnore := range map[string]bool{"ignore": false, "no-ignore": true} {
		t.Run(name, func(t *testing.T) {
			got, err := Scan(filepath.Join(dir, "nope"), Options{SkillFile: skillFile, NoIgnore: noIgnore})
			if err != nil {
				t.Fatalf("Scan: %v", err)
			}
			if len(got.SkillDirs) != 0 || len(got.Misplaced) != 0 {
				t.Errorf("SkillDirs = %q, Misplaced = %q, want both empty", got.SkillDirs, got.Misplaced)
			}
			if got.SkillDirs == nil || got.Misplaced == nil {
				t.Error("SkillDirs and Misplaced must be non-nil empty slices")
			}
		})
	}
}

// 存在するがディレクトリでない、または読めないルートはエラー。
func TestF01_Scan_RootErrors(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	write(t, file, "")
	roots := map[string]string{"not directory": file}
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		unreadable := filepath.Join(dir, "unreadable")
		if err := os.Mkdir(unreadable, 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(unreadable, 0o755) })
		roots["unreadable"] = unreadable
	}
	for name, root := range roots {
		t.Run(name, func(t *testing.T) {
			if _, err := Scan(root, Options{SkillFile: skillFile, NoIgnore: true}); err == nil {
				t.Error("Scan: want error")
			}
		})
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
