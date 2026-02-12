# StackBuild - Tryage

## Dev Stack
- **Language:** Go 1.21
- **TUI Framework:** Bubble Tea 0.25.0
- **Components:** Bubbles 0.18.0 (text input, etc.)
- **Styling:** Lipgloss 0.9.1

## Target
- **Desktop** (Linux/NixOS terminal)

## Additional Key Libraries (UI)
- Bubble Tea (TUI framework — alt screen mode, key events, tea.Model pattern)
- Bubbles (textinput.Model for filter/glob prompts)
- Lipgloss (terminal styling and layout)
- Standard Go stdlib: os, io, filepath, syscall (EXDEV handling for cross-device moves)

## Key Features
Minimal TUI file management tool for Linux/NixOS. Pick a source directory, select files/folders, choose up to 4 target directories, and batch copy or move items.

- Unlike graphical file managers (Nautilus, Thunar) — terminal-native, keyboard-driven, no GUI dependencies
- Unlike `cp`/`mv` commands — visual batch selection with glob patterns, conflict handling per-item
- Space toggle, select all, invert, glob filter for file selection
- 4 collapsible target directory slots
- Copy streams files, recursive for dirs; Move tries rename first, fallback copy+delete on EXDEV
- Per-item conflict prompt: overwrite/skip/rename/cancel
- Bookmarks + session recents persisted at ~/.config/tryage/bookmarks.json

---

## Building Instructions

### Nix develop?
Yes — `shell.nix` with Go + gopls + gotools.
```bash
nix-shell                      # Enter dev environment
```

### Dev server?
N/A (TUI app, not web-based)

### Tauri dev server?
N/A (pure Go, no Tauri)

### Commands to run
```bash
go mod tidy                    # Ensure dependencies
go run .                       # Run directly
go build -o tryage .           # Build binary
go test ./...                  # Run tests
```

---

## Android Build
N/A — terminal application only.

## Desktop Build
```bash
go build -o tryage .           # Build binary
```

- **Release script?** No
- **Last build:** No git history (files last modified 2026-01-28)

## Web Build
N/A — terminal application only.
