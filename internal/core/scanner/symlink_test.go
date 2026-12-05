package scanner

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

// symlink は link から target へのシンボリックリンクを、link のディレクトリからの相対パスで作る。
// Windows で権限が無く作れなければ、テストを skip する。
func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(filepath.Dir(link), target)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(rel, link); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("シンボリックリンクを作れない環境（Windows の権限）: %v", err)
		}
		t.Fatal(err)
	}
}

// symlinkRepo は次の構成を t.TempDir() に組み立て、リポジトリのルートを返す。
//
//	<tmp>/repo/.git/
//	<tmp>/repo/shared/in-repo/SKILL.md        リポジトリ内の共有 SKILL
//	<tmp>/outside/ext/SKILL.md                リポジトリ外の SKILL
//	<tmp>/outside/allowed/ok/SKILL.md         許可したリンク先
func symlinkRepo(t *testing.T) (repo, outside string) {
	t.Helper()
	tmp := t.TempDir()
	repo = filepath.Join(tmp, "repo")
	outside = filepath.Join(tmp, "outside")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(repo, "shared", "in-repo", skillFile), "")
	write(t, filepath.Join(outside, "ext", skillFile), "")
	write(t, filepath.Join(outside, "allowed", "ok", skillFile), "")
	return repo, outside
}

func linkByRel(links []Link, rel string) (Link, bool) {
	i := slices.IndexFunc(links, func(l Link) bool { return l.Rel == rel })
	if i < 0 {
		return Link{}, false
	}
	return links[i], true
}

// ルート直下のディレクトリへのリンクだけを解決し、リンク先がリポジトリ外か・許可したリンク先かを記録する（W007 の元）。
func TestW007_Scan_RootLevelLinks(t *testing.T) {
	repo, outside := symlinkRepo(t)
	root := filepath.Join(repo, ".claude", "skills")
	write(t, filepath.Join(root, "local", skillFile), "")
	symlink(t, filepath.Join(repo, "shared", "in-repo"), filepath.Join(root, "in-repo"))
	symlink(t, filepath.Join(outside, "ext"), filepath.Join(root, "ext"))
	symlink(t, filepath.Join(outside, "allowed", "ok"), filepath.Join(root, "ok"))
	// SKILL でないもの：ファイルへのリンク、SKILL.md の無いディレクトリへのリンク
	write(t, filepath.Join(outside, "note.md"), "")
	symlink(t, filepath.Join(outside, "note.md"), filepath.Join(root, "note"))
	symlink(t, outside, filepath.Join(root, "no-skill"))

	for _, allowed := range [][]string{
		{"../outside/allowed"},                                      // リポジトリのルートからの相対パス
		{filepath.Join(outside, "allowed"), ""},                     // 絶対パス。空の要素は無視する
		{filepath.ToSlash(filepath.Join(outside, "allowed", "ok"))}, // リンク先そのもの
	} {
		t.Run(allowed[0], func(t *testing.T) {
			got, err := Scan(root, Options{SkillFile: skillFile, AllowedTargets: allowed})
			if err != nil {
				t.Fatalf("Scan: %v", err)
			}
			if want := []string{"ext", "in-repo", "local", "ok"}; !slices.Equal(got.SkillDirs, want) {
				t.Errorf("SkillDirs = %q, want %q", got.SkillDirs, want)
			}
			want := []Link{
				{Rel: "ext", Target: realPath(filepath.Join(outside, "ext")), OutsideRepo: true},
				{Rel: "in-repo", Target: realPath(filepath.Join(repo, "shared", "in-repo"))},
				{Rel: "ok", Target: realPath(filepath.Join(outside, "allowed", "ok")), OutsideRepo: true, Allowed: true},
			}
			if !slices.Equal(got.Links, want) {
				t.Errorf("Links = %+v, want %+v", got.Links, want)
			}
			if len(got.Errors) != 0 || len(got.Duplicates) != 0 {
				t.Errorf("Errors = %+v, Duplicates = %+v, want none", got.Errors, got.Duplicates)
			}
		})
	}
}

// .git が無ければ探索ルートをリポジトリとみなし、その外へのリンクはリポジトリ外とする。
func TestW007_Scan_WithoutRepository(t *testing.T) {
	tmp := t.TempDir()
	root := filepath.Join(tmp, "skills")
	write(t, filepath.Join(tmp, "shared", "s", skillFile), "")
	symlink(t, filepath.Join(tmp, "shared", "s"), filepath.Join(root, "s"))

	got, err := Scan(root, Options{SkillFile: skillFile, NoIgnore: true})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if l, ok := linkByRel(got.Links, "s"); !ok || !l.OutsideRepo {
		t.Errorf("Links = %+v, want s outside the repository", got.Links)
	}
}

// SKILL 内部のリンクと、2 階層以上の深さにあるリンクはたどらない。
func TestF01_Scan_InnerLinksNotFollowed(t *testing.T) {
	repo, outside := symlinkRepo(t)
	root := filepath.Join(repo, ".claude", "skills")
	write(t, filepath.Join(root, "alpha", skillFile), "")
	symlink(t, filepath.Join(outside, "ext"), filepath.Join(root, "alpha", "ext"))      // SKILL 内部
	symlink(t, root, filepath.Join(root, "alpha", "loop"))                              // ループ
	symlink(t, filepath.Join(outside, "ext"), filepath.Join(root, "group", "ext"))      // 分類用フォルダの中
	symlink(t, filepath.Join(outside, "missing"), filepath.Join(root, "group", "gone")) // リンク切れでも見ない

	got, err := Scan(root, Options{SkillFile: skillFile})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if want := []string{"alpha"}; !slices.Equal(got.SkillDirs, want) {
		t.Errorf("SkillDirs = %q, want %q", got.SkillDirs, want)
	}
	if len(got.Misplaced) != 0 || len(got.Links) != 0 || len(got.Errors) != 0 {
		t.Errorf("Misplaced = %q, Links = %+v, Errors = %+v, want none", got.Misplaced, got.Links, got.Errors)
	}
}

// 同じ実体の SKILL は 1 つだけ残す。リンクでないものを優先し、どれもリンクなら相対パスの昇順で最初のもの。
func TestF01_Scan_Duplicates(t *testing.T) {
	repo, outside := symlinkRepo(t)
	root := filepath.Join(repo, ".claude", "skills")
	write(t, filepath.Join(root, "zeta", skillFile), "")
	symlink(t, filepath.Join(root, "zeta"), filepath.Join(root, "alias")) // リンクの方が名前は先
	symlink(t, filepath.Join(outside, "ext"), filepath.Join(root, "ext-b"))
	symlink(t, filepath.Join(outside, "ext"), filepath.Join(root, "ext-a"))

	got, err := Scan(root, Options{SkillFile: skillFile})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if want := []string{"ext-a", "zeta"}; !slices.Equal(got.SkillDirs, want) {
		t.Errorf("SkillDirs = %q, want %q", got.SkillDirs, want)
	}
	wantDup := []Duplicate{{Rel: "alias", Of: "zeta"}, {Rel: "ext-b", Of: "ext-a"}}
	if !slices.Equal(got.Duplicates, wantDup) {
		t.Errorf("Duplicates = %+v, want %+v", got.Duplicates, wantDup)
	}
	// 除いたリンクも、リンクとしては記録する（W007 の対象）。
	var rels []string
	for _, l := range got.Links {
		rels = append(rels, l.Rel)
	}
	if want := []string{"alias", "ext-a", "ext-b"}; !slices.Equal(rels, want) {
		t.Errorf("Links = %q, want %q", rels, want)
	}
}

// E008: リンク切れ・読めないリンク先は記録し、探索は続ける。除外したリンクは見ない。
func TestE008_Scan_LinkErrors(t *testing.T) {
	repo, outside := symlinkRepo(t)
	root := filepath.Join(repo, ".claude", "skills")
	write(t, filepath.Join(root, "alpha", skillFile), "")
	write(t, filepath.Join(root, ".gitignore"), "ignored-gone\n")
	symlink(t, filepath.Join(outside, "missing"), filepath.Join(root, "gone"))
	symlink(t, filepath.Join(outside, "missing"), filepath.Join(root, "ignored-gone"))
	wantPaths := []string{filepath.Join(root, "gone")}
	wantKinds := []ErrorKind{ErrBrokenLink}
	if canMakeUnreadable() {
		locked := filepath.Join(outside, "locked")
		write(t, filepath.Join(locked, skillFile), "")
		symlink(t, locked, filepath.Join(root, "locked"))
		makeUnreadable(t, locked)
		wantPaths = append(wantPaths, filepath.Join(root, "locked"))
		wantKinds = append(wantKinds, ErrUnreadable)
	}

	got, err := Scan(root, Options{SkillFile: skillFile})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if want := []string{"alpha"}; !slices.Equal(got.SkillDirs, want) {
		t.Errorf("SkillDirs = %q, want %q", got.SkillDirs, want)
	}
	var paths []string
	var kinds []ErrorKind
	for _, e := range got.Errors {
		paths = append(paths, e.Path)
		kinds = append(kinds, e.Kind)
	}
	if !slices.Equal(paths, wantPaths) || !slices.Equal(kinds, wantKinds) {
		t.Errorf("Errors = %+v, want paths %q kinds %q", got.Errors, wantPaths, wantKinds)
	}
	if !errors.Is(got.Errors[0].Err, fs.ErrNotExist) {
		t.Errorf("broken link error = %v, want ErrNotExist", got.Errors[0].Err)
	}
}
