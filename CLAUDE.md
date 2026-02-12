# Claude Instructions for Tryage

## Project Overview

A minimal TUI file management tool for Linux/NixOS built with Go and Bubble Tea. Allows batch selection of files/folders from a source directory and copying or moving them to up to 4 target directories.

## Key Paths

| Path | Purpose |
|------|---------|
| `main.go` | Entry point |
| `internal/` | Internal packages |
| `go.mod` | Go module definition |
| `shell.nix` | Nix dev environment |
| `PRD.md` | Product requirements |
| `TASKBOARD.md` | Development tasks |

## Owner

- GitHub: jaycee1285
- User: john

---

## Documentation Requirements

**Update Obsidian after completing work.**

### Project File Location

`~/Sync/JMC/SideProjects/Tryage/Tryage.md`

### After Completing Tasks

Update the frontmatter:
- `last-completed`: What you just finished
- `next-tasks`: Remove done items, add new ones
- `blockers`: Set if you need human input, otherwise "None"

### Creating New Docs

Put reference docs in `~/Sync/JMC/SideProjects/Tryage/` with:

```yaml
---
type: reference
parent: "[[Tryage]]"
created: [DATE]
tags:
  - tryage
---
```

---

## Build/Run Commands

```bash
# Enter Nix shell (if using Nix)
nix-shell

# Run the TUI
go run .

# Build binary
go build -o tryage

# Run tests
go test ./...
```

---

## Technical Context

### Stack
- **Language**: Go
- **TUI Framework**: Bubble Tea (charmbracelet/bubbletea)
- **Dev Environment**: Nix shell

### Key Bindings (planned)
- Arrow keys: Navigate file list
- Enter: Open directory / confirm in pickers
- Backspace: Go to parent directory
- Space: Toggle selection
- `a`: Select all
- `i`: Invert selection
- `f`: Select by glob pattern
- `/`: Filter visible list
- `1-4`: Set active target
- `t`: Set target path (opens picker)
- `C`: Copy selected to active target
- `M`: Move selected to active target

### Implementation Details
- Move strategy: Try `os.Rename` first, fallback to copy+delete for cross-device
- Copy strategy: Stream copy for files, recursive for directories
- Conflict handling: Overwrite, Skip, Rename (auto-suffix), Cancel batch

---

## Current State

- Basic Go module and Bubble Tea scaffold in place
- PRD and TASKBOARD documented
- Core navigation and selection not yet implemented
