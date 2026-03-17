# md-viewer Product Backlog

## MVP 1 - Core Viewer ✅ COMPLETE
**Goal**: Basic markdown viewing with clean rendering and scrolling

- [x] Read and render markdown files
- [x] Clean formatting without raw markdown tags
- [x] Scrollable viewport with keyboard navigation
- [x] Syntax highlighting in code blocks
- [x] Word wrapping to terminal width
- [x] Status bar with position indicator

## MVP 2 - Navigation & Discovery ✅ COMPLETE
**Goal**: Enable users to quickly find and navigate content

- [x] **Search functionality** (`/` or `Ctrl+F`)
  - [x] Interactive search input
  - [x] Case-insensitive matching
  - [x] Highlight matches in content
  - [x] Next/previous navigation (`n`/`N`)
  - [x] Match counter in status bar
- [x] **Table of Contents** (`t` to toggle)
  - [x] Auto-generate from headers (H1-H6)
  - [x] Sidebar view with keyboard navigation
  - [x] Jump to any section with Enter
  - [x] Nested indentation by header level
  - [x] Selected item highlighting
- [x] **Watch Mode** (`--watch` flag)
  - [x] Auto-reload on file changes
  - [x] Watch indicator in header
  - [x] Preserve TOC state on reload
  - [x] Update search results on reload

---

## MVP 3 - Enhanced Navigation ✅ COMPLETE
**Goal**: Add powerful navigation patterns for productivity workflows

### Link Following ✅ COMPLETE
- [x] Detect links in markdown content
- [x] Highlight/indicate current link under cursor
- [x] `Enter` on link opens appropriately:
  - [x] Local `.md` files → open in viewer
  - [x] Web URLs → open in default browser
  - [x] Anchors → jump to section
- [x] Navigation history (back/forward)
  - [x] `b` or `Alt+←` go back
  - [x] `f` or `Alt+→` go forward
  - [x] Maintains scroll position in history
  - [x] Link information shown in footer

### Multiple Files ✅ COMPLETE
- [x] Accept multiple files as arguments
- [x] Tab interface for switching between files
- [x] `Tab`/`Shift+Tab` to cycle through files
- [x] Number keys (1-9) for direct tab access
- [x] Close current tab (`x`)
- [x] Tab list in header bar
- [x] Preserve state per tab (scroll position, search, etc.)

### Bookmarks
- [ ] Set bookmark at current position (`m`)
- [ ] Jump to bookmark (`` ` `` or `'`)
- [ ] Named bookmarks (`m{a-z}` and `` `{a-z} ``)
- [ ] Persist bookmarks to `~/.md-viewer/bookmarks.json`
- [ ] List all bookmarks (`M`)
- [ ] Clear bookmark (`dm{a-z}`)

---

## MVP 4 - Content Interaction
**Goal**: Enable users to interact with and extract content

### Copy Mode
- [ ] Enter visual selection mode (`v`)
- [ ] Navigate with arrow keys/vim keys
- [ ] Select text (line-based or character-based)
- [ ] Copy to clipboard (`y`)
- [ ] Copy options:
  - [ ] Rendered text (what you see)
  - [ ] Raw markdown (with formatting tags)
- [ ] Exit selection mode (`Esc`)
- [ ] Visual indicator of selected region

### Advanced Search
- [ ] Toggle case sensitivity (`Ctrl+Alt+C` in search mode)
- [ ] Regular expression support (`Ctrl+Alt+R` in search mode)
- [ ] Search within selection
- [ ] Search history (up/down arrows in search mode)
- [ ] Incremental search (show matches as you type)
- [ ] Search result preview panel

### Quick Navigation Improvements
- [ ] `{` and `}` to jump between sections
- [ ] `[[` and `]]` to jump between code blocks
- [ ] `%` to jump to matching bracket/delimiter
- [ ] Line numbers toggle (`Ctrl+L`)
- [ ] Jump to line (`:` followed by line number)

---

## MVP 5 - Customization & Themes
**Goal**: Make the viewer adaptable to user preferences

### Theme System
- [ ] Dark theme (default)
- [ ] Light theme
- [ ] Auto theme (follow terminal/system)
- [ ] Custom color schemes
- [ ] Toggle theme at runtime (`Shift+T`)
- [ ] Code syntax highlighting theme selection
- [ ] Preview themes before selecting

### Configuration File
- [ ] Create `~/.md-viewer/config.yaml`
- [ ] Default theme preference
- [ ] Key binding customization
- [ ] Default view options (TOC auto-open, etc.)
- [ ] Style overrides (colors, borders, etc.)
- [ ] Word wrap width preference
- [ ] Auto-reload on config change

### UI Customization
- [ ] Toggle header/footer (`H`/`F`)
- [ ] Minimal mode (hide all chrome)
- [ ] Font size adjustment (`+`/`-`)
- [ ] Margin/padding customization
- [ ] Border style options

---

## MVP 6 - Export & Presentation
**Goal**: Use viewed content in other contexts

### Export Capabilities
- [ ] Export to HTML (`--export-html output.html`)
- [ ] Export to PDF (`--export-pdf output.pdf`)
- [ ] Include CSS styling that matches terminal view
- [ ] Preserve syntax highlighting in exports
- [ ] Batch export multiple files
- [ ] Custom templates for exports

### Presentation Mode
- [ ] Split content by horizontal rules (`---`) or headers
- [ ] Slide navigation (`PageUp`/`PageDown`)
- [ ] Slide counter in footer
- [ ] Timer display (elapsed time)
- [ ] Speaker notes support (hidden from main view)
- [ ] Full-screen mode
- [ ] Slide overview mode (all slides in grid)

### Print Functionality
- [ ] Print current view to stdout
- [ ] Print with page breaks
- [ ] Print table of contents only
- [ ] Print specific sections by header

---

## MVP 7 - Advanced Features
**Goal**: Power user features for complex workflows

### Image Support
- [ ] Detect image references in markdown
- [ ] Inline preview for supported terminals (iTerm2, Kitty)
- [ ] Placeholder + path for other terminals
- [ ] External viewer integration for images
- [ ] Image gallery view (`I` on image)
- [ ] ASCII art fallback for unsupported terminals

### Directory Browser
- [ ] Launch without file → show markdown file tree
- [ ] Navigate directory structure
- [ ] Preview files on selection
- [ ] Filter by filename
- [ ] Recent files list
- [ ] Favorites/starred files

### Diff View
- [ ] Compare two markdown files side-by-side
- [ ] Highlight differences
- [ ] Sync scrolling between panes
- [ ] Unified diff view option

### Plugin System
- [ ] Plugin API for custom renderers
- [ ] Plugin hooks for key bindings
- [ ] Custom syntax highlighters
- [ ] Third-party theme support

---

## Icebox / Future Considerations

### Collaboration
- [ ] Comments/annotations (local only)
- [ ] Share with URL generation (via pastebin service)
- [ ] Diff against remote version

### Advanced Markdown
- [ ] Mermaid diagram rendering
- [ ] LaTeX math formula support
- [ ] Embed support (YouTube, etc.)
- [ ] Interactive checkboxes in task lists

### Performance
- [ ] Lazy loading for very large files
- [ ] Virtual scrolling optimization
- [ ] Background rendering for multi-file tabs
- [ ] Cache rendered output

### Integration
- [ ] Git integration (show file history)
- [ ] Editor integration (open in $EDITOR)
- [ ] Clipboard monitoring
- [ ] HTTP server mode (view in browser)

---

## Release Strategy

### v0.1.0 - Core Viewer ✅
Foundation for all features

### v0.2.0 - MVP 2 ✅
Search, TOC, and Watch mode

### v0.3.0 - MVP 3 ✅
Link following, navigation history, and multiple files with tabs

### v0.4.0 - MVP 4
Copy mode, advanced search

### v0.5.0 - MVP 5
Themes and customization

### v0.6.0 - MVP 6
Export and presentation

### v1.0.0 - MVP 7
Advanced features + polish + documentation

---

## Decision Log

### 2026-03-16: MVP 2 Feature Prioritization
**Decision**: Implement search, TOC, and watch mode as MVP 2
**Rationale**: These three features provide immediate productivity gains with reasonable implementation effort. They transform the tool from a simple viewer into a navigation-focused productivity tool.
**Alternatives Considered**:
- Link following was considered but requires more complex state management
- Multiple file tabs adds UI complexity better suited for later

### Key Metrics to Track
- Time to find content (search effectiveness)
- Navigation patterns (scroll vs TOC vs search usage)
- Feature adoption rates
- File size performance thresholds
- User-reported pain points

---

## Contributing

Features are organized by progressive MVPs. When implementing:
1. Complete all features in an MVP before moving to the next
2. Each MVP should be independently valuable
3. Test each feature with real-world markdown files
4. Update this backlog when priorities change
5. Move completed items to the appropriate MVP section
