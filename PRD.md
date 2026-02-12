# Tryage — Mini PRD (Go + Bubble Tea)

## Summary
Tryage is a small TUI tool for Linux/NixOS that lets you:
1) pick a **source directory**
2) select files/folders (space toggles)
3) choose up to **four target directories**
4) **copy (C)** or **move (M)** selected items into the active target
5) repeat batches until you quit

UI is intentionally minimal: one file list + collapsible target headings.

## Platforms / scope
- OS: Linux (NixOS target)
- Filesystems: local disk only
- No logs and no post-run summary screen

## Core UX rules
### Navigation + selection
- Arrow keys: move cursor
- Enter: open directory (or confirm in pickers)
- Backspace: go to parent directory (recommended)
- Space: toggle selected for current row
- Selection includes: files **and** folders
- Folder selection implies recursive copy/move

### Selection tools
- `a`: select all (current directory view)
- `i`: invert selection
- `f`: select-by-glob (e.g., `*.pdf`, `resume*`, `**/*.png` if supported)
- `/`: filter visible list (search / fuzzy / substring). Does **not** change selection directly.

### Targets (up to 4)
- Layout: collapsible target sections below file list
- Left/Right: collapse/expand active target section
- `1`–`4`: set active target
- `t`: set active target path (opens target picker starting at `~/`)
- Each target heading shows:
  - current path (or "Unset")
  - action hints: `C copy → target` / `M move → target`

### Operations
- `C`: copy selected items to active target
- `M`: move selected items to active target
- Repeatable: after operation returns to file list for another batch until quit.

### Success behavior
- If an operation completes successfully:
  - **selection auto-clears**
- If operation fails or is cancelled:
  - selection remains (so you can retry)

### Conflict handling
If destination already exists, prompt per item:
- Overwrite
- Skip
- Rename (auto-suffix)
- Cancel batch

### Error handling
- Fail-fast: stop the batch on first error
- Show an error modal; return to main view after dismissal

## Implementation rules
### Move strategy
- Attempt `os.Rename` (fast)
- If cross-device (`EXDEV`), fallback to copy + delete source

### Copy strategy
- Files: stream copy
- Dirs: recursive copy

### Persistence (lightweight)
- Bookmarks file (v1): `~/.config/tryage/bookmarks.json`
- Recents (v1): in-memory session recents; optional persistence in v1.1

## Non-goals
- Full file manager features (preview panes, edit, chmod UI, etc.)
- Network FS support
- Background daemon, tray, or integrations
