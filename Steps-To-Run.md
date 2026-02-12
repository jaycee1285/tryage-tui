# Tryage TUI - Steps to Run

## Features Implemented

- **Source directory picker** starting at `~/`
- **File list** with directories sorted first
- **Navigation**: Enter (open), Backspace (parent), `s` (source picker)
- **Selection**: Space (toggle), `a` (all), `i` (invert), `/` (filter), `f` (glob)
- **4 target slots** with `1-4` switching, `t` to set, `←/→` to collapse/expand
- **Copy** (`C`) and **Move** (`M`) operations with conflict handling (overwrite/skip/rename/cancel)
- **Bookmarks** (`b` to save, stored in `~/.config/tryage/bookmarks.json`)
- **Session recents** shown in picker
- **Help overlay** (`?`)
- **Error modals** with fail-fast behavior

## Project Structure

```
tryage-tui/
├── go.mod              # Go module definition
├── main.go             # Entry point
├── shell.nix           # Nix shell for Go toolchain
├── internal/
│   ├── data/
│   │   └── bookmarks.go    # Bookmarks + recents persistence
│   ├── fs/
│   │   ├── types.go        # Entry/Operation types
│   │   ├── listing.go      # Directory listing (dirs first)
│   │   └── operations.go   # Copy/Move with EXDEV handling
│   └── ui/
│       ├── model.go        # Bubble Tea model
│       ├── update.go       # Key handling + state updates
│       ├── view.go         # UI rendering
│       ├── keymap.go       # Key binding constants
│       └── help.go         # Help text
```

## How to Run

### Using Nix (recommended for NixOS)

```bash
# Enter the Nix shell with Go toolchain
nix-shell

# Download dependencies
go mod tidy

# Run the application
go run .
```

### Using Go directly (if Go is already installed)

```bash
# Download dependencies
go mod tidy

# Run the application
go run .

# Or build and run
go build -o tryage .
./tryage
```

## Keybindings

| Key | Action |
|-----|--------|
| `↑/k`, `↓/j` | Move cursor |
| `Enter` | Open directory |
| `Backspace` | Go to parent directory |
| `s` | Change source directory |
| `Space` | Toggle selection |
| `a` | Select all |
| `i` | Invert selection |
| `/` | Filter visible list |
| `f` | Select by glob pattern |
| `1-4` | Set active target |
| `t` | Set target directory |
| `←/→` | Collapse/expand target |
| `C` | Copy selected to target |
| `M` | Move selected to target |
| `b` | Bookmark current directory |
| `?` | Toggle help |
| `q` | Quit |
