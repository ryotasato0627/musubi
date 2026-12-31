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
	// W004: リポジトリの範囲は .git を持つ最も近い祖先（ADR-0016）。探索ルートからの相対で持つ。
	if got.Repo != "../.." {
		t.Errorf("Repo = %q, want %q", got.Repo, "../..")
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
	// W004: .git が無ければ探索ルートをリポジトリの範囲とする。
	if got.Repo != "." {
		t.Errorf("Repo = %q, want %q", got.Repo, ".")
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
			if got.SkillDirs == nil || got.Misplaced == nil || got.Errors == nil {
				t.Error("SkillDirs, Misplaced and Errors must be non-nil empty slices")
			}
		})
	}
}

// canMakeUnreadable は、権限を外して読めないディレクトリやファイルを作れるかを返す。
// Windows は chmod で読み取りを禁止できず、root は権限を無視して読めるため、どちらもできない。
func canMakeUnreadable() bool {
	return runtime.GOOS != "windows" && os.Geteuid() != 0
}

// makeUnreadable は p の権限を外し、テストの終わりに戻す。
func makeUnreadable(t *testing.T, p string) {
	t.Helper()
	if err := os.Chmod(p, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, 0o755) })
}

// E008: ディレクトリでない、または読めない探索ルートは、エラーにせず探索エラーとして記録する（ADR-0014）。
func TestE008_Scan_RootErrors(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	write(t, file, "")
	tests := map[string]struct {
		root string
		kind ErrorKind
	}{"not directory": {root: file, kind: ErrNotDirectory}}
	if canMakeUnreadable() {
		unreadable := filepath.Join(dir, "unreadable")
		if err := os.Mkdir(unreadable, 0o755); err != nil {
			t.Fatal(err)
		}
		makeUnreadable(t, unreadable)
		tests["unreadable"] = struct {
			root string
			kind ErrorKind
		}{root: unreadable, kind: ErrUnreadable}
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for _, noIgnore := range []bool{false, true} {
				got, err := Scan(tt.root, Options{SkillFile: skillFile, NoIgnore: noIgnore})
				if err != nil {
					t.Fatalf("Scan: %v", err)
				}
				checkRootError(t, got, tt.root, tt.kind)
			}
		})
	}
}

func checkRootError(t *testing.T, got Result, root string, kind ErrorKind) {
	t.Helper()
	if len(got.Errors) != 1 || got.Errors[0].Path != root || got.Errors[0].Kind != kind {
		t.Errorf("Errors = %+v, want one %s error at %s", got.Errors, kind, root)
	}
	if len(got.SkillDirs) != 0 {
		t.Errorf("SkillDirs = %q, want empty", got.SkillDirs)
	}
}

// E008: 読めないディレクトリと .gitignore は記録し、残りの探索は続ける。
func TestE008_Scan_UnreadableContinues(t *testing.T) {
	if !canMakeUnreadable() {
		t.Skip("権限を外しても読めてしまう環境（Windows または root）では、読めないファイルを作れない")
	}
	root := t.TempDir()
	write(t, filepath.Join(root, "alpha", skillFile), "")
	write(t, filepath.Join(root, "locked", skillFile), "")
	write(t, filepath.Join(root, "zeta", skillFile), "")
	write(t, filepath.Join(root, "zeta", ".gitignore"), "x\n")
	makeUnreadable(t, filepath.Join(root, "locked"))
	makeUnreadable(t, filepath.Join(root, "zeta", ".gitignore"))

	got, err := Scan(root, Options{SkillFile: skillFile})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if want := []string{"alpha", "zeta"}; !slices.Equal(got.SkillDirs, want) {
		t.Errorf("SkillDirs = %q, want %q", got.SkillDirs, want)
	}
	want := []string{filepath.Join(root, "locked"), filepath.Join(root, "zeta", ".gitignore")}
	var paths []string
	for _, e := range got.Errors {
		if e.Kind != ErrUnreadable || e.Err == nil {
			t.Errorf("unexpected error: %+v", e)
		}
		paths = append(paths, e.Path)
	}
	if !slices.Equal(paths, want) {
		t.Errorf("Errors = %q, want %q", paths, want)
	}

	// --no-ignore では .gitignore を読まない。
	got, err = Scan(root, Options{SkillFile: skillFile, NoIgnore: true})
	if err != nil {
		t.Fatalf("Scan --no-ignore: %v", err)
	}
	if len(got.Errors) != 1 || got.Errors[0].Path != filepath.Join(root, "locked") {
		t.Errorf("Errors (no-ignore) = %+v, want only locked", got.Errors)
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

// I002: 各 SKILL の references/ 以下の通常のファイルを、深さを問わず昇順で記録する。.gitignore で除外されたもの・
// シンボリックリンク・references/ の外のファイルは含めない。references/ がファイルの SKILL は何もしない。
func TestI002_Scan_ReferenceFiles(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"a/SKILL.md":            "",
		"a/references/z.md":     "",
		"a/references/sub/x.md": "",
		"a/.gitignore":          "references/tmp.md\n",
		"a/references/tmp.md":   "",
		"a/other.md":            "",
		"b/SKILL.md":            "",
		"b/references":          "not a directory",
		"c/SKILL.md":            "",
	}
	for rel, src := range files {
		f := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"a/references/sub/x.md", "a/references/z.md"}
	if err := os.Symlink("z.md", filepath.Join(root, "a", "references", "link.md")); err != nil {
		t.Logf("シンボリックリンクを作れないため、リンクの除外は確かめない: %v", err)
	}
	res, err := Scan(root, Options{SkillFile: skillFile})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if !slices.Equal(res.ReferenceFiles, want) {
		t.Errorf("ReferenceFiles = %v, want %v", res.ReferenceFiles, want)
	}
	if len(res.Errors) != 0 {
		t.Errorf("Errors = %+v, want none", res.Errors)
	}
}
