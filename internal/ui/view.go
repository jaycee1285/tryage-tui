package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212"))

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
			Bold(true)

	cursorStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("237"))

	dirStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("39"))

	fileStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	targetActiveStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("62")).
				Foreground(lipgloss.Color("255")).
				Padding(0, 1)

	targetInactiveStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("243")).
				Padding(0, 1)

	modalStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("212")).
			Padding(1, 2)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))
)

// View renders the current model state
func (m Model) View() string {
	switch m.mode {
	case ViewSourcePicker:
		return m.viewPicker("Select Source Directory")
	case ViewTargetPicker:
		return m.viewPicker("Select Target Directory")
	case ViewModal:
		return m.viewModal()
	case ViewHelp:
		return m.viewHelp()
	case ViewFilter:
		return m.viewMainWithFilter()
	case ViewGlobPrompt:
		return m.viewMainWithGlob()
	default:
		return m.viewMain()
	}
}

func (m Model) viewPicker(title string) string {
	var b strings.Builder

	b.WriteString(titleStyle.Render(title))
	b.WriteString("\n")
	b.WriteString(helpStyle.Render(m.pickerPath))
	b.WriteString("\n\n")

	// Show bookmarks and recents in sidebar
	if m.bookmarks != nil && len(m.bookmarks.Paths) > 0 {
		b.WriteString(helpStyle.Render("─── Bookmarks ───"))
		b.WriteString("\n")
		for _, p := range m.bookmarks.Paths {
			displayPath := p
			if len(displayPath) > 35 {
				displayPath = "..." + displayPath[len(displayPath)-32:]
			}
			b.WriteString("  ")
			b.WriteString(helpStyle.Render("★ " + displayPath))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if m.recents != nil && len(m.recents.Paths) > 0 {
		b.WriteString(helpStyle.Render("─── Recent ───"))
		b.WriteString("\n")
		for i, p := range m.recents.Paths {
			if i >= 5 {
				break
			}
			displayPath := p
			if len(displayPath) > 35 {
				displayPath = "..." + displayPath[len(displayPath)-32:]
			}
			b.WriteString("  ")
			b.WriteString(helpStyle.Render("◷ " + displayPath))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	b.WriteString(helpStyle.Render("─── Browse ───"))
	b.WriteString("\n")

	// Show parent directory option
	b.WriteString("  ")
	b.WriteString(dirStyle.Render(".."))
	b.WriteString("\n")

	maxItems := m.height - 20
	if maxItems < 5 {
		maxItems = 5
	}

	start := 0
	if m.pickerCursor >= maxItems {
		start = m.pickerCursor - maxItems + 1
	}

	for i := start; i < len(m.pickerEntries) && i < start+maxItems; i++ {
		entry := m.pickerEntries[i]
		cursor := "  "
		if i == m.pickerCursor {
			cursor = "> "
		}

		name := entry.Name
		if entry.IsDir {
			name = dirStyle.Render(name + "/")
		} else {
			name = fileStyle.Render(name)
		}

		line := cursor + name
		if i == m.pickerCursor {
			line = cursorStyle.Render(line)
		}
		b.WriteString(line)
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(footerStyle.Render("↑/↓ navigate • Enter open • Backspace parent • Space select • Esc cancel"))

	return b.String()
}

func (m Model) viewMain() string {
	var b strings.Builder

	// Header
	b.WriteString(titleStyle.Render("Tryage"))
	b.WriteString("  ")
	b.WriteString(helpStyle.Render(m.sourcePath))
	b.WriteString("\n")

	selCount := m.SelectedCount()
	if selCount > 0 {
		b.WriteString(selectedStyle.Render(fmt.Sprintf("%d selected", selCount)))
	}
	b.WriteString("\n\n")

	// File list
	visible := m.VisibleEntries()
	maxItems := m.height - 14
	if maxItems < 5 {
		maxItems = 5
	}

	start := 0
	if m.cursor >= maxItems {
		start = m.cursor - maxItems + 1
	}

	if len(visible) == 0 {
		b.WriteString(helpStyle.Render("  (empty directory)"))
		b.WriteString("\n")
	}

	for i := start; i < len(visible) && i < start+maxItems; i++ {
		entry := visible[i]
		path := m.GetEntryPath(entry)

		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}

		sel := "  "
		if _, ok := m.selected[path]; ok {
			sel = "● "
		}

		name := entry.Name
		if entry.IsDir {
			name = dirStyle.Render(name + "/")
		} else {
			name = fileStyle.Render(name)
		}

		line := cursor + sel + name
		if i == m.cursor {
			line = cursorStyle.Render(line)
		}
		b.WriteString(line)
		b.WriteString("\n")
	}

	// Targets section
	b.WriteString("\n")
	b.WriteString(m.viewTargets())

	// Footer
	b.WriteString("\n")
	b.WriteString(footerStyle.Render("? help • q quit • Space select • C copy • M move • t target • s source"))

	return b.String()
}

func (m Model) viewTargets() string {
	var b strings.Builder

	b.WriteString(helpStyle.Render("─── Targets ───"))
	b.WriteString("\n")

	for i := 0; i < 4; i++ {
		target := m.targets[i]
		isActive := i == m.activeTarget

		// Target number
		numStr := fmt.Sprintf("[%d]", i+1)
		if isActive {
			numStr = targetActiveStyle.Render(numStr)
		} else {
			numStr = targetInactiveStyle.Render(numStr)
		}
		b.WriteString(numStr)
		b.WriteString(" ")

		// Path or unset
		if target.Path == "" {
			b.WriteString(helpStyle.Render("(unset)"))
		} else {
			if target.Collapsed {
				b.WriteString(helpStyle.Render("▶ "))
			} else {
				b.WriteString(helpStyle.Render("▼ "))
			}
			pathDisplay := target.Path
			if len(pathDisplay) > 40 {
				pathDisplay = "..." + pathDisplay[len(pathDisplay)-37:]
			}
			b.WriteString(pathDisplay)
		}

		// Action hints for active target
		if isActive && target.Path != "" && !target.Collapsed {
			b.WriteString("  ")
			b.WriteString(selectedStyle.Render("C copy → M move"))
		}

		b.WriteString("\n")
	}

	return b.String()
}

func (m Model) viewMainWithFilter() string {
	main := m.viewMain()
	filterLine := fmt.Sprintf("\nFilter: %s", m.filterInput.View())
	return main + filterLine
}

func (m Model) viewMainWithGlob() string {
	main := m.viewMain()
	globLine := fmt.Sprintf("\nSelect by glob: %s", m.globInput.View())
	return main + globLine
}

func (m Model) viewModal() string {
	var b strings.Builder

	switch m.modalType {
	case ModalError:
		b.WriteString(titleStyle.Render("Error"))
		b.WriteString("\n\n")
		b.WriteString(m.modalMessage)
		b.WriteString("\n\n")
		b.WriteString(helpStyle.Render("Press Enter or Esc to dismiss"))

	case ModalConflict:
		b.WriteString(titleStyle.Render("File Exists"))
		b.WriteString("\n\n")
		b.WriteString(fmt.Sprintf("Destination already exists:\n%s", m.conflictDest))
		b.WriteString("\n\n")

		for i, opt := range m.modalOptions {
			cursor := "  "
			if i == m.modalCursor {
				cursor = "> "
			}
			line := cursor + opt
			if i == m.modalCursor {
				line = cursorStyle.Render(line)
			}
			b.WriteString(line)
			b.WriteString("\n")
		}

	case ModalProgress:
		b.WriteString(titleStyle.Render("Processing"))
		b.WriteString("\n\n")
		b.WriteString(fmt.Sprintf("Operation %d of %d...", m.currentOpIndex+1, len(m.pendingOps)))
	}

	modal := modalStyle.Render(b.String())

	// Center the modal
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, modal)
	}
	return modal
}

func (m Model) viewHelp() string {
	help := `
Tryage - File Copy/Move Tool

Navigation:
  ↑/k, ↓/j     Move cursor
  Enter        Open directory
  Backspace    Go to parent directory
  s            Change source directory

Selection:
  Space        Toggle selection
  a            Select all
  i            Invert selection
  /            Filter visible list
  f            Select by glob pattern

Targets:
  1-4          Set active target
  t            Set target directory
  ←/→          Collapse/expand target

Operations:
  C            Copy selected to target
  M            Move selected to target

Other:
  b            Bookmark current directory
  ?            Toggle this help
  q            Quit

Press ? or Esc to close
`

	return modalStyle.Render(help)
}
