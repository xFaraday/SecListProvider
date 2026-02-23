package config

import "os"

const (
	DefaultRoot  = "./SecLists"
	DefaultIndex = "index.json"
)

// Config holds resolved paths for the tool.
type Config struct {
	Root      string
	IndexPath string
}

// Resolve determines the SecLists root and index path.
// Precedence for root: flagRoot > SECLISTS_ROOT env > DefaultRoot.
// Precedence for index: flagIndex > DefaultIndex.
func Resolve(flagRoot, flagIndex string) Config {
	root := DefaultRoot
	if env := os.Getenv("SECLISTS_ROOT"); env != "" {
		root = env
	}
	if flagRoot != "" {
		root = flagRoot
	}

	indexPath := DefaultIndex
	if flagIndex != "" {
		indexPath = flagIndex
	}

	return Config{
		Root:      root,
		IndexPath: indexPath,
	}
}
