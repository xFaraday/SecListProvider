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
