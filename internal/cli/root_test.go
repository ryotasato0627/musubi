package cli

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/config"
)

func TestRun_NFR06_ExitCode(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{name: "version", args: []string{"--version"}, wantCode: ExitOK, wantStdout: "musubi version 1.2.3\n"},
		{name: "no args shows help", args: nil, wantCode: ExitOK, wantStdout: "Usage:"},
		{name: "common options accepted", args: []string{"--config", "c.toml", "--root", "r", "--no-color", "--quiet", "--verbose"}, wantCode: ExitOK},
		{name: "unknown flag is usage error", args: []string{"--unknown"}, wantCode: ExitUsage, wantStderr: "unknown flag: --unknown"},
		{name: "unknown command is usage error", args: []string{"nope"}, wantCode: ExitUsage, wantStderr: "musubi:"},
		{name: "-v is not version", args: []string{"-v"}, wantCode: ExitUsage, wantStderr: "unknown shorthand flag"},
		{name: "unknown flag on subcommand is usage error", args: []string{"init", "--bogus"}, wantCode: ExitUsage, wantStderr: "unknown flag: --bogus"},
		{name: "extra arg to subcommand is usage error", args: []string{"init", "x"}, wantCode: ExitUsage, wantStderr: "musubi:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := Run("1.2.3", tt.args, &stdout, &stderr)
			if got != tt.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %q)", got, tt.wantCode, stderr.String())
			}
			if tt.wantStdout != "" && !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want to contain %q", stdout.String(), tt.wantStdout)
			}
			if tt.wantStderr != "" && !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

// 使い方の誤り・設定エラーは 2、それ以外のエラーは実行時エラーとして 1（ADR-0009）。
func TestExitCode_NFR06_Classification(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "usage error", err: &usageError{err: errors.New("bad flag")}, want: ExitUsage},
		{name: "wrapped usage error", err: fmt.Errorf("x: %w", &usageError{err: errors.New("bad")}), want: ExitUsage},
		{name: "config error", err: &config.Error{Path: "c.toml", Msg: "bad"}, want: ExitUsage},
		{name: "runtime error", err: errors.New("write failed"), want: ExitFailure},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCode(tt.err); got != tt.want {
				t.Errorf("exitCode(%v) = %d, want %d", tt.err, got, tt.want)
			}
		})
	}
}

func TestNewRootCommand_CommonOptions(t *testing.T) {
	var opts GlobalOptions
	cmd := NewRootCommand("dev", &opts, &config.Config{})
	cmd.SetArgs([]string{"--config", "x/config.toml", "--root", "testdata/a/.claude/skills", "--no-color", "--quiet", "--verbose"})
	cmd.SetOut(&bytes.Buffer{})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	want := GlobalOptions{Config: "x/config.toml", Root: "testdata/a/.claude/skills", NoColor: true, Quiet: true, Verbose: true}
	if opts != want {
		t.Errorf("opts = %+v, want %+v", opts, want)
	}
}
