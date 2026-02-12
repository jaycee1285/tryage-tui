package ui

import (
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"tryage/internal/data"
	"tryage/internal/fs"
)

// Update handles all messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case errMsg:
		m.lastError = msg.error
		m.modalType = ModalError
		m.modalMessage = msg.Error()
		m.mode = ViewModal
		return m, nil

	case pickerEntriesMsg:
		m.pickerEntries = msg.entries
		m.pickerCursor = 0
		return m, nil

	case sourceEntriesMsg:
		m.entries = msg.entries
		m.cursor = 0
		m.filterQuery = ""
		m.filtered = nil
		return m, nil

	case operationCompleteMsg:
		if msg.err != nil {
			m.modalType = ModalError
			m.modalMessage = msg.err.Error()
			m.mode = ViewModal
		} else {
			// Success: clear selection
			m.selected = make(map[string]fs.EntryType)
			m.mode = ViewMain
		}
		return m, m.loadSourceEntries()

	case conflictMsg:
		m.conflictItem = msg.item
		m.conflictDest = msg.dest
		m.modalType = ModalConflict
		m.modalOptions = []string{"Overwrite", "Skip", "Rename", "Cancel batch"}
		m.modalCursor = 0
		m.mode = ViewModal
		return m, nil

	case operationStepCompleteMsg:
		return m.executeNextOperation()
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global quit
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	switch m.mode {
	case ViewSourcePicker, ViewTargetPicker:
		return m.handlePickerKey(msg)
	case ViewMain:
		return m.handleMainKey(msg)
	case ViewModal:
		return m.handleModalKey(msg)
	case ViewFilter:
		return m.handleFilterKey(msg)
	case ViewGlobPrompt:
		return m.handleGlobKey(msg)
	case ViewHelp:
		return m.handleHelpKey(msg)
	}

	return m, nil
}

func (m Model) handlePickerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc":
		if m.mode == ViewSourcePicker {
			return m, tea.Quit
		}
		m.mode = ViewMain
		return m, nil

	case "up", "k":
		if m.pickerCursor > 0 {
			m.pickerCursor--
		}
		return m, nil

	case "down", "j":
		if m.pickerCursor < len(m.pickerEntries)-1 {
			m.pickerCursor++
		}
		return m, nil

	case "enter":
		if len(m.pickerEntries) == 0 {
			return m, nil
		}
		entry := m.pickerEntries[m.pickerCursor]
		if entry.IsDir {
			m.pickerPath = filepath.Join(m.pickerPath, entry.Name)
			return m, m.loadPickerEntries()
		}
		return m, nil

	case "backspace":
		parent := fs.GetParentDir(m.pickerPath)
		if parent != m.pickerPath {
			m.pickerPath = parent
			return m, m.loadPickerEntries()
		}
		return m, nil

	case " ":
		// Select this directory
		if m.mode == ViewSourcePicker {
			m.sourcePath = m.pickerPath
			m.recents.Add(m.pickerPath)
			m.mode = ViewMain
			return m, m.loadSourceEntries()
		} else if m.mode == ViewTargetPicker {
			m.targets[m.activeTarget].Path = m.pickerPath
			m.recents.Add(m.pickerPath)
			m.mode = ViewMain
			return m, nil
		}
		return m, nil
	}

	return m, nil
}

func (m Model) handleMainKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	visible := m.VisibleEntries()

	switch msg.String() {
	case "q":
		return m, tea.Quit

	case "?":
		m.mode = ViewHelp
		return m, nil

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil

	case "down", "j":
		if m.cursor < len(visible)-1 {
			m.cursor++
		}
		return m, nil

	case "enter":
		if len(visible) == 0 {
			return m, nil
		}
		entry := visible[m.cursor]
		if entry.IsDir {
			m.sourcePath = filepath.Join(m.sourcePath, entry.Name)
			return m, m.loadSourceEntries()
		}
		return m, nil

	case "backspace":
		parent := fs.GetParentDir(m.sourcePath)
		if parent != m.sourcePath {
			m.sourcePath = parent
			return m, m.loadSourceEntries()
		}
		return m, nil

	case " ":
		if len(visible) == 0 {
			return m, nil
		}
		entry := visible[m.cursor]
		path := m.GetEntryPath(entry)
		if _, exists := m.selected[path]; exists {
			delete(m.selected, path)
		} else {
			m.selected[path] = entry.Type
		}
		// Move cursor down after toggle
		if m.cursor < len(visible)-1 {
			m.cursor++
		}
		return m, nil

	case "a":
		// Select all visible
		for _, entry := range visible {
			path := m.GetEntryPath(entry)
			m.selected[path] = entry.Type
		}
		return m, nil

	case "i":
		// Invert selection
		for _, entry := range visible {
			path := m.GetEntryPath(entry)
			if _, exists := m.selected[path]; exists {
				delete(m.selected, path)
			} else {
				m.selected[path] = entry.Type
			}
		}
		return m, nil

	case "s":
		// Open source picker
		m.pickerPath = m.sourcePath
		m.mode = ViewSourcePicker
		return m, m.loadPickerEntries()

	case "t":
		// Open target picker
		homeDir, _ := filepath.Abs("~")
		if homeDir == "~" {
			homeDir = "/home"
		}
		m.pickerPath = m.sourcePath
		m.mode = ViewTargetPicker
		return m, m.loadPickerEntries()

	case "1", "2", "3", "4":
		idx := int(msg.String()[0] - '1')
		m.activeTarget = idx
		return m, nil

	case "left":
		m.targets[m.activeTarget].Collapsed = true
		return m, nil

	case "right":
		m.targets[m.activeTarget].Collapsed = false
		return m, nil

	case "/":
		m.filterInput.SetValue("")
		m.filterInput.Focus()
		m.mode = ViewFilter
		return m, nil

	case "f":
		m.globInput.SetValue("")
		m.globInput.Focus()
		m.mode = ViewGlobPrompt
		return m, nil

	case "c", "C":
		return m.startOperation(false)

	case "m", "M":
		return m.startOperation(true)

	case "b":
		// Bookmark current directory
		m.bookmarks.Add(m.sourcePath)
		_ = data.SaveBookmarks(m.bookmarks)
		return m, nil
	}

	return m, nil
}

func (m Model) handleModalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "enter", " ":
		if m.modalType == ModalError {
			m.modalType = ModalNone
			m.mode = ViewMain
			return m, nil
		}
		if m.modalType == ModalConflict {
			choice := ConflictChoice(m.modalCursor)
			return m.handleConflictChoice(choice)
		}
		return m, nil

	case "up", "k":
		if m.modalCursor > 0 {
			m.modalCursor--
		}
		return m, nil

	case "down", "j":
		if len(m.modalOptions) > 0 && m.modalCursor < len(m.modalOptions)-1 {
			m.modalCursor++
		}
		return m, nil
	}

	return m, nil
}

func (m Model) handleFilterKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.filterQuery = ""
		m.filtered = nil
		m.mode = ViewMain
		return m, nil

	case "enter":
		m.filterQuery = m.filterInput.Value()
		m.applyFilter()
		m.mode = ViewMain
		return m, nil
	}

	var cmd tea.Cmd
	m.filterInput, cmd = m.filterInput.Update(msg)
	m.filterQuery = m.filterInput.Value()
	m.applyFilter()
	return m, cmd
}

func (m *Model) applyFilter() {
	if m.filterQuery == "" {
		m.filtered = nil
		return
	}

	query := strings.ToLower(m.filterQuery)
	m.filtered = make([]int, 0)
	for i, entry := range m.entries {
		if strings.Contains(strings.ToLower(entry.Name), query) {
			m.filtered = append(m.filtered, i)
		}
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = 0
	}
}

func (m Model) handleGlobKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ViewMain
		return m, nil

	case "enter":
		pattern := m.globInput.Value()
		m.applyGlobSelection(pattern)
		m.mode = ViewMain
		return m, nil
	}

	var cmd tea.Cmd
	m.globInput, cmd = m.globInput.Update(msg)
	return m, cmd
}

func (m *Model) applyGlobSelection(pattern string) {
	visible := m.VisibleEntries()
	for _, entry := range visible {
		matched, err := filepath.Match(pattern, entry.Name)
		if err == nil && matched {
			path := m.GetEntryPath(entry)
			m.selected[path] = entry.Type
		}
	}
}

func (m Model) handleHelpKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "?", "esc", "q", "enter", " ":
		m.mode = ViewMain
		return m, nil
	}
	return m, nil
}

func (m Model) startOperation(isMove bool) (tea.Model, tea.Cmd) {
	if len(m.selected) == 0 {
		m.modalType = ModalError
		m.modalMessage = "No items selected"
		m.mode = ViewModal
		return m, nil
	}

	if !m.HasActiveTarget() {
		m.modalType = ModalError
		m.modalMessage = "No target directory set. Press 't' to set a target."
		m.mode = ViewModal
		return m, nil
	}

	// Build operation plan
	destDir := m.ActiveTargetPath()
	ops := make([]fs.Operation, 0, len(m.selected))
	for path, entryType := range m.selected {
		destPath := filepath.Join(destDir, filepath.Base(path))
		ops = append(ops, fs.Operation{
			SourcePath: path,
			DestPath:   destPath,
			Type:       entryType,
			IsMove:     isMove,
		})
	}

	m.pendingOps = ops
	m.currentOpIndex = 0
	m.applyToAll = false

	return m.executeNextOperation()
}

func (m Model) executeNextOperation() (tea.Model, tea.Cmd) {
	if m.currentOpIndex >= len(m.pendingOps) {
		// All operations complete
		return m, func() tea.Msg {
			return operationCompleteMsg{nil}
		}
	}

	op := m.pendingOps[m.currentOpIndex]

	// Check for conflict
	if fs.Exists(op.DestPath) {
		if m.applyToAll {
			return m.handleConflictChoice(m.applyAllChoice)
		}
		return m, func() tea.Msg {
			return conflictMsg{op.SourcePath, op.DestPath}
		}
	}

	// Execute the operation
	return m, m.executeOperation(op)
}

func (m Model) executeOperation(op fs.Operation) tea.Cmd {
	return func() tea.Msg {
		var err error
		if op.IsMove {
			err = fs.Move(op.SourcePath, op.DestPath)
		} else {
			err = fs.Copy(op.SourcePath, op.DestPath)
		}
		if err != nil {
			return operationCompleteMsg{err}
		}
		return operationStepCompleteMsg{}
	}
}

type operationStepCompleteMsg struct{}

func (m Model) handleConflictChoice(choice ConflictChoice) (tea.Model, tea.Cmd) {
	op := m.pendingOps[m.currentOpIndex]

	switch choice {
	case ConflictCancel:
		// Cancel batch, keep selection
		m.mode = ViewMain
		m.modalType = ModalNone
		return m, nil

	case ConflictSkip:
		m.currentOpIndex++
		m.mode = ViewMain
		m.modalType = ModalNone
		return m.executeNextOperation()

	case ConflictOverwrite:
		// Execute with overwrite
		m.currentOpIndex++
		m.mode = ViewMain
		m.modalType = ModalNone
		return m, m.executeOperationOverwrite(op)

	case ConflictRename:
		// Generate new name and execute
		newDest := fs.GenerateUniqueName(op.DestPath)
		op.DestPath = newDest
		m.pendingOps[m.currentOpIndex] = op
		m.currentOpIndex++
		m.mode = ViewMain
		m.modalType = ModalNone
		return m, m.executeOperation(op)
	}

	return m, nil
}

func (m Model) executeOperationOverwrite(op fs.Operation) tea.Cmd {
	return func() tea.Msg {
		var err error
		if op.IsMove {
			err = fs.MoveOverwrite(op.SourcePath, op.DestPath)
		} else {
			err = fs.CopyOverwrite(op.SourcePath, op.DestPath)
		}
		if err != nil {
			return operationCompleteMsg{err}
		}
		return operationStepCompleteMsg{}
	}
}
