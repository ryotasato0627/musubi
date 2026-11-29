package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestF18_DefaultTOML_MatchesDefault(t *testing.T) {
	got, err := Parse("default", []byte(DefaultTOML))
	if err != nil {
		t.Fatalf("Parse(DefaultTOML): %v", err)
	}
	if !reflect.DeepEqual(got, Default()) {
		t.Errorf("Parse(DefaultTOML) = %+v, want Default() = %+v", got, Default())
	}
}

// 生成内容は design.md 7 章の例と同じ。ただし [lint.rules] の例は既定で上書きしないようコメントにしている。
func TestF18_DefaultTOML_MatchesDesign(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "spec", "design.md"))
	if err != nil {
		t.Fatalf("read design.md: %v", err)
	}
	want := normalizeLines(designConfigExample(t, string(doc)), false)
	got := normalizeLines(DefaultTOML, true)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DefaultTOML と design.md 7 章が一致しない\n got: %q\nwant: %q", got, want)
	}
}

// normalizeLines は空白の並びを 1 つにそろえた行の一覧を返す。
// uncommentLintRules なら [lint.rules] 内の行頭の "# " を外す。
func normalizeLines(s string, uncommentLintRules bool) []string {
	var out []string
	inLintRules := false
	for _, line := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if strings.HasPrefix(line, "[") {
			inLintRules = line == "[lint.rules]"
		}
		if uncommentLintRules && inLintRules {
			line = strings.TrimPrefix(line, "# ")
		}
		out = append(out, strings.Join(strings.Fields(line), " "))
	}
	return out
}

func TestF18_Init_CreatesConfigAndGitignore(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	res, err := Init("")
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if !res.ConfigCreated || !res.GitignoreUpdated || res.ConfigPath != DefaultPath {
		t.Errorf("res = %+v", res)
	}
	assertFile(t, DefaultPath, DefaultTOML)
	assertFile(t, GitignorePath, ".musubi/backup/\n")
}

func TestF18_Init_DoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(".musubi", 0o755); err != nil {
		t.Fatal(err)
	}
	const existing = "[ui]\neditor = \"cursor\"\n"
	if err := os.WriteFile(DefaultPath, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(GitignorePath, []byte("bin/\n/.musubi/backup\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Init("")
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if res.ConfigCreated || res.GitignoreUpdated {
		t.Errorf("res = %+v, want nothing changed", res)
	}
	assertFile(t, DefaultPath, existing)
	assertFile(t, GitignorePath, "bin/\n/.musubi/backup\n")
}

func TestF18_Init_AppendsToGitignore(t *testing.T) {
	tests := []struct {
		name, before, after string
	}{
		{name: "with trailing newline", before: "bin/\n", after: "bin/\n.musubi/backup/\n"},
		{name: "without trailing newline", before: "bin/", after: "bin/\n.musubi/backup/\n"},
		{name: "similar entry is not the same", before: ".musubi/\n", after: ".musubi/\n.musubi/backup/\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := os.WriteFile(GitignorePath, []byte(tt.before), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := Init(""); err != nil {
				t.Fatalf("Init: %v", err)
			}
			assertFile(t, GitignorePath, tt.after)
		})
	}
}

func TestF18_Init_ExplicitConfigPath(t *testing.T) {
	t.Chdir(t.TempDir())
	path := filepath.Join("conf", "musubi.toml")
	res, err := Init(path)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if res.ConfigPath != path || !res.ConfigCreated {
		t.Errorf("res = %+v", res)
	}
	assertFile(t, path, DefaultTOML)
	if _, err := os.Stat(DefaultPath); !os.IsNotExist(err) {
		t.Errorf("%s should not be created, stat err = %v", DefaultPath, err)
	}
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(got) != want {
		t.Errorf("%s = %q, want %q", path, got, want)
	}
}
