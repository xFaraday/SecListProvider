# SecListProvider Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go CLI tool (`seclist`) that maintains a curated JSON index of SecLists wordlists and exports absolute paths for use in shell pipelines.

**Architecture:** A single Go binary with subcommand dispatch in `main.go`, per-subcommand logic in `cmd/`, index loading and filtering in `index/`, and config resolution in `config/`. Zero external dependencies — stdlib only.

**Tech Stack:** Go stdlib (`encoding/json`, `flag`, `os`, `path/filepath`, `strings`, `math/rand`, `testing`)

---

### Task 1: Project Scaffold

**Files:**
- Create: `go.mod`
- Create: `main.go`

**Step 1: Initialize Go module**

Run: `go mod init seclistprovider`

**Step 2: Create main.go with usage stub**

```go
package main

import (
	"fmt"
	"os"
)

const usage = `Usage: seclist <command> [arguments]

Commands:
  search <query>       Search tags and descriptions for matching wordlists
  list [category]      List categories, or list wordlists within a category
  get <name>           Print the absolute path to a wordlist by name
  getrandom [filter]   Print the absolute path to a random wordlist
  validate             Check that all paths in the index actually exist on disk

Global Flags:
  --root <path>        Override SecLists root directory
  --index <path>       Override index.json location
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
}
```

**Step 3: Verify it builds**

Run: `go build -o seclist .`
Expected: binary `seclist` created with no errors

**Step 4: Verify usage output**

Run: `./seclist`
Expected: usage text printed to stderr, exit code 2

**Step 5: Commit**

```bash
git add go.mod main.go
git commit -m "feat: scaffold project with Go module and usage stub"
```

---

### Task 2: Entry Struct and Index Loader

**Files:**
- Create: `index/entry.go`
- Create: `index/index.go`
- Create: `index/index_test.go`
- Create: `testdata/index.json`

**Step 1: Create test fixture**

Create `testdata/index.json`:

```json
[
  {
    "name": "common.txt",
    "path": "Discovery/Web-Content/common.txt",
    "description": "Common web content paths",
    "tags": ["web", "discovery", "common"],
    "category": "Discovery/Web-Content"
  },
  {
    "name": "xss-payload-list.txt",
    "path": "Fuzzing/XSS/xss-payload-list.txt",
    "description": "XSS payloads for fuzzing",
    "tags": ["xss", "fuzzing", "payload"],
    "category": "Fuzzing/XSS"
  },
  {
    "name": "rockyou.txt",
    "path": "Passwords/Leaked-Databases/rockyou.txt",
    "description": "RockYou leaked password database",
    "tags": ["passwords", "leaked", "rockyou"],
    "category": "Passwords/Leaked-Databases"
  },
  {
    "name": "big.txt",
    "path": "Discovery/Web-Content/big.txt",
    "description": "Large web content discovery list",
    "tags": ["web", "discovery", "large"],
    "category": "Discovery/Web-Content"
  },
  {
    "name": "sqli-authbypass.txt",
    "path": "Fuzzing/Databases/SQLi/sqli-authbypass.txt",
    "description": "SQL injection auth bypass payloads",
    "tags": ["sqli", "fuzzing", "auth", "bypass"],
    "category": "Fuzzing/Databases/SQLi"
  },
  {
    "name": "darkc0de.txt",
    "path": "Passwords/darkc0de.txt",
    "description": "Classic password list",
    "tags": ["passwords", "classic"],
    "category": "Passwords"
  },
  {
    "name": "names.txt",
    "path": "Usernames/names.txt",
    "description": "Common first names",
    "tags": ["usernames", "names"],
    "category": "Usernames"
  },
  {
    "name": "lfi-linux.txt",
    "path": "Fuzzing/LFI/lfi-linux.txt",
    "description": "Linux LFI traversal paths",
    "tags": ["lfi", "linux", "fuzzing", "traversal"],
    "category": "Fuzzing/LFI"
  }
]
```

**Step 2: Write failing tests for Load**

Create `index/index_test.go`:

```go
package index

import (
	"path/filepath"
	"runtime"
	"testing"
)

func testdataPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "testdata", "index.json")
}

func TestLoadSuccess(t *testing.T) {
	entries, err := Load(testdataPath())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(entries) != 8 {
		t.Fatalf("expected 8 entries, got %d", len(entries))
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load("/nonexistent/path/index.json")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	// Write a temp file with invalid JSON
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := writeFile(path, []byte("not json")); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}
```

**Step 3: Run tests to verify they fail**

Run: `go test ./index/ -v`
Expected: FAIL — `Load` not defined

**Step 4: Create entry.go with the Entry struct**

Create `index/entry.go`:

```go
package index

// Entry represents a single wordlist in the index.
type Entry struct {
	Name        string   `json:"name"`
	Path        string   `json:"path"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Category    string   `json:"category"`
}
```

**Step 5: Create index.go with Load function**

Create `index/index.go`:

```go
package index

import (
	"encoding/json"
	"fmt"
	"os"
)

// Load reads and parses the index JSON file at the given path.
func Load(path string) ([]Entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading index: %w", err)
	}

	var entries []Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parsing index: %w", err)
	}

	return entries, nil
}
```

Add helper to test file for the invalid JSON test:

```go
func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}
```

**Step 6: Run tests to verify they pass**

Run: `go test ./index/ -v`
Expected: all 3 tests PASS

**Step 7: Commit**

```bash
git add index/ testdata/
git commit -m "feat: add Entry struct and index Load function with tests"
```

---

### Task 3: Index Filtering Functions (Search, ByCategory, ByName)

**Files:**
- Modify: `index/index.go`
- Modify: `index/index_test.go`

**Step 1: Write failing tests for Search, ByCategory, ByName**

Append to `index/index_test.go`:

```go
func loadTestIndex(t *testing.T) []Entry {
	t.Helper()
	entries, err := Load(testdataPath())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	return entries
}

func TestSearchMatchesTags(t *testing.T) {
	entries := loadTestIndex(t)
	results := Search(entries, "xss")
	if len(results) != 1 {
		t.Fatalf("expected 1 result for 'xss', got %d", len(results))
	}
	if results[0].Name != "xss-payload-list.txt" {
		t.Fatalf("expected xss-payload-list.txt, got %s", results[0].Name)
	}
}

func TestSearchMatchesDescription(t *testing.T) {
	entries := loadTestIndex(t)
	results := Search(entries, "traversal")
	if len(results) != 1 {
		t.Fatalf("expected 1 result for 'traversal', got %d", len(results))
	}
}

func TestSearchCaseInsensitive(t *testing.T) {
	entries := loadTestIndex(t)
	results := Search(entries, "XSS")
	if len(results) != 1 {
		t.Fatalf("expected 1 result for 'XSS' (case-insensitive), got %d", len(results))
	}
}

func TestSearchNoResults(t *testing.T) {
	entries := loadTestIndex(t)
	results := Search(entries, "nonexistent_term_xyz")
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}

func TestSearchMultipleResults(t *testing.T) {
	entries := loadTestIndex(t)
	results := Search(entries, "fuzzing")
	if len(results) != 3 {
		t.Fatalf("expected 3 results for 'fuzzing', got %d", len(results))
	}
}

func TestByCategoryExact(t *testing.T) {
	entries := loadTestIndex(t)
	results := ByCategory(entries, "Discovery/Web-Content")
	if len(results) != 2 {
		t.Fatalf("expected 2 results for Discovery/Web-Content, got %d", len(results))
	}
}

func TestByCategoryPrefix(t *testing.T) {
	entries := loadTestIndex(t)
	results := ByCategory(entries, "Fuzzing")
	if len(results) != 3 {
		t.Fatalf("expected 3 results under Fuzzing, got %d", len(results))
	}
}

func TestByCategoryNoResults(t *testing.T) {
	entries := loadTestIndex(t)
	results := ByCategory(entries, "Nonexistent")
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}

func TestByNameExact(t *testing.T) {
	entries := loadTestIndex(t)
	results := ByName(entries, "rockyou.txt")
	if len(results) != 1 {
		t.Fatalf("expected 1 result for rockyou.txt, got %d", len(results))
	}
}

func TestByNameNoResults(t *testing.T) {
	entries := loadTestIndex(t)
	results := ByName(entries, "doesnotexist.txt")
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test ./index/ -v`
Expected: FAIL — `Search`, `ByCategory`, `ByName` not defined

**Step 3: Implement Search, ByCategory, ByName**

Append to `index/index.go`:

```go
import "strings"
```

(Add `"strings"` to the existing import block.)

```go
// Search returns entries where query matches any tag or the description (case-insensitive substring).
func Search(entries []Entry, query string) []Entry {
	q := strings.ToLower(query)
	var results []Entry
	for _, e := range entries {
		if matchesQuery(e, q) {
			results = append(results, e)
		}
	}
	return results
}

func matchesQuery(e Entry, query string) bool {
	if strings.Contains(strings.ToLower(e.Description), query) {
		return true
	}
	for _, tag := range e.Tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}

// ByCategory returns entries whose category matches exactly or starts with the given prefix followed by "/".
func ByCategory(entries []Entry, category string) []Entry {
	var results []Entry
	for _, e := range entries {
		if e.Category == category || strings.HasPrefix(e.Category, category+"/") {
			results = append(results, e)
		}
	}
	return results
}

// ByName returns entries whose name matches exactly (case-sensitive).
func ByName(entries []Entry, name string) []Entry {
	var results []Entry
	for _, e := range entries {
		if e.Name == name {
			results = append(results, e)
		}
	}
	return results
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./index/ -v`
Expected: all tests PASS

**Step 5: Commit**

```bash
git add index/
git commit -m "feat: add Search, ByCategory, ByName filtering functions with tests"
```

---

### Task 4: Random Selection Function

**Files:**
- Modify: `index/index.go`
- Modify: `index/index_test.go`

**Step 1: Write failing tests for Random**

Append to `index/index_test.go`:

```go
func TestRandomReturnsOneEntry(t *testing.T) {
	entries := loadTestIndex(t)
	result, err := Random(entries)
	if err != nil {
		t.Fatalf("Random failed: %v", err)
	}
	found := false
	for _, e := range entries {
		if e.Name == result.Name {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Random returned entry not in index: %s", result.Name)
	}
}

func TestRandomEmptySlice(t *testing.T) {
	_, err := Random([]Entry{})
	if err == nil {
		t.Fatal("expected error for empty slice, got nil")
	}
}

func TestRandomNilSlice(t *testing.T) {
	_, err := Random(nil)
	if err == nil {
		t.Fatal("expected error for nil slice, got nil")
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test ./index/ -v -run TestRandom`
Expected: FAIL — `Random` not defined

**Step 3: Implement Random**

Add to imports in `index/index.go`:

```go
"math/rand"
```

Append to `index/index.go`:

```go
// Random returns a single random entry from the given slice.
func Random(entries []Entry) (Entry, error) {
	if len(entries) == 0 {
		return Entry{}, fmt.Errorf("no wordlists to choose from")
	}
	return entries[rand.Intn(len(entries))], nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./index/ -v`
Expected: all tests PASS

**Step 5: Commit**

```bash
git add index/
git commit -m "feat: add Random selection function with tests"
```

---

### Task 5: Config Package

**Files:**
- Create: `config/config.go`
- Create: `config/config_test.go`

**Step 1: Write failing tests for Resolve**

Create `config/config_test.go`:

```go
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
```

**Step 2: Run tests to verify they fail**

Run: `go test ./config/ -v`
Expected: FAIL — `Resolve`, `Config`, `DefaultRoot`, `DefaultIndex` not defined

**Step 3: Implement config.go**

Create `config/config.go`:

```go
package config

import "os"

const (
	DefaultRoot  = "./SecLists"
	DefaultIndex = "index.json"
)

// Config holds resolved paths for the tool.
type Config struct {
	Root      string
	IndexPath string
}

// Resolve determines the SecLists root and index path.
// Precedence for root: flagRoot > SECLISTS_ROOT env > DefaultRoot.
// Precedence for index: flagIndex > DefaultIndex.
func Resolve(flagRoot, flagIndex string) Config {
	root := DefaultRoot
	if env := os.Getenv("SECLISTS_ROOT"); env != "" {
		root = env
	}
	if flagRoot != "" {
		root = flagRoot
	}

	indexPath := DefaultIndex
	if flagIndex != "" {
		indexPath = flagIndex
	}

	return Config{
		Root:      root,
		IndexPath: indexPath,
	}
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./config/ -v`
Expected: all 5 tests PASS

**Step 5: Commit**

```bash
git add config/
git commit -m "feat: add config package with root/index path resolution and tests"
```

---

### Task 6: Global Flag Parsing and Subcommand Dispatch in main.go

**Files:**
- Modify: `main.go`

**Step 1: Implement global flag parsing and subcommand dispatch**

Replace `main.go` with:

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"seclistprovider/cmd"
	"seclistprovider/config"
	"seclistprovider/index"
)

const usage = `Usage: seclist <command> [arguments]

Commands:
  search <query>       Search tags and descriptions for matching wordlists
  list [category]      List categories, or list wordlists within a category
  get <name>           Print the absolute path to a wordlist by name
  getrandom [filter]   Print the absolute path to a random wordlist
  validate             Check that all paths in the index actually exist on disk

Global Flags:
  --root <path>        Override SecLists root directory
  --index <path>       Override index.json location
`

func main() {
	var flagRoot, flagIndex string
	args := os.Args[1:]

	// Parse global flags from the front of args
	for len(args) > 0 {
		switch args[0] {
		case "--root":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "error: --root requires a value")
				os.Exit(2)
			}
			flagRoot = args[1]
			args = args[2:]
		case "--index":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "error: --index requires a value")
				os.Exit(2)
			}
			flagIndex = args[1]
			args = args[2:]
		default:
			goto done
		}
	}
done:

	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	cfg := config.Resolve(flagRoot, flagIndex)

	// Validate root exists
	absRoot, err := filepath.Abs(cfg.Root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: resolving root path: %v\n", err)
		os.Exit(2)
	}
	if info, err := os.Stat(absRoot); err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "error: SecLists root directory not found: %s\n", absRoot)
		os.Exit(2)
	}
	cfg.Root = absRoot

	entries, err := index.Load(cfg.IndexPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: loading index: %v\n", err)
		os.Exit(2)
	}

	subcmd := args[0]
	subArgs := args[1:]

	switch subcmd {
	case "search":
		os.Exit(cmd.Search(entries, cfg, subArgs))
	case "list":
		os.Exit(cmd.List(entries, cfg, subArgs))
	case "get":
		os.Exit(cmd.Get(entries, cfg, subArgs))
	case "getrandom":
		os.Exit(cmd.GetRandom(entries, cfg, subArgs))
	case "validate":
		os.Exit(cmd.Validate(entries, cfg, subArgs))
	default:
		fmt.Fprintf(os.Stderr, "error: unknown command %q\n\n", subcmd)
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
}
```

**Step 2: Create cmd package stubs so it compiles**

Create `cmd/search.go`, `cmd/list.go`, `cmd/get.go`, `cmd/getrandom.go`, `cmd/validate.go` — all with stub functions that return 0:

`cmd/search.go`:
```go
package cmd

import (
	"seclistprovider/config"
	"seclistprovider/index"
)

func Search(entries []index.Entry, cfg config.Config, args []string) int {
	return 0
}
```

`cmd/list.go`:
```go
package cmd

import (
	"seclistprovider/config"
	"seclistprovider/index"
)

func List(entries []index.Entry, cfg config.Config, args []string) int {
	return 0
}
```

`cmd/get.go`:
```go
package cmd

import (
	"seclistprovider/config"
	"seclistprovider/index"
)

func Get(entries []index.Entry, cfg config.Config, args []string) int {
	return 0
}
```

`cmd/getrandom.go`:
```go
package cmd

import (
	"seclistprovider/config"
	"seclistprovider/index"
)

func GetRandom(entries []index.Entry, cfg config.Config, args []string) int {
	return 0
}
```

`cmd/validate.go`:
```go
package cmd

import (
	"seclistprovider/config"
	"seclistprovider/index"
)

func Validate(entries []index.Entry, cfg config.Config, args []string) int {
	return 0
}
```

**Step 3: Verify it builds**

Run: `go build -o seclist .`
Expected: compiles successfully

**Step 4: Commit**

```bash
git add main.go cmd/
git commit -m "feat: add global flag parsing, subcommand dispatch, and cmd stubs"
```

---

### Task 7: Implement `search` Subcommand

**Files:**
- Modify: `cmd/search.go`

**Step 1: Implement search**

Replace `cmd/search.go`:

```go
package cmd

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"seclistprovider/config"
	"seclistprovider/index"
)

func Search(entries []index.Entry, cfg config.Config, args []string) int {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	showPath := fs.Bool("path", false, "print absolute paths instead of names")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: seclist search [--path] <query>")
		return 2
	}

	query := fs.Arg(0)
	results := index.Search(entries, query)

	if len(results) == 0 {
		fmt.Fprintf(os.Stderr, "no wordlists match %q\n", query)
		return 1
	}

	for _, e := range results {
		if *showPath {
			fmt.Println(filepath.Join(cfg.Root, e.Path))
		} else {
			fmt.Println(e.Name)
		}
	}
	return 0
}
```

**Step 2: Build and manually test**

Run: `go build -o seclist . && ./seclist --index testdata/index.json --root /tmp search xss`
Expected: prints `xss-payload-list.txt`

**Step 3: Commit**

```bash
git add cmd/search.go
git commit -m "feat: implement search subcommand"
```

---

### Task 8: Implement `list` Subcommand

**Files:**
- Modify: `cmd/list.go`

**Step 1: Implement list**

Replace `cmd/list.go`:

```go
package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"seclistprovider/config"
	"seclistprovider/index"
)

func List(entries []index.Entry, cfg config.Config, args []string) int {
	if len(args) == 0 {
		// List top-level categories
		cats := topLevelCategories(entries)
		for _, c := range cats {
			fmt.Println(c)
		}
		return 0
	}

	category := args[0]
	results := index.ByCategory(entries, category)

	if len(results) == 0 {
		fmt.Fprintf(os.Stderr, "no wordlists in category %q\n", category)
		return 1
	}

	for _, e := range results {
		fmt.Println(e.Name)
	}
	return 0
}

func topLevelCategories(entries []index.Entry) []string {
	seen := make(map[string]bool)
	for _, e := range entries {
		top := e.Category
		if i := strings.Index(top, "/"); i != -1 {
			top = top[:i]
		}
		seen[top] = true
	}

	cats := make([]string, 0, len(seen))
	for c := range seen {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	return cats
}
```

**Step 2: Build and manually test**

Run: `go build -o seclist . && ./seclist --index testdata/index.json --root /tmp list`
Expected: prints `Discovery`, `Fuzzing`, `Passwords`, `Usernames` (sorted)

**Step 3: Commit**

```bash
git add cmd/list.go
git commit -m "feat: implement list subcommand"
```

---

### Task 9: Implement `get` Subcommand

**Files:**
- Modify: `cmd/get.go`

**Step 1: Implement get**

Replace `cmd/get.go`:

```go
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"seclistprovider/config"
	"seclistprovider/index"
)

func Get(entries []index.Entry, cfg config.Config, args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: seclist get <name>")
		return 2
	}

	name := args[0]
	results := index.ByName(entries, name)

	if len(results) == 0 {
		fmt.Fprintf(os.Stderr, "no wordlist named %q\n", name)
		return 1
	}

	for _, e := range results {
		fmt.Println(filepath.Join(cfg.Root, e.Path))
	}
	return 0
}
```

**Step 2: Build and manually test**

Run: `go build -o seclist . && ./seclist --index testdata/index.json --root /tmp get rockyou.txt`
Expected: prints `/tmp/Passwords/Leaked-Databases/rockyou.txt`

**Step 3: Commit**

```bash
git add cmd/get.go
git commit -m "feat: implement get subcommand"
```

---

### Task 10: Implement `getrandom` Subcommand

**Files:**
- Modify: `cmd/getrandom.go`

**Step 1: Implement getrandom**

Replace `cmd/getrandom.go`:

```go
package cmd

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"seclistprovider/config"
	"seclistprovider/index"
)

func GetRandom(entries []index.Entry, cfg config.Config, args []string) int {
	fs := flag.NewFlagSet("getrandom", flag.ContinueOnError)
	category := fs.String("category", "", "filter by category")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	pool := entries

	if *category != "" {
		pool = index.ByCategory(pool, *category)
	}

	if fs.NArg() > 0 {
		query := fs.Arg(0)
		pool = index.Search(pool, query)
	}

	if len(pool) == 0 {
		fmt.Fprintln(os.Stderr, "no wordlists match filter")
		return 1
	}

	entry, err := index.Random(pool)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	fmt.Println(filepath.Join(cfg.Root, entry.Path))
	return 0
}
```

**Step 2: Build and manually test**

Run: `go build -o seclist . && ./seclist --index testdata/index.json --root /tmp getrandom fuzzing`
Expected: prints one of the three Fuzzing entries' absolute paths

**Step 3: Commit**

```bash
git add cmd/getrandom.go
git commit -m "feat: implement getrandom subcommand"
```

---

### Task 11: Implement `validate` Subcommand

**Files:**
- Modify: `cmd/validate.go`

**Step 1: Implement validate**

Replace `cmd/validate.go`:

```go
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"seclistprovider/config"
	"seclistprovider/index"
)

func Validate(entries []index.Entry, cfg config.Config, args []string) int {
	missing := 0
	for _, e := range entries {
		absPath := filepath.Join(cfg.Root, e.Path)
		if _, err := os.Stat(absPath); err != nil {
			fmt.Fprintf(os.Stderr, "missing: %s\n", absPath)
			missing++
		}
	}

	if missing > 0 {
		fmt.Fprintf(os.Stderr, "%d of %d wordlists missing\n", missing, len(entries))
		return 1
	}

	fmt.Fprintf(os.Stderr, "all %d wordlists present\n", len(entries))
	return 0
}
```

**Step 2: Build and manually test**

Run: `go build -o seclist . && ./seclist --index testdata/index.json --root /tmp validate`
Expected: reports 8 of 8 missing (since /tmp doesn't have SecLists files), exit 1

**Step 3: Commit**

```bash
git add cmd/validate.go
git commit -m "feat: implement validate subcommand"
```

---

### Task 12: Cmd Package Tests

**Files:**
- Create: `cmd/cmd_test.go`

**Step 1: Write tests for all subcommands**

Create `cmd/cmd_test.go`:

```go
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
```

**Step 2: Run tests**

Run: `go test ./cmd/ -v`
Expected: all tests PASS

**Step 3: Commit**

```bash
git add cmd/cmd_test.go
git commit -m "feat: add cmd package tests for all subcommands"
```

---

### Task 13: Run Full Test Suite and Final Build

**Step 1: Run all tests**

Run: `go test ./... -v`
Expected: all tests across index/, config/, cmd/ PASS

**Step 2: Build final binary**

Run: `go build -o seclist .`
Expected: clean build, no errors

**Step 3: Create a starter index.json with a few real SecLists entries**

Create `index.json` at the project root with a handful of well-known wordlists:

```json
[
  {
    "name": "common.txt",
    "path": "Discovery/Web-Content/common.txt",
    "description": "Common web content paths from multiple sources",
    "tags": ["web", "discovery", "directories", "common"],
    "category": "Discovery/Web-Content"
  },
  {
    "name": "big.txt",
    "path": "Discovery/Web-Content/big.txt",
    "description": "Large web content discovery list",
    "tags": ["web", "discovery", "directories", "large"],
    "category": "Discovery/Web-Content"
  },
  {
    "name": "rockyou.txt",
    "path": "Passwords/Leaked-Databases/rockyou.txt",
    "description": "RockYou leaked password database",
    "tags": ["passwords", "leaked", "rockyou", "brute-force"],
    "category": "Passwords/Leaked-Databases"
  },
  {
    "name": "darkc0de.txt",
    "path": "Passwords/darkc0de.txt",
    "description": "Classic darkc0de password list",
    "tags": ["passwords", "classic"],
    "category": "Passwords"
  },
  {
    "name": "xss-payload-list.txt",
    "path": "Fuzzing/XSS/xss-payload-list.txt",
    "description": "Comprehensive XSS payload list",
    "tags": ["xss", "fuzzing", "payload", "injection"],
    "category": "Fuzzing/XSS"
  },
  {
    "name": "sqli-authbypass.txt",
    "path": "Fuzzing/Databases/SQLi/sqli-authbypass.txt",
    "description": "SQL injection authentication bypass payloads",
    "tags": ["sqli", "fuzzing", "auth", "bypass", "injection"],
    "category": "Fuzzing/Databases/SQLi"
  },
  {
    "name": "lfi-linux.txt",
    "path": "Fuzzing/LFI/lfi-linux.txt",
    "description": "Linux local file inclusion traversal paths",
    "tags": ["lfi", "linux", "fuzzing", "traversal"],
    "category": "Fuzzing/LFI"
  },
  {
    "name": "names.txt",
    "path": "Usernames/names.txt",
    "description": "Common first names for username enumeration",
    "tags": ["usernames", "names", "enumeration"],
    "category": "Usernames"
  },
  {
    "name": "subdomains-top1million-5000.txt",
    "path": "Discovery/DNS/subdomains-top1million-5000.txt",
    "description": "Top 5000 subdomains for DNS enumeration",
    "tags": ["dns", "subdomain", "discovery", "enumeration"],
    "category": "Discovery/DNS"
  },
  {
    "name": "directory-list-2.3-medium.txt",
    "path": "Discovery/Web-Content/directory-list-2.3-medium.txt",
    "description": "DirBuster medium directory list v2.3",
    "tags": ["web", "discovery", "directories", "dirbuster", "medium"],
    "category": "Discovery/Web-Content"
  }
]
```

**Step 4: Validate against real SecLists**

Run: `./seclist validate`
Expected: reports which entries are present/missing depending on your local SecLists clone

**Step 5: Commit**

```bash
git add index.json
git commit -m "feat: add starter index.json with common SecLists wordlists"
```

---

### Task 14: Update CLAUDE.md

**Files:**
- Modify: `SecLists/CLAUDE.md` (if needed) or create project-level `CLAUDE.md`

**Step 1: Add SecListProvider build/test info to a project-level CLAUDE.md**

Create `CLAUDE.md` at the project root (`/root/coding/SecListProvider/CLAUDE.md`):

```markdown
# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What This Is

SecListProvider is a Go CLI tool (`seclist`) that maintains a curated JSON index of the SecLists wordlist repository and exports absolute paths for use in shell pipelines.

## Build and Test

```bash
go build -o seclist .          # build the binary
go test ./...                  # run all tests
go test ./index -v             # run index package tests
go test ./cmd -v               # run cmd package tests
go test ./config -v            # run config package tests
go test ./index -run TestSearch  # run a single test
```

## Architecture

- **main.go** — entry point, global flag parsing (--root, --index), subcommand dispatch via switch on os.Args
- **cmd/** — one file per subcommand (search, list, get, getrandom, validate). Each exports a function that takes ([]index.Entry, config.Config, []string) and returns an int exit code.
- **index/** — Entry struct, Load() for JSON parsing, filtering functions: Search(), ByCategory(), ByName(), Random()
- **config/** — Config struct, Resolve() with precedence: --root flag > SECLISTS_ROOT env > ./SecLists default
- **index.json** — curated manifest of wordlist entries (name, path, description, tags, category)
- **testdata/index.json** — test fixture with ~10 entries for unit tests

## Key Conventions

- Zero external dependencies — stdlib only
- Stdout is exclusively for results (paths, names). All errors/messages go to stderr.
- Exit codes: 0 success, 1 not found, 2 usage/config error
- Subcommand functions return int exit codes, main.go calls os.Exit with the result
```

**Step 2: Commit**

```bash
git add CLAUDE.md
git commit -m "feat(docs): add project-level CLAUDE.md for SecListProvider"
```
