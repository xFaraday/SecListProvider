package config

import (
	"os"
	"testing"
)

func TestResolveFlagOverridesAll(t *testing.T) {
	t.Setenv("SECLISTS_ROOT", "/env/path")
	cfg := Resolve("/flag/path", "")
	if cfg.Root != "/flag/path" {
		t.Fatalf("expected /flag/path, got %s", cfg.Root)
	}
}

func TestResolveEnvOverridesDefault(t *testing.T) {
	t.Setenv("SECLISTS_ROOT", "/env/path")
	cfg := Resolve("", "")
	if cfg.Root != "/env/path" {
		t.Fatalf("expected /env/path, got %s", cfg.Root)
	}
}

func TestResolveDefaultWhenNoOverride(t *testing.T) {
	os.Unsetenv("SECLISTS_ROOT")
	cfg := Resolve("", "")
	if cfg.Root != DefaultRoot {
		t.Fatalf("expected %s, got %s", DefaultRoot, cfg.Root)
	}
}

func TestResolveIndexFlagOverride(t *testing.T) {
	cfg := Resolve("", "/custom/index.json")
	if cfg.IndexPath != "/custom/index.json" {
		t.Fatalf("expected /custom/index.json, got %s", cfg.IndexPath)
	}
}

func TestResolveIndexDefault(t *testing.T) {
	cfg := Resolve("", "")
	if cfg.IndexPath != DefaultIndex {
		t.Fatalf("expected %s, got %s", DefaultIndex, cfg.IndexPath)
	}
}
