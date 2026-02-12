package ui

// Help text constants for the footer
const (
	FooterMain   = "? help • q quit • Space select • C copy • M move • t target • s source"
	FooterPicker = "↑/↓ navigate • Enter open • Backspace parent • Space select • Esc cancel"
	FooterModal  = "↑/↓ select • Enter confirm • Esc cancel"
)

// HelpText returns the full help overlay text
func HelpText() string {
	return `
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
`
}
