package ui

import (
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"tryage/internal/data"
	"tryage/internal/fs"
)

// ViewMode represents the current view state
type ViewMode int

const (
	ViewMain ViewMode = iota
	ViewSourcePicker
	ViewTargetPicker
	ViewModal
	ViewFilter
	ViewGlobPrompt
	ViewHelp
)

// ModalType represents different modal dialogs
type ModalType int

const (
	ModalNone ModalType = iota
	ModalError
	ModalConflict
	ModalProgress
)

// ConflictChoice represents user's choice for file conflicts
type ConflictChoice int

const (
	ConflictOverwrite ConflictChoice = iota
	ConflictSkip
	ConflictRename
	ConflictCancel
)

// Target represents a destination directory slot
type Target struct {
	Path      string
	Collapsed bool
}

// Model is the main application state
type Model struct {
	// View state
	mode       ViewMode
	width      int
	height     int

	// Source directory
	sourcePath string
	entries    []fs.Entry
	cursor     int

	// Selection
	selected map[string]fs.EntryType // path -> type (file/dir)

	// Targets (up to 4)
	targets      [4]Target
	activeTarget int // 0-3

	// Picker state (reused for source and target pickers)
	pickerPath    string
	pickerEntries []fs.Entry
	pickerCursor  int

	// Filter/search
	filterInput textinput.Model
	filterQuery string
	filtered    []int // indices into entries that match filter

	// Glob prompt
	globInput textinput.Model

	// Modal state
	modalType    ModalType
	modalMessage string
	modalOptions []string
	modalCursor  int

	// Conflict handling
	conflictItem    string
	conflictDest    string
	pendingOps      []fs.Operation
	currentOpIndex  int
	applyToAll      bool
	applyAllChoice  ConflictChoice

	// Error state
	lastError error

	// Bookmarks and recents
	bookmarks *data.Bookmarks
	recents   *data.Recents
}

// NewModel creates a new application model
func NewModel() Model {
	homeDir, _ := os.UserHomeDir()
	if homeDir == "" {
		homeDir = "/"
	}

	filterInput := textinput.New()
	filterInput.Placeholder = "Filter..."
	filterInput.CharLimit = 256

	globInput := textinput.New()
	globInput.Placeholder = "*.txt, *.pdf, etc."
	globInput.CharLimit = 256

	// Load bookmarks (ignore errors, use empty if not found)
	bookmarks, _ := data.LoadBookmarks()
	recents := data.NewRecents(10)

	m := Model{
		mode:         ViewSourcePicker,
		sourcePath:   homeDir,
		selected:     make(map[string]fs.EntryType),
		activeTarget: 0,
		pickerPath:   homeDir,
		filterInput:  filterInput,
		globInput:    globInput,
		bookmarks:    bookmarks,
		recents:      recents,
	}

	// Initialize targets as unset and expanded
	for i := range m.targets {
		m.targets[i] = Target{Path: "", Collapsed: false}
	}

	return m
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		m.loadPickerEntries(),
	)
}

// loadPickerEntries loads directory entries for the picker
func (m Model) loadPickerEntries() tea.Cmd {
	return func() tea.Msg {
		entries, err := fs.ListDirectory(m.pickerPath)
		if err != nil {
			return errMsg{err}
		}
		return pickerEntriesMsg{entries}
	}
}

// loadSourceEntries loads directory entries for the source view
func (m Model) loadSourceEntries() tea.Cmd {
	return func() tea.Msg {
		entries, err := fs.ListDirectory(m.sourcePath)
		if err != nil {
			return errMsg{err}
		}
		return sourceEntriesMsg{entries}
	}
}

// Message types
type errMsg struct{ error }
type pickerEntriesMsg struct{ entries []fs.Entry }
type sourceEntriesMsg struct{ entries []fs.Entry }
type operationCompleteMsg struct{ err error }
type conflictMsg struct {
	item string
	dest string
}

// SelectedCount returns the number of selected items
func (m Model) SelectedCount() int {
	return len(m.selected)
}

// ActiveTargetPath returns the path of the active target
func (m Model) ActiveTargetPath() string {
	return m.targets[m.activeTarget].Path
}

// HasActiveTarget returns true if the active target has a path set
func (m Model) HasActiveTarget() bool {
	return m.targets[m.activeTarget].Path != ""
}

// VisibleEntries returns the entries to display (filtered or all)
func (m Model) VisibleEntries() []fs.Entry {
	if m.filterQuery == "" || len(m.filtered) == 0 {
		return m.entries
	}
	visible := make([]fs.Entry, len(m.filtered))
	for i, idx := range m.filtered {
		visible[i] = m.entries[idx]
	}
	return visible
}

// GetActualIndex converts a visible index to the actual entries index
func (m Model) GetActualIndex(visibleIdx int) int {
	if m.filterQuery == "" || len(m.filtered) == 0 {
		return visibleIdx
	}
	if visibleIdx < len(m.filtered) {
		return m.filtered[visibleIdx]
	}
	return visibleIdx
}

// GetEntryPath returns the full path for an entry
func (m Model) GetEntryPath(e fs.Entry) string {
	return filepath.Join(m.sourcePath, e.Name)
}
