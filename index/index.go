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
