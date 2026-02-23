package index

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func testdataPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "testdata", "index.json")
}

func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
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
