package ui

// Keymap defines the key bindings for the application
// This file documents the keybindings used throughout the app

// Global keys
const (
	KeyQuit = "q"
	KeyHelp = "?"
)

// Navigation keys
const (
	KeyUp        = "up"
	KeyDown      = "down"
	KeyUpAlt     = "k"
	KeyDownAlt   = "j"
	KeyEnter     = "enter"
	KeyBackspace = "backspace"
	KeyEscape    = "esc"
)

// Selection keys
const (
	KeyToggleSelect = " "
	KeySelectAll    = "a"
	KeyInvert       = "i"
	KeyFilter       = "/"
	KeyGlob         = "f"
)

// Target keys
const (
	KeyTarget1     = "1"
	KeyTarget2     = "2"
	KeyTarget3     = "3"
	KeyTarget4     = "4"
	KeySetTarget   = "t"
	KeySetSource   = "s"
	KeyCollapseL   = "left"
	KeyExpandR     = "right"
)

// Operation keys
const (
	KeyCopy = "c"
	KeyMove = "m"
)
