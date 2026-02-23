package index

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strings"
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

// Random returns a single random entry from the given slice.
func Random(entries []Entry) (Entry, error) {
	if len(entries) == 0 {
		return Entry{}, fmt.Errorf("no wordlists to choose from")
	}
	return entries[rand.Intn(len(entries))], nil
}
