package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsDotEnvFromModuleRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/tmp\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := "MOCKLEDGER_HTTP_ADDR=:9099\nMOCKLEDGER_SANDBOX_ENABLED=true\nMOCKLEDGER_CHAIN_ID=31337\n"
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "cmd", "api")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	unset(t, "MOCKLEDGER_HTTP_ADDR")
	unset(t, "MOCKLEDGER_SANDBOX_ENABLED")
	unset(t, "MOCKLEDGER_CHAIN_ID")
	t.Setenv("MOCKLEDGER_LOG_LEVEL", "warn")

	t.Chdir(sub)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":9099" {
		t.Fatalf("HTTPAddr = %q, want :9099 from .env", cfg.HTTPAddr)
	}
	if !cfg.SandboxEnabled {
		t.Fatal("SandboxEnabled = false, want true from .env")
	}
	if cfg.ChainID != 31337 {
		t.Fatalf("ChainID = %d, want 31337 from .env", cfg.ChainID)
	}
	if cfg.LogLevel != "warn" {
		t.Fatalf("LogLevel = %q, want warn from the process environment", cfg.LogLevel)
	}
}

func TestLoadWithoutDotEnv(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/tmp\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	unset(t, "MOCKLEDGER_HTTP_ADDR")
	unset(t, "MOCKLEDGER_SANDBOX_ENABLED")

	t.Chdir(root)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q, want default :8080", cfg.HTTPAddr)
	}
	if cfg.SandboxEnabled {
		t.Fatal("SandboxEnabled = true, want false when unset")
	}
}

func TestApplyEnvFileRejectsMalformedLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("NOT A PAIR\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := applyEnvFile(path); err == nil {
		t.Fatal("expected an error for a line without '='")
	}
}

func unset(t *testing.T, key string) {
	t.Helper()
	val, ok := os.LookupEnv(key)
	t.Cleanup(func() {
		if ok {
			os.Setenv(key, val)
		} else {
			os.Unsetenv(key)
		}
	})
	os.Unsetenv(key)
}
