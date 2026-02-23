package cmd

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"seclistprovider/config"
	"seclistprovider/index"
)

var testEntries = []index.Entry{
	{Name: "common.txt", Path: "Discovery/Web-Content/common.txt", Description: "Common web content paths", Tags: []string{"web", "discovery"}, Category: "Discovery/Web-Content"},
	{Name: "xss.txt", Path: "Fuzzing/XSS/xss.txt", Description: "XSS payloads", Tags: []string{"xss", "fuzzing"}, Category: "Fuzzing/XSS"},
	{Name: "rockyou.txt", Path: "Passwords/rockyou.txt", Description: "Leaked passwords", Tags: []string{"passwords", "leaked"}, Category: "Passwords"},
}

var testCfg = config.Config{Root: "/seclists", IndexPath: "index.json"}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestSearchCmd(t *testing.T) {
	out := captureStdout(t, func() {
		code := Search(testEntries, testCfg, []string{"xss"})
		if code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
	})
	if strings.TrimSpace(out) != "xss.txt" {
		t.Fatalf("expected 'xss.txt', got %q", strings.TrimSpace(out))
	}
}

func TestSearchCmdWithPath(t *testing.T) {
	out := captureStdout(t, func() {
		code := Search(testEntries, testCfg, []string{"--path", "xss"})
		if code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
	})
	if strings.TrimSpace(out) != "/seclists/Fuzzing/XSS/xss.txt" {
		t.Fatalf("expected '/seclists/Fuzzing/XSS/xss.txt', got %q", strings.TrimSpace(out))
	}
}

func TestSearchCmdNoMatch(t *testing.T) {
	code := Search(testEntries, testCfg, []string{"nonexistent"})
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
}

func TestListCmdTopLevel(t *testing.T) {
	out := captureStdout(t, func() {
		code := List(testEntries, testCfg, []string{})
		if code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
	})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 categories, got %d: %v", len(lines), lines)
	}
}

func TestListCmdCategory(t *testing.T) {
	out := captureStdout(t, func() {
		code := List(testEntries, testCfg, []string{"Passwords"})
		if code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
	})
	if strings.TrimSpace(out) != "rockyou.txt" {
		t.Fatalf("expected 'rockyou.txt', got %q", strings.TrimSpace(out))
	}
}

func TestGetCmd(t *testing.T) {
	out := captureStdout(t, func() {
		code := Get(testEntries, testCfg, []string{"rockyou.txt"})
		if code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
	})
	if strings.TrimSpace(out) != "/seclists/Passwords/rockyou.txt" {
		t.Fatalf("expected '/seclists/Passwords/rockyou.txt', got %q", strings.TrimSpace(out))
	}
}

func TestGetCmdNotFound(t *testing.T) {
	code := Get(testEntries, testCfg, []string{"nope.txt"})
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
}

func TestGetRandomCmd(t *testing.T) {
	out := captureStdout(t, func() {
		code := GetRandom(testEntries, testCfg, []string{})
		if code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
	})
	path := strings.TrimSpace(out)
	if !strings.HasPrefix(path, "/seclists/") {
		t.Fatalf("expected path starting with /seclists/, got %q", path)
	}
}

func TestGetRandomCmdWithFilter(t *testing.T) {
	out := captureStdout(t, func() {
		code := GetRandom(testEntries, testCfg, []string{"xss"})
		if code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
	})
	if strings.TrimSpace(out) != "/seclists/Fuzzing/XSS/xss.txt" {
		t.Fatalf("expected xss path, got %q", strings.TrimSpace(out))
	}
}

func TestGetRandomCmdNoMatch(t *testing.T) {
	code := GetRandom(testEntries, testCfg, []string{"nonexistent"})
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
}

func TestValidateCmdAllMissing(t *testing.T) {
	code := Validate(testEntries, testCfg, []string{})
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
}
