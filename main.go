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
