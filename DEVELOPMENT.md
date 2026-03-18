# md-viewer Development Context

Last updated: 2026-03-18

## Project Overview

md-viewer is a powerful terminal-based markdown viewer built with Go, using the Bubble Tea TUI framework. It provides rich navigation, search, and multi-file support for markdown documents.

## Current State (v0.3.0 - MVP 3 Complete)

### Completed Features

**MVP 1 - Core Viewer** ✅
- Clean markdown rendering with Glamour
- Smooth scrolling and keyboard navigation
- Syntax highlighting for code blocks
- Status bar with position indicator

**MVP 2 - Navigation & Discovery** ✅
- Full-text search with `/` or `Ctrl+F`
- Table of Contents sidebar with `t`
- Watch mode for auto-reload (`--watch` flag)
- Match highlighting and navigation (n/N)

**MVP 3 - Enhanced Navigation** ✅
- Cursor line indicator (▶) with line-by-line movement
- Link following (local .md files, web URLs, anchor links)
- Link Mode (`l` key) for navigating all links in document
- Navigation history (back/forward with `b`/`f` or Alt+arrows)
- **Multi-file tab support** - JUST COMPLETED
  - Open multiple files: `./md-viewer file1.md file2.md file3.md`
  - Tab navigation: `Tab`/`Shift+Tab` or `1`-`9`
  - Close tabs with `x`
  - Per-tab state preservation (scroll, search, TOC, cursor)
  - Tab list in header: `[1:file1.md] 2:file2.md 3:file3.md`

## Architecture

### Key Components

**`main.go`**
- CLI argument parsing (accepts multiple files)
- File validation
- Launches viewer with all files

**`viewer/viewer.go`** (Main TUI logic)
- **document struct**: Represents a single tab with independent state
  - content, rawContent, fileName, filePath
  - searchQuery, searchMatches, currentMatch
  - tocEntries, tocVisible, tocSelected
  - links, selectedLink
  - yOffset (scroll position), cursorLine
- **model struct**: Manages global viewer state
  - documents []document (all open tabs)
  - activeTab int (current tab index)
  - viewport (Bubble Tea viewport)
  - mode (normalMode, searchMode, tocMode, linkMode)
  - history (navigation history for link following)
  - watchMode, style settings

### State Management Pattern

Each tab maintains **independent state** via the `document` struct. When switching tabs:
1. Save current tab's viewport offset to `doc.yOffset`
2. Update `activeTab` index
3. Restore new tab's state from its document
4. Re-render content, TOC, and links

The `currentDoc()` helper method returns a pointer to the active document.

### Key Design Decisions

1. **Per-tab isolation**: Search results, TOC state, and cursor position are per-tab, not global
2. **Watch mode per file**: Each file can be watched independently
3. **History is global**: Navigation history works across tab switches (intentional - allows back/forward across files)
4. **Tab display shows only when needed**: Single file shows traditional header, multiple files show tab list

## What's Next

### Immediate: Complete MVP 3
**Bookmarks** (last remaining MVP 3 feature)
- Set bookmark at current position (`m`)
- Jump to bookmark (`` ` `` or `'`)
- Named bookmarks (`m{a-z}` and `` `{a-z} ``)
- Persist bookmarks to `~/.md-viewer/bookmarks.json`
- List all bookmarks (`M`)
- Clear bookmark (`dm{a-z}`)

### Then: MVP 4 - Content Interaction
- Copy mode (visual selection with `v`, copy with `y`)
- Advanced search (regex, case sensitivity toggles)
- Quick navigation improvements (`{`/`}` for sections, `[[`/`]]` for code blocks)

See `BACKLOG.md` for full roadmap through MVP 7.

## Development Notes

### Building
```bash
go build -o md-viewer
```

### Testing Multi-file Tabs
```bash
./md-viewer examples/getting-started.md examples/example.md examples/test-search.md
```

### Common Patterns

**Adding a new per-tab feature:**
1. Add field to `document` struct
2. Update `renderContent()` to use `m.currentDoc()`
3. Ensure `switchToTab()` preserves/restores the state

**Adding a new key binding:**
1. Add case in `Update()` function under appropriate mode
2. Check `doc := m.currentDoc()` for nil before accessing document state
3. Update footer hint in `renderNormalFooter()` or relevant footer

**Debugging:**
- DO NOT use `fmt.Fprintf(os.Stderr, ...)` - it breaks the TUI
- Use proper logging if needed, or test with unit tests

## Recent Issues & Solutions

### Issue: DEBUG statements breaking TUI
- **Problem**: fmt.Fprintf to stderr interfered with terminal display
- **Solution**: Removed all DEBUG statements from Update(), moveCursorUp/Down()

### Issue: cursor/scroll state not preserved on tab switch
- **Solution**: Added `yOffset` and `cursorLine` to document struct, save/restore in `switchToTab()`

## File Organization

```
md-viewer/
├── main.go                 # CLI entry point
├── viewer/
│   └── viewer.go          # Core TUI implementation (~1000 lines)
├── examples/              # Test markdown files
├── BACKLOG.md            # Feature roadmap
├── README.md             # User documentation
├── DEVELOPMENT.md        # This file - dev context
└── test_tabs.sh          # Manual test script for tabs
```

## Git Workflow

Recent commits:
- `506b5f5` Add multi-file tab support to complete MVP 3
- `aae452a` Improve link navigation UX with dedicated Link Mode
- `74b7b91` Add link following and navigation history (MVP 3)

Branch: `main` (pushed to origin)

## Dependencies

- **Bubble Tea**: TUI framework
- **Glamour**: Markdown rendering
- **Lip Gloss**: Terminal styling
- **fsnotify**: File watching for auto-reload

All managed via Go modules.
