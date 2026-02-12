# Tryage — Ordered Task List (Codex-friendly)

## 0) Project scaffold
- [x] T0.1 Create Go module + Bubble Tea skeleton (model/update/view).
- [x] T0.2 Add shared keymap + footer help component.
- [x] T0.3 Add basic modal/prompt component (reusable for conflicts/errors).

## 1) Source directory picker + file list
- [x] T1.1 Source Dir Picker view (start at `~/`).
- [x] T1.2 Directory listing + sort (dirs first, then files).
- [x] T1.3 Navigation: Enter open dir, Backspace parent, `s` reopen source picker.

## 2) Selection system
- [x] T2.1 Space toggles selection for file/folder rows.
- [x] T2.2 Selection set tracks path + type (file/dir).
- [x] T2.3 Select all (`a`) + invert (`i`).
- [x] T2.4 Filter visible list (`/`) with live query.
- [x] T2.5 Select-by-glob (`f`) prompt + apply to visible set.

## 3) Targets panel (4 slots)
- [x] T3.1 Render 4 collapsible target headings beneath file list.
- [x] T3.2 Active target via keys `1`–`4`.
- [x] T3.3 Collapse/expand with Left/Right.
- [x] T3.4 Target picker (`t`) to set active slot path (start at `~/`).
- [x] T3.5 Show per-target path + action hints in heading.

## 4) Bookmarks + recents
- [x] T4.1 Bookmarks file load/save: `~/.config/tryage/bookmarks.json`.
- [x] T4.2 Target picker shows bookmarks + session recents.
- [x] T4.3 Add "bookmark current dir" command (optional): `b`.

## 5) Operations: copy/move
- [x] T5.1 Build operation plan: selected items → dest paths under active target.
- [x] T5.2 Implement conflict detection + per-item prompt:
      overwrite/skip/rename/cancel batch.
- [x] T5.3 Implement copy file (stream) + copy dir (recursive).
- [x] T5.4 Implement move: try rename; on EXDEV do copy+delete.

## 6) Execution UX + failure modes
- [x] T6.1 Minimal progress line (count-based) if easy; else spinner.
- [x] T6.2 Fail-fast: stop on first error; show error modal.
- [x] T6.3 On success: **auto-clear selection**; on failure/cancel: keep selection.

## 7) Polish
- [x] T7.1 Help overlay (`?`) showing keybindings.
- [x] T7.2 Tighten empty states (no targets set, no selection, etc.).
