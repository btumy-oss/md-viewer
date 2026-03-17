# Getting Started with md-viewer

Welcome! This guide will help you explore the powerful features of md-viewer.

## Quick Navigation

Try following these links to see the viewer in action:

- [View the comprehensive feature showcase](example.md)
- [Test the search highlighting](test-search.md)
- [Try link navigation features](links-test.md)

## Feature Tour

### 1. Reading Documents & The Cursor

You're already doing it! Use the arrow keys or `j`/`k` to move through the document.

**Notice the ▶ indicator** on the left side? That's your cursor showing your current line!
- Press **`j`** (or down arrow) to move the cursor down one line
- Press **`k`** (or up arrow) to move the cursor up one line
- The viewport automatically scrolls to keep the cursor visible
- You always know exactly where you are in the document
- When the cursor lands on a link, the footer shows: **🔗 [link text]**
- Just press **Enter** to follow that link!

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

**Two ways to follow links:**

**Method 1: Use the cursor (Quick & Easy)**
1. Scroll with **arrow keys** or **`j`/`k`** until the cursor (**▶**) is on a link
2. Footer will show: **🔗 [link text]**
3. Press **Enter** to follow the link!

**Method 2: Link Mode (Precise Navigation)**
1. Press **`l`** to enter Link Mode
2. Use **`j`/`k`** (or arrow keys) to navigate through all links
3. The selected link will be highlighted with cyan background and arrows: **► link ◄**
4. Press **Enter** to follow the selected link
5. Press **Esc** to exit Link Mode

**Going back:** Press **`b`** to return to previous documents

**Quick tip:** The footer shows how many links are in the document: **• l: links (7)**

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
