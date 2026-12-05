package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type DiscoveryOptions struct {
	Recursive bool
}

func Discover(path string, options DiscoveryOptions) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("inspect input path: %w", err)
	}

	if !info.IsDir() {
		if !isSupportedFile(path) {
			return nil, fmt.Errorf("unsupported manifest file: %s", path)
		}

		return []string{path}, nil
	}

	var files []string

	err = filepath.WalkDir(path, func(
		currentPath string,
		entry os.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			if currentPath == path {
				return nil
			}

			if !options.Recursive {
				return filepath.SkipDir
			}

			return nil
		}

		if !entry.Type().IsRegular() {
			return nil
		}

		if isSupportedFile(currentPath) {
			files = append(files, currentPath)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("discover manifest files: %w", err)
	}

	sort.Strings(files)

	return files, nil
}

func isSupportedFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".yaml", ".yml", ".json":
		return true
	default:
		return false
	}
}
