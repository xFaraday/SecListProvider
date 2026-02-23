# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What This Is

SecListProvider is a Go CLI tool (`seclist`) that maintains a curated JSON index of the SecLists wordlist repository and exports absolute paths for use in shell pipelines.

## Build and Test

```bash
go build -o seclist .            # build the binary
go test ./...                    # run all tests
go test ./index -v               # run index package tests
go test ./cmd -v                 # run cmd package tests
go test ./config -v              # run config package tests
go test ./index -run TestSearch  # run a single test
```

## Architecture

- **main.go** -- entry point, global flag parsing (--root, --index), subcommand dispatch via switch on os.Args
- **cmd/** -- one file per subcommand (search, list, get, getrandom, validate). Each exports a function that takes ([]index.Entry, config.Config, []string) and returns an int exit code.
- **index/** -- Entry struct, Load() for JSON parsing, filtering functions: Search(), ByCategory(), ByName(), Random()
- **config/** -- Config struct, Resolve() with precedence: --root flag > SECLISTS_ROOT env > ./SecLists default
- **index.json** -- curated manifest of wordlist entries (name, path, description, tags, category)
- **testdata/index.json** -- test fixture with ~10 entries for unit tests

## Key Conventions

- Zero external dependencies -- stdlib only
- Stdout is exclusively for results (paths, names). All errors/messages go to stderr.
- Exit codes: 0 success, 1 not found, 2 usage/config error
- Subcommand functions return int exit codes, main.go calls os.Exit with the result
