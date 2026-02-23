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
