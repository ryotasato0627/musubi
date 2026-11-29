package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/config"
)

func TestF18_Init_Command(t *testing.T) {
	t.Chdir(t.TempDir())

	var stdout, stderr bytes.Buffer
	if code := Run("dev", []string{"init"}, &stdout, &stderr); code != ExitOK {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	got, err := os.ReadFile(config.DefaultPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	if string(got) != config.DefaultTOML {
		t.Errorf("config = %q, want DefaultTOML", got)
	}
	if !strings.Contains(stdout.String(), "を作成しました") || !strings.Contains(stdout.String(), ".musubi/backup/") {
		t.Errorf("stdout = %q", stdout.String())
	}

	// 2 回目は上書きしない。既存の設定が壊れていても init は動く。
	if err := os.WriteFile(config.DefaultPath, []byte("[broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if code := Run("dev", []string{"init"}, &stdout, &stderr); code != ExitOK {
		t.Fatalf("second init exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "上書きしません") {
		t.Errorf("stdout = %q", stdout.String())
	}
	got, _ = os.ReadFile(config.DefaultPath)
	if string(got) != "[broken" {
		t.Errorf("config was overwritten: %q", got)
	}
}

func TestF18_Init_WithConfigFlag(t *testing.T) {
	t.Chdir(t.TempDir())
	path := filepath.Join("x", "c.toml")
	var stdout, stderr bytes.Buffer
	if code := Run("dev", []string{"--config", path, "init"}, &stdout, &stderr); code != ExitOK {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("config not created at --config path: %v", err)
	}
}
