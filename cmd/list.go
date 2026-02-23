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
