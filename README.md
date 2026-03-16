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

### General
- `q` or `Ctrl+C` - Quit

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Glamour](https://github.com/charmbracelet/glamour) - Markdown rendering
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [fsnotify](https://github.com/fsnotify/fsnotify) - File watching

## Roadmap

See [BACKLOG.md](BACKLOG.md) for the complete feature roadmap organized by progressive MVPs.
