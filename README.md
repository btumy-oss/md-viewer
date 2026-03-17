# md-viewer

A powerful, elegant command-line markdown viewer built with Go.

## Features

### Core Viewing
- Clean rendering of markdown files in the terminal
- Smooth scrolling with keyboard navigation
- Syntax highlighting for code blocks
- Automatic word wrapping
- Status bar with position indicator

### Navigation & Discovery (MVP 2)
- **Search**: Find text instantly with `/` or `Ctrl+F`
  - Navigate matches with `n` (next) and `N` (previous)
  - Bright yellow highlighting on all matches for easy visibility
  - Case-insensitive search
  - Match counter shows current position
- **Table of Contents**: Press `t` to toggle sidebar TOC
  - Auto-generated from markdown headers
  - Keyboard navigation through sections
  - Jump directly to any section
- **Watch Mode**: Auto-reload files on change with `--watch` flag
  - Perfect for live editing workflows
  - Visual indicator when watching

### Link Navigation (MVP 3)
- **Visual Link Indicators**: All links are underlined and blue in the document
- **Link Mode**: Press `l` to enter link navigation mode
  - All links in document are always visible (underlined, blue)
  - Navigate through links with `j`/`k` or `↑`/`↓`
  - Selected link is highlighted with **cyan background and arrows (► link ◄)**
  - Footer shows current link number and details
  - Press `Enter` to follow the selected link
  - Press `Esc` to exit link mode
- **Link Types Supported**:
  - Local `.md` files → open in viewer
  - Web URLs → open in default browser
  - Anchor links (#section) → jump to section in same document
  - Relative paths resolved correctly
- **Navigation History**: Browse through visited documents
  - `b` or `Alt+←` to go back
  - `f` or `Alt+→` to go forward
  - Maintains scroll position in history

## Installation

```bash
go build -o md-viewer
```

## Usage

```bash
# Basic usage
./md-viewer path/to/file.md

# Watch mode (auto-reload on file changes)
./md-viewer --watch path/to/file.md

# Try different rendering styles
./md-viewer --style dark examples/example.md
./md-viewer --style light examples/example.md
./md-viewer --style notty examples/example.md
./md-viewer --style ascii examples/example.md

# Combine flags
./md-viewer --watch --style dark examples/example.md
```

### Available Styles

- **dark** (default) - Rich styling optimized for dark terminals with readable body text
- **light** - Clean styling for light backgrounds (body text will be dark)
- **notty** - Simple, minimal output without heavy decoration
- **ascii** - Plain ASCII characters only, no colors
- **auto** - Automatically detect terminal and use appropriate style

## Keyboard Controls

### Navigation
- `↑`/`↓` or `j`/`k` - Scroll up/down line by line
- `Page Up`/`Page Down` - Scroll by page
- `g` or `Home` - Jump to top
- `G` or `End` - Jump to bottom

### Search
- `/` or `Ctrl+F` - Open search
- `n` - Next match
- `N` - Previous match
- `Enter` - Confirm search
- `Esc` - Exit search

### Table of Contents
- `t` - Toggle TOC sidebar
- `↑`/`↓` or `j`/`k` - Navigate TOC entries (when visible)
- `Enter` - Jump to selected section
- `Esc` or `q` - Close TOC

### Links & History
- `l` - Enter link navigation mode
- `j`/`k` or `↑`/`↓` - Navigate through links (in link mode)
- `Enter` - Follow selected link (in link mode)
- `Esc` - Exit link mode
- `b` or `Alt+←` - Go back in history
- `f` or `Alt+→` - Go forward in history

### General
- `q` or `Ctrl+C` - Quit

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Glamour](https://github.com/charmbracelet/glamour) - Markdown rendering
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [fsnotify](https://github.com/fsnotify/fsnotify) - File watching

## Roadmap

See [BACKLOG.md](BACKLOG.md) for the complete feature roadmap organized by progressive MVPs.
