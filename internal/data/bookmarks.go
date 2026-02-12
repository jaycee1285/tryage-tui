package data

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configDir = ".config/tryage"
const bookmarksFile = "bookmarks.json"

// Bookmarks represents the user's saved directory bookmarks
type Bookmarks struct {
	Paths []string `json:"paths"`
}

// Recents tracks recently used directories (session only)
type Recents struct {
	Paths []string
	max   int
}

// NewRecents creates a new recents tracker
func NewRecents(max int) *Recents {
	return &Recents{
		Paths: make([]string, 0),
		max:   max,
	}
}

// Add adds a path to recents (most recent first)
func (r *Recents) Add(path string) {
	// Remove if already exists
	for i, p := range r.Paths {
		if p == path {
			r.Paths = append(r.Paths[:i], r.Paths[i+1:]...)
			break
		}
	}

	// Add to front
	r.Paths = append([]string{path}, r.Paths...)

	// Trim to max
	if len(r.Paths) > r.max {
		r.Paths = r.Paths[:r.max]
	}
}

// GetConfigPath returns the full path to the config directory
func GetConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, configDir), nil
}

// GetBookmarksPath returns the full path to the bookmarks file
func GetBookmarksPath() (string, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(configPath, bookmarksFile), nil
}

// LoadBookmarks loads bookmarks from the config file
func LoadBookmarks() (*Bookmarks, error) {
	path, err := GetBookmarksPath()
	if err != nil {
		return &Bookmarks{Paths: []string{}}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Bookmarks{Paths: []string{}}, nil
		}
		return &Bookmarks{Paths: []string{}}, err
	}

	var bookmarks Bookmarks
	if err := json.Unmarshal(data, &bookmarks); err != nil {
		return &Bookmarks{Paths: []string{}}, err
	}

	return &bookmarks, nil
}

// SaveBookmarks saves bookmarks to the config file
func SaveBookmarks(bookmarks *Bookmarks) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	// Ensure config directory exists
	if err := os.MkdirAll(configPath, 0755); err != nil {
		return err
	}

	path, err := GetBookmarksPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(bookmarks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// AddBookmark adds a path to bookmarks
func (b *Bookmarks) Add(path string) {
	// Check if already exists
	for _, p := range b.Paths {
		if p == path {
			return
		}
	}
	b.Paths = append(b.Paths, path)
}

// Remove removes a path from bookmarks
func (b *Bookmarks) Remove(path string) {
	for i, p := range b.Paths {
		if p == path {
			b.Paths = append(b.Paths[:i], b.Paths[i+1:]...)
			return
		}
	}
}

// Contains checks if a path is bookmarked
func (b *Bookmarks) Contains(path string) bool {
	for _, p := range b.Paths {
		if p == path {
			return true
		}
	}
	return false
}
