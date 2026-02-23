# SecListProvider Design

A Go CLI tool that maintains a curated index of SecLists wordlists and exports absolute paths for use in shell pipelines.

## Constraints

- Go, stdlib only, zero external dependencies
- Pipe-friendly: stdout is exclusively for results, stderr for errors
- Single curated JSON manifest as the source of truth

## Data Model

The `index.json` manifest is an array of wordlist entries:

```json
[
  {
    "name": "common.txt",
    "path": "Discovery/Web-Content/common.txt",
    "description": "Common web content paths from multiple sources",
    "tags": ["web", "discovery", "directories", "common"],
    "category": "Discovery/Web-Content"
  }
]
```

Fields:
- **name**: filename (for display and exact lookup)
- **path**: relative path from the SecLists root (joined with configured root to produce absolute path)
- **description**: human-curated one-liner
- **tags**: keywords for search
- **category**: derived from directory path, enables category browsing

Root path resolution precedence: `--root` flag > `SECLISTS_ROOT` env var > default `./SecLists`.

## CLI Interface

Binary name: `seclist`

```
seclist search <query>       Search tags and descriptions for matching wordlists
seclist list [category]      List categories, or list wordlists within a category
seclist get <name>           Print the absolute path to a wordlist by name
seclist getrandom [filter]   Print the absolute path to a random wordlist
seclist validate             Check that all paths in the index actually exist on disk
```

### Subcommand Details

- **search**: case-insensitive substring match against tags and description. Prints matching names, one per line. `--path` flag prints absolute paths instead.
- **list**: no args prints top-level categories. With a category argument, lists wordlists in that category.
- **get**: prints the absolute path. Multiple matches print all paths. Exit 1 if not found.
- **getrandom**: no args picks from entire index. Positional arg filters by tag/description (same as search). `--category` flag filters by category. Prints one absolute path. Exit 1 if no matches.
- **validate**: checks every entry's path exists on disk. Reports missing files to stderr. Exit 1 if any missing.

### Global Flags

- `--root <path>`: override SecLists root directory
- `--index <path>`: override index.json location

### Output Contract

Default output is plain text, one result per line. `get` and `getrandom` output only paths so `ffuf -w $(seclist get common.txt)` works.

## Architecture

```
SecListProvider/
├── main.go                 # Entry point, subcommand dispatch
├── go.mod
├── cmd/
│   ├── search.go           # seclist search
│   ├── list.go             # seclist list
│   ├── get.go              # seclist get
│   ├── getrandom.go        # seclist getrandom
│   └── validate.go         # seclist validate
├── index/
│   ├── index.go            # Load/parse index.json, filtering, lookup
│   └── entry.go            # Wordlist entry struct
├── config/
│   └── config.go           # Root path resolution (flag > env > default)
├── index.json              # The curated manifest
└── SecLists/               # The wordlist repo (not our code)
```

### Package Responsibilities

- **main**: parses os.Args to identify subcommand, handles global flags, delegates to cmd functions. No third-party CLI framework.
- **cmd**: each subcommand is a function receiving parsed args and a loaded index. Own flag parsing via flag.FlagSet.
- **index**: owns Entry struct, loads index.json via encoding/json, exposes: Search(query), ByCategory(category), ByName(name), Random(entries).
- **config**: resolves SecLists root and index file path.

### Data Flow

```
main.go -> parse global flags -> config.Resolve() -> index.Load(path)
        -> switch subcommand -> cmd.X(index, args) -> filtered entries -> stdout
```

Single-threaded, no goroutines. Index loads once, filters run against in-memory slice.

## Error Handling

- All errors to stderr. Stdout reserved for results.
- Exit 0: success. Exit 1: not found / no matches. Exit 2: usage/config error.
- Missing index.json: error to stderr, exit 2. No auto-generation.
- SecLists root doesn't exist: error to stderr, exit 2.
- get with multiple name matches: print all paths (not an error).
- getrandom with no matches: error to stderr, exit 1.
- validate with missing files: list each to stderr, summary count, exit 1.
- Unknown subcommand / no args: usage to stderr, exit 2.

## Testing

Stdlib `testing` package only.

- **index package**: test Load, Search, ByCategory, ByName, Random against a fixture of ~10 entries. Verify case-insensitivity, empty results.
- **config package**: test precedence (env vars, flags, defaults).
- **cmd package**: pass pre-loaded index, capture stdout, verify output format.
- **testdata/index.json**: small fixture with ~10 entries pointing to fake paths.
- **validate subcommand**: serves as integration test against real index + SecLists directory.

```bash
go test ./...          # all tests
go test ./index        # single package
```
