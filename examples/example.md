# Comprehensive Markdown Example

Welcome to **md-viewer**! This document showcases all the features of the markdown viewer.

## Table of Contents Test

This document has multiple sections to test the Table of Contents feature. Press `t` to open the TOC sidebar and navigate through sections.

## Getting Started

To use the viewer effectively:

1. **Navigate** with arrow keys or `j`/`k`
2. **Search** for any text with `/` or `Ctrl+F`
3. **View TOC** with `t` to see document structure
4. **Jump to top/bottom** with `g`/`G`

### Quick Tips

- Use **watch mode** (`--watch`) when editing documents
- Search is **case-insensitive** by default
- The TOC shows up to 6 levels of headers

## Code Examples

### Go Code

Here's a simple Go program:

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    fmt.Println("Hello, md-viewer!")

    // Demonstrate some features
    ticker := time.NewTicker(1 * time.Second)
    defer ticker.Stop()

    for i := 0; i < 3; i++ {
        <-ticker.C
        fmt.Printf("Tick %d\n", i+1)
    }
}
```

### Python Code

And here's Python:

```python
def fibonacci(n):
    """Generate Fibonacci sequence up to n terms."""
    a, b = 0, 1
    for _ in range(n):
        yield a
        a, b = b, a + b

# Print first 10 Fibonacci numbers
for num in fibonacci(10):
    print(num, end=' ')
```

### JavaScript Code

```javascript
// Async/await example
async function fetchData(url) {
    try {
        const response = await fetch(url);
        const data = await response.json();
        return data;
    } catch (error) {
        console.error('Error fetching data:', error);
        throw error;
    }
}

// Usage
fetchData('https://api.example.com/data')
    .then(data => console.log(data))
    .catch(err => console.error(err));
```

## Lists and Formatting

### Unordered Lists

Features of md-viewer:

- **Search functionality**
  - Find any text instantly
  - Navigate with n/N
  - Highlighted matches
- **Table of Contents**
  - Auto-generated from headers
  - Sidebar navigation
  - Quick section jumping
- **Watch mode**
  - Auto-reload on save
  - Perfect for writing
  - No manual refresh needed

### Ordered Lists

Steps to build from source:

1. Clone the repository
2. Install Go 1.21 or higher
3. Run `go mod tidy` to fetch dependencies
4. Build with `go build -o md-viewer`
5. Run `./md-viewer example.md`

### Task Lists

Development checklist:

- [x] Core markdown rendering
- [x] Scrolling viewport
- [x] Search functionality
- [x] Table of Contents
- [x] Watch mode
- [ ] Link following
- [ ] Multiple file tabs
- [ ] Export to HTML/PDF

## Text Formatting

You can use **bold text**, *italic text*, ***bold and italic***, ~~strikethrough~~, and `inline code`.

Here's a sentence with `inline code` mixed with **bold** and *italic* text.

## Quotes and Citations

> This is a blockquote. It can contain multiple paragraphs and other markdown elements.
>
> > This is a nested blockquote.
> >
> > It supports **formatting** too.

As Einstein said:

> Imagination is more important than knowledge. Knowledge is limited. Imagination encircles the world.

## Tables

| Feature | Status | Priority |
|---------|--------|----------|
| Search | ✅ Complete | High |
| TOC | ✅ Complete | High |
| Watch Mode | ✅ Complete | High |
| Link Following | 📋 Planned | Medium |
| Multiple Tabs | 📋 Planned | Medium |
| Themes | 📋 Planned | Low |

## Links and References

Check out these resources:

- [GitHub Repository](https://github.com/example/md-viewer)
- [Bubble Tea Documentation](https://github.com/charmbracelet/bubbletea)
- [Glamour Library](https://github.com/charmbracelet/glamour)

## Horizontal Rules

Content above the rule.

---

Content below the rule.

---

Another section with a different separator.

## Advanced Features

### Nested Sections

#### Level 4 Header

This tests the TOC with deeper nesting.

##### Level 5 Header

Even deeper nesting to test TOC indentation.

###### Level 6 Header

The deepest level of headers that markdown supports.

### Search Testing Section

Try searching for these terms:

- "search" - appears multiple times
- "markdown" - throughout the document
- "code" - in multiple sections
- "viewer" - the application name

Use `n` and `N` to cycle through matches!

## Performance Testing

### Large Code Block

```bash
#!/bin/bash
# Script to demonstrate syntax highlighting

echo "Starting process..."

for i in {1..100}; do
    echo "Processing item $i"

    if [ $((i % 10)) -eq 0 ]; then
        echo "Checkpoint at $i"
    fi

    # Simulate work
    sleep 0.1
done

echo "Process complete!"
```

### Long List

Here's a long numbered list to test scrolling:

1. First item
2. Second item
3. Third item
4. Fourth item
5. Fifth item
6. Sixth item
7. Seventh item
8. Eighth item
9. Ninth item
10. Tenth item
11. Eleventh item
12. Twelfth item
13. Thirteenth item
14. Fourteenth item
15. Fifteenth item

## Emoji Support

md-viewer supports emoji in content! 🚀

- 📄 Documents
- 🔍 Search
- 📑 Table of Contents
- 🔄 Watch Mode
- ✅ Completed
- 🎯 Goals
- ⚡ Performance
- 🎨 Themes

## Final Section

### Tips for Effective Use

1. **Use search** when you know what you're looking for
2. **Use TOC** when you want to browse structure
3. **Use watch mode** when actively editing
4. **Combine features** for maximum productivity

### Keyboard Shortcuts Summary

| Action | Key |
|--------|-----|
| Scroll up/down | ↑/↓ or j/k |
| Page up/down | PgUp/PgDn |
| Top of document | g or Home |
| Bottom of document | G or End |
| Search | / or Ctrl+F |
| Next match | n |
| Previous match | N |
| Toggle TOC | t |
| Quit | q or Ctrl+C |

---

**Thank you for using md-viewer!** 🎉

For more information, visit the [project repository](https://github.com/example/md-viewer) or read the [BACKLOG.md](BACKLOG.md) for upcoming features.
