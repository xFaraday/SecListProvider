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
