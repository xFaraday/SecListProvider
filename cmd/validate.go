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
