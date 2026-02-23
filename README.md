# SecListProvider

> CLI tool that indexes SecLists wordlists and exports absolute paths for shell pipelines.

## Overview

SecListProvider (`seclist`) maintains a curated JSON index of the [SecLists](https://github.com/danielmiessler/SecLists) wordlist repository. It resolves wordlist names to absolute filesystem paths, making it trivial to feed wordlists into tools like `ffuf`, `gobuster`, `hydra`, and `wfuzz` without remembering directory structures.

- **Zero external dependencies** -- Go stdlib only, single static binary
- **Pipe-friendly** -- stdout carries only results (paths, names); all errors go to stderr
- **Curated index** -- a hand-maintained `index.json` manifest with descriptions and tags

```bash
ffuf -u https://target/FUZZ -w $(seclist get common.txt)
```

## Architecture

```mermaid
graph TD
    A[seclist CLI] --> B[main.go<br>Global flag parsing<br>Subcommand dispatch]
    B --> C[config.Resolve<br>--root flag / SECLISTS_ROOT env / default]
    B --> D[index.Load<br>Parse index.json]
    D --> E[In-memory Entry slice]
    E --> F[cmd/search.go<br>Tag and description matching]
    E --> G[cmd/list.go<br>Category browsing]
    E --> H[cmd/get.go<br>Name to path lookup]
    E --> I[cmd/getrandom.go<br>Random selection]
    E --> J[cmd/validate.go<br>Disk existence check]
    F --> K[stdout: names or paths]
    G --> K
    H --> K
    I --> K
    J --> L[stderr: validation report]
```

```mermaid
graph LR
    A[CLI args] --> B[Parse global flags<br>--root, --index]
    B --> C[config.Resolve]
    C --> D[index.Load]
    D --> E{Subcommand?}
    E -->|search| F[index.Search]
    E -->|list| G[index.ByCategory]
    E -->|get| H[index.ByName]
    E -->|getrandom| I[index.Random]
    E -->|validate| J[os.Stat each path]
    F --> K[Print results to stdout]
    G --> K
    H --> K
    I --> K
    J --> L[Report to stderr]
```

### Core Concepts

| Concept | Description |
|---------|-------------|
| **Entry** | A single wordlist record: name, relative path, description, tags, category |
| **index.json** | Curated JSON manifest -- the source of truth for all lookups |
| **Root** | The SecLists directory on disk. Paths in `index.json` are relative to this root. |
| **Config precedence** | `--root` flag > `SECLISTS_ROOT` env var > `./SecLists` default |

## Quick Start

### Prerequisites

- **Go 1.22+** (build only -- the compiled binary has no runtime dependencies)
- **Git** (to clone with the SecLists submodule)

### Installation

```bash
git clone --recurse-submodules https://github.com/xFaraday/SecListProvider.git
cd SecListProvider
go build -o seclist .
```

Copy the binary somewhere on your `PATH`:

```bash
sudo cp seclist /usr/local/bin/
```

If you already have SecLists elsewhere on disk, point to it:

```bash
export SECLISTS_ROOT=/opt/SecLists
```

### Verify the installation

```bash
seclist validate
# all 10 wordlists present
```

## Usage

### `seclist get <name>` -- Resolve a wordlist path

Print the absolute path to a wordlist by its index name. Designed for command substitution.

```bash
seclist get common.txt
# /home/user/SecListProvider/SecLists/Discovery/Web-Content/common.txt

ffuf -u https://target/FUZZ -w $(seclist get common.txt)
gobuster dir -u https://target -w $(seclist get big.txt)
hydra -L $(seclist get names.txt) -P $(seclist get rockyou.txt) target ssh
```

### `seclist search <query>` -- Find wordlists by keyword

Case-insensitive substring search against tags and descriptions. Prints matching names by default.

```bash
seclist search xss
# xss-payload-list.txt

seclist search injection
# xss-payload-list.txt
# sqli-authbypass.txt

seclist search --path fuzzing
# /home/user/SecListProvider/SecLists/Fuzzing/XSS/xss-payload-list.txt
# /home/user/SecListProvider/SecLists/Fuzzing/Databases/SQLi/sqli-authbypass.txt
# /home/user/SecListProvider/SecLists/Fuzzing/LFI/lfi-linux.txt
```

### `seclist list [category]` -- Browse categories

With no arguments, list top-level categories. With a category, list wordlists in it.

```bash
seclist list
# Discovery
# Fuzzing
# Passwords
# Usernames

seclist list Fuzzing
# xss-payload-list.txt
# sqli-authbypass.txt
# lfi-linux.txt

seclist list Discovery/Web-Content
# common.txt
# big.txt
# directory-list-2.3-medium.txt
```

### `seclist getrandom [filter]` -- Pick a random wordlist

Print the absolute path to a random wordlist from the index. Optionally filter by keyword or category.

```bash
seclist getrandom
# /home/user/SecListProvider/SecLists/Passwords/darkc0de.txt

seclist getrandom fuzzing
# /home/user/SecListProvider/SecLists/Fuzzing/LFI/lfi-linux.txt

seclist getrandom --category Passwords
# /home/user/SecListProvider/SecLists/Passwords/Leaked-Databases/rockyou.txt
```

### `seclist validate` -- Check index integrity

Verify every entry in `index.json` exists on disk. Reports missing files to stderr.

```bash
seclist validate
# all 10 wordlists present

# If files are missing:
seclist validate
# missing: /home/user/SecListProvider/SecLists/Passwords/Leaked-Databases/rockyou.txt
# 1 of 10 wordlists missing
```

### Global Flags

| Flag | Description |
|------|-------------|
| `--root <path>` | Override the SecLists root directory |
| `--index <path>` | Override the `index.json` file location |

Global flags must appear **before** the subcommand:

```bash
seclist --root /opt/SecLists get common.txt
seclist --index ./custom-index.json search dns
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `SECLISTS_ROOT` | Path to the SecLists directory. Overridden by `--root`. |

### Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Success |
| `1` | Not found / no matches |
| `2` | Usage or configuration error |

## The Index

`index.json` is a hand-curated JSON array at the project root. Each entry describes one wordlist:

```json
{
  "name": "common.txt",
  "path": "Discovery/Web-Content/common.txt",
  "description": "Common web content paths from multiple sources",
  "tags": ["web", "discovery", "directories", "common"],
  "category": "Discovery/Web-Content"
}
```

| Field | Purpose |
|-------|---------|
| `name` | Display name and lookup key for `get` |
| `path` | Relative path from SecLists root (joined with root to produce absolute path) |
| `description` | One-line summary, searched by `search` |
| `tags` | Keywords, searched by `search` |
| `category` | Directory-derived grouping, used by `list` and `getrandom --category` |

To add a wordlist, append an entry to `index.json` and run `seclist validate` to confirm the file exists.

## Project Structure

```
SecListProvider/
  main.go              Entry point, global flag parsing, subcommand dispatch
  go.mod               Go module (seclistprovider, Go 1.22)
  index.json           Curated wordlist manifest
  cmd/
    search.go          seclist search -- tag/description matching
    list.go            seclist list -- category browsing
    get.go             seclist get -- name-to-path resolution
    getrandom.go       seclist getrandom -- random selection with filters
    validate.go        seclist validate -- disk existence checks
    cmd_test.go        Tests for all subcommands
  index/
    entry.go           Entry struct definition
    index.go           Load, Search, ByCategory, ByName, Random
    index_test.go      Index package tests
  config/
    config.go          Config struct and Resolve() precedence logic
    config_test.go     Config package tests
  testdata/
    index.json         Test fixture (~8 entries for unit tests)
  SecLists/            SecLists repository (git submodule)
```

## Development

### Build

```bash
go build -o seclist .
```

### Run Tests

```bash
go test ./...                      # all packages
go test ./index -v                 # index package with verbose output
go test ./cmd -v                   # cmd package with verbose output
go test ./config -v                # config package with verbose output
go test ./index -run TestSearch    # single test
```

### Design Decisions

- **No CLI framework.** Global flags are parsed manually from `os.Args`. Each subcommand uses `flag.FlagSet` for its own flags. This avoids any external dependency.
- **Subcommands return exit codes.** Each `cmd` function returns an `int`, and `main.go` calls `os.Exit` with the result. This keeps subcommand logic testable without process-level exits.
- **stdout is sacred.** Only machine-consumable results (paths, names) go to stdout. Everything else -- errors, validation reports, usage text -- goes to stderr. This makes command substitution reliable.
- **Single-threaded.** The index loads once into memory, and all filtering runs against the in-memory slice. No goroutines, no concurrency. The index is small and lookups are fast.

### Adding a New Subcommand

1. Create `cmd/<name>.go` with a function matching the signature: `func Name(entries []index.Entry, cfg config.Config, args []string) int`
2. Add a `case` to the `switch` in `main.go`
3. Add the command to the `usage` string in `main.go`
4. Write tests in `cmd/cmd_test.go`

## Troubleshooting

**"SecLists root directory not found"**
The tool cannot find the SecLists directory. Ensure the submodule is initialized:
```bash
git submodule update --init
```
Or point to your existing SecLists installation:
```bash
export SECLISTS_ROOT=/path/to/SecLists
```

**"error: loading index"**
The `index.json` file is missing or contains invalid JSON. Verify it exists at the project root (or at the path specified by `--index`).

**"no wordlist named ..."**
The name must match an entry in `index.json` exactly (case-sensitive). Use `seclist search` to find available wordlists, then use the exact name with `seclist get`.

**validate reports missing files**
Some wordlists in `index.json` may reference files not present in your SecLists clone (e.g., large leaked databases excluded from the default checkout). Either remove those entries from `index.json` or obtain the missing files.

## Contributing

1. Fork the repository
2. Add or update entries in `index.json`
3. Run `seclist validate` to confirm paths resolve
4. Run `go test ./...` to verify all tests pass
5. Submit a pull request

## License

See the [repository](https://github.com/xFaraday/SecListProvider) for license details.
