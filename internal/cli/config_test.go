package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ryotasato0627/musubi/internal/core/config"
)

// サブコマンドの実行前に設定を読み込み、設定エラーは終了コード 2 にする（design.md 5.1、ADR-0003）。
func TestF18_ConfigLoading_ExitCode(t *testing.T) {
	tests := []struct {
		name       string
		file       string // .musubi/config.toml の内容。空なら作らない
		args       []string
		wantCode   int
		wantStderr string
		wantEditor string
	}{
		{name: "no config uses defaults", args: []string{"probe"}, wantCode: ExitOK, wantEditor: "vscode"},
		{name: "valid config", file: "[ui]\neditor = \"cursor\"\n", args: []string{"probe"}, wantCode: ExitOK, wantEditor: "cursor"},
		{name: "invalid toml", file: "[ui\n", args: []string{"probe"}, wantCode: ExitUsage, wantStderr: "TOML として解釈できません"},
		{name: "unknown keys", file: "[ui]\neditr = \"x\"\n[foo]\n", args: []string{"probe"}, wantCode: ExitUsage, wantStderr: "未知のキーがあります: ui.editr, foo"},
		{name: "missing --config", args: []string{"--config", "nope.toml", "probe"}, wantCode: ExitUsage, wantStderr: "nope.toml"},
		{name: "root help does not load config", file: "[ui\n", args: nil, wantCode: ExitOK},
		{name: "help command does not load config", file: "[ui\n", args: []string{"help", "probe"}, wantCode: ExitOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if tt.file != "" {
				if err := os.MkdirAll(".musubi", 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(config.DefaultPath, []byte(tt.file), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var opts GlobalOptions
			var cfg config.Config
			root := NewRootCommand("dev", &opts, &cfg)
			var ran bool
			root.AddCommand(&cobra.Command{Use: "probe", RunE: func(*cobra.Command, []string) error { ran = true; return nil }})
			root.SetArgs(tt.args)

			var stdout, stderr bytes.Buffer
			got := execute(root, &stdout, &stderr)
			if got != tt.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %q)", got, tt.wantCode, stderr.String())
			}
			if tt.wantStderr != "" && !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want to contain %q", stderr.String(), tt.wantStderr)
			}
			if tt.wantCode != ExitOK && ran {
				t.Error("command ran despite config error")
			}
			if tt.wantEditor != "" && cfg.UI.Editor != tt.wantEditor {
				t.Errorf("cfg.UI.Editor = %q, want %q", cfg.UI.Editor, tt.wantEditor)
			}
		})
	}
}
