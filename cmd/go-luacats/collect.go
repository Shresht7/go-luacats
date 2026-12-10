package main

import (
	"fmt"
	"go/build"
	"os"
	"path/filepath"
	"strings"
)

// collectGoFiles returns all .go files in source, or the file itself if not a directory
func collectGoFiles(source string) (files []string, isDir bool, err error) {
	info, err := os.Stat(source)
	if err != nil {
		return nil, false, fmt.Errorf("stat %s: %w", source, err)
	}

	if !info.IsDir() {
		return []string{source}, false, nil
	}

	entries, err := os.ReadDir(source)
	if err != nil {
		return nil, true, fmt.Errorf("read directory %s: %w", source, err)
	}

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		matches, err := build.Default.MatchFile(source, name)
		if err != nil {
			return nil, true, fmt.Errorf("check build constraints for %s: %w", filepath.Join(source, name), err)
		}

		if !matches {
			continue
		}

		files = append(files, filepath.Join(source, name))
	}

	return files, true, nil
}
