# Getting Started with md-viewer

Welcome! This guide will help you explore the powerful features of md-viewer.

## Quick Navigation

Try following these links to see the viewer in action:

- [View the comprehensive feature showcase](example.md)
- [Test the search highlighting](test-search.md)
- [Try link navigation features](links-test.md)

## Feature Tour

### 1. Reading Documents

You're already doing it! Use the arrow keys or `j`/`k` to scroll up and down.

### 2. Searching Content

Press `/` to search for any text. Try searching for "link" in this document:
- Type your search term
- Press Enter to see all matches highlighted
- Use `n` to jump to the next match
- Use `N` to jump to the previous match

### 3. Table of Contents

Press `t` to open the Table of Contents sidebar. You can:
- Navigate with arrow keys or `j`/`k`
- Press Enter to jump to any section
- Press `t` again (or Esc) to close it

### 4. Following Links

**Links are always visible** - look for underlined blue text throughout the document!

**Try it now:**
1. Press **`l`** to enter Link Mode
2. Use **`j`/`k`** (or arrow keys) to navigate through all links
3. The selected link will be highlighted with cyan background and arrows: **► link ◄**
4. Press **Enter** to follow the selected link
5. Press **Esc** to exit Link Mode
6. Press **`b`** to go back to previous documents

**Quick tip:** The footer shows how many links are in the document. Press `l` anytime to start navigating them!

### 5. Navigation History

As you follow links, md-viewer keeps track of where you've been:
- Press **b** (or Alt+←) to go back
- Press **f** (or Alt+→) to go forward
- Your scroll position is preserved!

## Understanding Link Types

md-viewer handles three types of links:

### Local Markdown Files
Links to other `.md` files open directly in the viewer.

Example: [Open the main example file](example.md)

### Web URLs
Links to websites open in your default browser.

Example: [Visit Anthropic](https://www.anthropic.com)

### Anchor Links
Links to sections within the same document jump to that section.

Example: [Jump to Keyboard Shortcuts](#keyboard-shortcuts)

## External Resources

Here are some useful links to explore:

### Documentation
- [Markdown Guide](https://www.markdownguide.org/)
- [GitHub Markdown Spec](https://github.github.com/gfm/)

### Tools
- [Bubble Tea Framework](https://github.com/charmbracelet/bubbletea)
- [Glamour Rendering](https://github.com/charmbracelet/glamour)

### Related Projects
- [Glow - Terminal Markdown Reader](https://github.com/charmbracelet/glow)
- [Charm - Terminal UI Tools](https://charm.sh/)

## Keyboard Shortcuts

Here's a quick reference for all the shortcuts:

### Navigation
| Key | Action |
|-----|--------|
| ↑/↓ or j/k | Scroll line by line |
| PgUp/PgDn | Scroll by page |
| g or Home | Jump to top |
| G or End | Jump to bottom |

### Search
| Key | Action |
|-----|--------|
| / or Ctrl+F | Open search |
| n | Next match |
| N | Previous match |
| Enter | Confirm search |
| Esc | Exit search |

### Links & History
| Key | Action |
|-----|--------|
| l | Enter Link Mode |
| j/k or ↑/↓ | Navigate links (in Link Mode) |
| Enter | Follow selected link (in Link Mode) |
| Esc | Exit Link Mode |
| b or Alt+← | Go back in history |
| f or Alt+→ | Go forward in history |

### Other
| Key | Action |
|-----|--------|
| t | Toggle Table of Contents |
| q or Ctrl+C | Quit viewer |

## Try These Exercises

1. **Search Practice**: Press `/` and search for "navigate"
2. **Link Mode**: Press `l` to enter Link Mode, then use `j`/`k` to cycle through links
3. **Link Following**: In Link Mode, press Enter on any link to follow it
4. **History Navigation**: Follow multiple links, then press `b` several times to go back
5. **TOC Navigation**: Press `t` and explore the document structure
6. **Anchor Links**: Try the [jump to shortcuts](#keyboard-shortcuts) link

## Next Steps

Now that you know the basics:

1. [Explore the full feature list](example.md) - See everything md-viewer can do
2. [Read the project README](../README.md) - Learn about installation and configuration
3. [Check the roadmap](../BACKLOG.md) - See what features are coming next

---

**Pro Tip**: Use `--watch` mode when editing markdown files:
```bash
./md-viewer --watch your-file.md
```

The file will automatically reload when you save changes!

Enjoy using md-viewer! 🚀
