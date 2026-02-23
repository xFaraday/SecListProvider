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
