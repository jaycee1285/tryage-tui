package fs

import (
	"os"
	"path/filepath"
	"sort"
)

// ListDirectory returns sorted entries for a directory (dirs first, then files)
func ListDirectory(path string) ([]Entry, error) {
	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(dirEntries))
	for _, de := range dirEntries {
		info, err := de.Info()
		if err != nil {
			continue
		}

		entryType := TypeFile
		if de.IsDir() {
			entryType = TypeDir
		}

		entries = append(entries, Entry{
			Name:  de.Name(),
			Type:  entryType,
			Size:  info.Size(),
			IsDir: de.IsDir(),
		})
	}

	// Sort: directories first, then files, both alphabetically
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return entries[i].Name < entries[j].Name
	})

	return entries, nil
}

// GetParentDir returns the parent directory of a path
func GetParentDir(path string) string {
	parent := filepath.Dir(path)
	if parent == path {
		return path
	}
	return parent
}

// IsDir checks if a path is a directory
func IsDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// Exists checks if a path exists
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
