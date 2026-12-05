package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ryotasato0627/musubi/internal/cli/commands"
	"github.com/ryotasato0627/musubi/internal/core/config"
)

// testdataRoot は testdata/<name>/.claude/skills の絶対パスを返す（テストで作業ディレクトリを移しても使えるように）。
func testdataRoot(t *testing.T, name string) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("..", "..", "testdata", name, ".claude", "skills"))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestF04_Lint_Command(t *testing.T) {
	tests := []struct {
		name       string
		fixture    string
		extra      []string
		wantCode   int
		wantW006   []string // W006 の対象（探索ルートからの相対パス）
		wantSumm   string
		wantStderr string
	}{
		{name: "standard", fixture: "scan-standard", wantCode: ExitOK, wantSumm: "0 errors, 0 warnings"},
		{name: "W006 nested is warning only", fixture: "scan-nested", wantCode: ExitOK,
			wantW006: []string{"internal/deep/er/SKILL.md", "internal/security/SKILL.md"}, wantSumm: "0 errors, 2 warnings"},
		{name: "W006 root level", fixture: "scan-root-level", wantCode: ExitOK, wantW006: []string{"SKILL.md"}, wantSumm: "0 errors, 1 warning"},
		{name: "gitignore", fixture: "scan-gitignore", wantCode: ExitOK, wantW006: []string{"group/visible/SKILL.md"}, wantSumm: "0 errors, 1 warning"},
		{name: "no-ignore", fixture: "scan-gitignore", extra: []string{"--no-ignore"}, wantCode: ExitOK,
			wantW006: []string{"group/secret/SKILL.md", "group/visible/SKILL.md"}, wantSumm: "0 errors, 2 warnings"},
		{name: "names are not accepted yet", fixture: "scan-standard", extra: []string{"alpha"}, wantCode: ExitUsage, wantStderr: "musubi:"},
		{name: "unknown flag", fixture: "scan-standard", extra: []string{"--bogus"}, wantCode: ExitUsage, wantStderr: "unknown flag: --bogus"},
		{name: "missing root is zero skills", fixture: "no-such-fixture", wantCode: ExitOK, wantSumm: "0 errors, 0 warnings"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := testdataRoot(t, tt.fixture)
			t.Chdir(t.TempDir()) // 手元の .musubi/config.toml を読まないように
			args := append([]string{"--root", root, "lint"}, tt.extra...)
			var stdout, stderr bytes.Buffer
			code := Run("dev", args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Fatalf("exit code = %d, want %d (stdout: %q, stderr: %q)", code, tt.wantCode, stdout.String(), stderr.String())
			}
			if tt.wantStderr != "" && !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want to contain %q", stderr.String(), tt.wantStderr)
			}
			if tt.wantSumm == "" {
				return
			}
			lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
			if got := lines[len(lines)-1]; got != tt.wantSumm {
				t.Errorf("summary = %q, want %q", got, tt.wantSumm)
			}
			var w006 []string
			for _, l := range lines[:len(lines)-1] {
				f := strings.Fields(l)
				if len(f) < 3 || f[0] != "warn" || f[1] != "W006" {
					t.Errorf("unexpected line %q", l)
					continue
				}
				w006 = append(w006, strings.TrimPrefix(f[2], filepath.ToSlash(root)+"/"))
			}
			if strings.Join(w006, ",") != strings.Join(tt.wantW006, ",") {
				t.Errorf("W006 = %q, want %q", w006, tt.wantW006)
			}
		})
	}
}

// --root を省略すると .claude/skills を探索する。
func TestF01_Lint_DefaultRoot(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Join(".claude", "skills", "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(".claude", "skills", "SKILL.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run("dev", []string{"lint"}, &stdout, &stderr); code != ExitOK {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if want := "warn  W006  .claude/skills/SKILL.md"; !strings.Contains(stdout.String(), want) {
		t.Errorf("stdout = %q, want to contain %q", stdout.String(), want)
	}
}

// 既定の探索ルート（.claude/skills）が無くても、SKILL 0 件として終了コード 0（ADR-0014）。
func TestF01_Lint_DefaultRootMissing(t *testing.T) {
	t.Chdir(t.TempDir())
	var stdout, stderr bytes.Buffer
	if code := Run("dev", []string{"lint"}, &stdout, &stderr); code != ExitOK {
		t.Fatalf("exit code = %d, want %d (stderr: %q)", code, ExitOK, stderr.String())
	}
	if want := "0 errors, 0 warnings\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
}

// E008: 探索ルートが存在してもディレクトリでなければ、探索エラーの診断を出して終了コード 1（ADR-0014）。
func TestE008_Lint_RootNotDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	file := filepath.Join(dir, "skills")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run("dev", []string{"--root", file, "lint"}, &stdout, &stderr); code != ExitFailure {
		t.Fatalf("exit code = %d, want %d (stderr: %q)", code, ExitFailure, stderr.String())
	}
	want := "error  E008  " + filepath.ToSlash(file) + "  探索ルートがディレクトリではありません\n1 error, 0 warnings\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
}

// 設定エラーは lint でも終了コード 2。
func TestF04_Lint_ConfigError(t *testing.T) {
	root := testdataRoot(t, "scan-standard")
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(".musubi", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config.DefaultPath, []byte("[ui\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run("dev", []string{"--root", root, "lint"}, &stdout, &stderr); code != ExitUsage {
		t.Errorf("exit code = %d, want %d (stderr: %q)", code, ExitUsage, stderr.String())
	}
}

// lint の error は終了コード 1 で、診断は出力済みなので stderr にメッセージを重ねない。
func TestF04_Lint_ErrorExitCode(t *testing.T) {
	t.Chdir(t.TempDir())
	var opts GlobalOptions
	var cfg config.Config
	root := NewRootCommand("dev", &opts, &cfg)
	root.AddCommand(&cobra.Command{Use: "probe", RunE: func(*cobra.Command, []string) error { return commands.ErrLintFailed }})
	root.SetArgs([]string{"probe"})
	var stdout, stderr bytes.Buffer
	if code := execute(root, &stdout, &stderr); code != ExitFailure {
		t.Errorf("exit code = %d, want %d", code, ExitFailure)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
}

// W007・E008: [symlinks].allowed_targets を設定から読み、リポジトリ外へのリンクの警告を外す。
// リンク切れは error で終了コード 1。
func TestW007_Lint_AllowedTargetsFromConfig(t *testing.T) {
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "repo")
	root := filepath.Join(repo, ".claude", "skills")
	for _, d := range []string{filepath.Join(repo, ".git"), filepath.Join(tmp, "outside", "ext"), filepath.Join(tmp, "outside", "ok"), root} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"ext", "ok"} {
		src := "---\nname: " + name + "\ndescription: outside the repository\n---\n"
		if err := os.WriteFile(filepath.Join(tmp, "outside", name, "SKILL.md"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"ext", "ok", "gone"} {
		if err := os.Symlink(filepath.Join("..", "..", "..", "outside", name), filepath.Join(root, name)); err != nil {
			if runtime.GOOS == "windows" {
				t.Skipf("シンボリックリンクを作れない環境（Windows の権限）: %v", err)
			}
			t.Fatal(err)
		}
	}
	t.Chdir(repo)
	if err := os.MkdirAll(".musubi", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config.DefaultPath, []byte("[symlinks]\nallowed_targets = [\"../outside/ok\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := Run("dev", []string{"lint"}, &stdout, &stderr); code != ExitFailure {
		t.Fatalf("exit code = %d, want %d (stdout: %q, stderr: %q)", code, ExitFailure, stdout.String(), stderr.String())
	}
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	var got []string
	for _, l := range lines {
		f := strings.Fields(l)
		got = append(got, strings.Join(f[:min(3, len(f))], " "))
	}
	want := []string{"error E008 .claude/skills/gone", "warn W007 ext", "1 error, 1"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("stdout = %q, want lines starting with %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
}
