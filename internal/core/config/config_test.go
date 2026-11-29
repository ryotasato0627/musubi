package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestF18_Load_MissingDefaultUsesDefaults(t *testing.T) {
	t.Chdir(t.TempDir())
	got, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(got, Default()) {
		t.Errorf("Load = %+v, want Default()", got)
	}
}

func TestF18_Load_ExplicitMissingIsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.toml")
	_, err := Load(path)
	var cerr *Error
	if !errors.As(err, &cerr) {
		t.Fatalf("Load err = %v, want *Error", err)
	}
}

func TestF18_Load_DefaultPathAndExplicitPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(".musubi", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(DefaultPath, []byte("[ui]\neditor = \"cursor\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("other.toml", []byte("[ui]\neditor = \"vim\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load("")
	if err != nil {
		t.Fatalf("Load default: %v", err)
	}
	if got.UI.Editor != "cursor" {
		t.Errorf("default path editor = %q, want cursor", got.UI.Editor)
	}
	if got.Frontmatter.Profile != "claude-code" {
		t.Errorf("unset key should keep default, profile = %q", got.Frontmatter.Profile)
	}

	got, err = Load("other.toml")
	if err != nil {
		t.Fatalf("Load explicit: %v", err)
	}
	if got.UI.Editor != "vim" {
		t.Errorf("explicit path editor = %q, want vim", got.UI.Editor)
	}
}

func TestF18_Parse(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		wantErr string // 空ならエラーなし
		check   func(t *testing.T, c Config)
	}{
		{name: "empty file is defaults", data: "", check: func(t *testing.T, c Config) {
			if !reflect.DeepEqual(c, Default()) {
				t.Errorf("got %+v, want Default()", c)
			}
		}},
		{name: "lint rules override", data: "[lint.rules]\nW001 = \"error\"\nI001 = \"off\"\n", check: func(t *testing.T, c Config) {
			want := map[string]string{"W001": "error", "I001": "off"}
			if !reflect.DeepEqual(c.Lint.Rules, want) {
				t.Errorf("rules = %v, want %v", c.Lint.Rules, want)
			}
		}},
		{name: "list values", data: "[symlinks]\nallowed_targets = [\"../shared\"]\n[frontmatter]\nextra_keys = [\"x\"]\n", check: func(t *testing.T, c Config) {
			if !reflect.DeepEqual(c.Symlinks.AllowedTargets, []string{"../shared"}) || !reflect.DeepEqual(c.Frontmatter.ExtraKeys, []string{"x"}) {
				t.Errorf("got %+v", c)
			}
		}},
		{name: "invalid toml", data: "[musubi\nschema = 1\n", wantErr: "TOML として解釈できません"},
		{name: "type mismatch", data: "[inference]\nmentions = \"yes\"\n", wantErr: "TOML として解釈できません"},
		{name: "unknown keys are all listed", data: "roots = [\"a\"]\n[ui]\neditr = \"vim\"\n[unknown]\nx = 1\n",
			wantErr: "未知のキーがあります: roots, ui.editr, unknown, unknown.x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse("c.toml", []byte(tt.data))
			if tt.wantErr != "" {
				var cerr *Error
				if !errors.As(err, &cerr) {
					t.Fatalf("err = %v, want *Error", err)
				}
				if !strings.Contains(err.Error(), tt.wantErr) || !strings.Contains(err.Error(), "c.toml") {
					t.Errorf("err = %q, want to contain %q and the path", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			tt.check(t, got)
		})
	}
}

// design.md 7 章の設定例のキーは、すべて未知のキーにならずに読み込める。
func TestF18_Parse_DesignExampleAccepted(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "spec", "design.md"))
	if err != nil {
		t.Fatalf("read design.md: %v", err)
	}
	block := designConfigExample(t, string(doc))
	if _, err := Parse("design.md", []byte(block)); err != nil {
		t.Errorf("design.md 7 章の例を読み込めない: %v", err)
	}
}

// designConfigExample は design.md の「## 7. 設定ファイル」にある toml のコードブロックを返す。
func designConfigExample(t *testing.T, doc string) string {
	t.Helper()
	_, sec, ok := strings.Cut(doc, "## 7. 設定ファイル")
	if !ok {
		t.Fatal("design.md に 7 章が無い")
	}
	_, rest, ok := strings.Cut(sec, "```toml\n")
	if !ok {
		t.Fatal("7 章に toml のコードブロックが無い")
	}
	block, _, ok := strings.Cut(rest, "```")
	if !ok {
		t.Fatal("toml のコードブロックが閉じていない")
	}
	return block
}
