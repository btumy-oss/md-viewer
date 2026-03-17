package viewer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/fsnotify/fsnotify"
)

type viewMode int

const (
	normalMode viewMode = iota
	searchMode
	tocMode
	linkMode
)

type tocEntry struct {
	level int
	title string
	line  int
}

type link struct {
	text string
	url  string
	line int
}

type historyEntry struct {
	content  string
	filePath string
	yOffset  int
}

type fileReloadMsg struct {
	content string
	tabIndex int
}

// document represents a single tab/document with its own state
type document struct {
	content       string
	rawContent    string
	fileName      string
	filePath      string
	searchQuery   string
	searchMatches []int
	currentMatch  int
	tocEntries    []tocEntry
	tocVisible    bool
	tocSelected   int
	renderedLines []string
	links         []link
	selectedLink  int
	yOffset       int       // Saved scroll position
	cursorLine    int       // Absolute line number in document where cursor is
}

type model struct {
	viewport      viewport.Model
	documents     []document
	activeTab     int
	ready         bool
	mode          viewMode
	searchInput   textinput.Model
	watchMode     bool
	width         int
	height        int
	style         string
	history       []historyEntry
	historyIndex  int
}

// currentDoc returns a pointer to the active document
func (m *model) currentDoc() *document {
	if m.activeTab < 0 || m.activeTab >= len(m.documents) {
		return nil
	}
	return &m.documents[m.activeTab]
}

func (m model) Init() tea.Cmd {
	if m.watchMode {
		cmds := []tea.Cmd{textinput.Blink}
		// Watch all opened files
		for i := range m.documents {
			cmds = append(cmds, watchFile(m.documents[i].filePath, i))
		}
		return tea.Batch(cmds...)
	}
	return textinput.Blink
}

func watchFile(filePath string, tabIndex int) tea.Cmd {
	return func() tea.Msg {
		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			return nil
		}
		defer watcher.Close()

		err = watcher.Add(filePath)
		if err != nil {
			return nil
		}

		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return nil
				}
				if event.Op&fsnotify.Write == fsnotify.Write {
					content, err := os.ReadFile(filePath)
					if err != nil {
						return nil
					}
					return fileReloadMsg{content: string(content), tabIndex: tabIndex}
				}
			case <-watcher.Errors:
				return nil
			}
		}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case fileReloadMsg:
		if msg.tabIndex >= 0 && msg.tabIndex < len(m.documents) {
			doc := &m.documents[msg.tabIndex]
			doc.rawContent = msg.content
			doc.content = msg.content
			if msg.tabIndex == m.activeTab {
				m.renderContent()
				m.extractTOC()
				m.extractLinks()
			}
			cmds = append(cmds, watchFile(doc.filePath, msg.tabIndex))
		}

	case tea.KeyMsg:
		if m.mode == searchMode {
			doc := m.currentDoc()
			if doc == nil {
				return m, nil
			}
			switch msg.String() {
			case "enter":
				m.mode = normalMode
				doc.searchQuery = m.searchInput.Value()
				if doc.searchQuery != "" {
					m.renderContent() // Re-render with highlighting
					m.performSearch()
					if len(doc.searchMatches) > 0 {
						doc.currentMatch = 0
						m.jumpToMatch()
					}
				}
				return m, nil
			case "esc":
				m.mode = normalMode
				m.searchInput.SetValue("")
				doc.searchQuery = ""
				doc.searchMatches = nil
				doc.currentMatch = 0
				m.renderContent()
				return m, nil
			default:
				m.searchInput, cmd = m.searchInput.Update(msg)
				return m, cmd
			}
		}

		if m.mode == tocMode {
			doc := m.currentDoc()
			if doc == nil {
				return m, nil
			}
			switch msg.String() {
			case "q", "esc", "t":
				doc.tocVisible = false
				m.mode = normalMode
				return m, nil
			case "up", "k":
				if doc.tocSelected > 0 {
					doc.tocSelected--
				}
				return m, nil
			case "down", "j":
				if doc.tocSelected < len(doc.tocEntries)-1 {
					doc.tocSelected++
				}
				return m, nil
			case "enter":
				if doc.tocSelected < len(doc.tocEntries) {
					m.jumpToTOCEntry(doc.tocEntries[doc.tocSelected])
					doc.tocVisible = false
					m.mode = normalMode
				}
				return m, nil
			}
			return m, nil
		}

		if m.mode == linkMode {
			doc := m.currentDoc()
			if doc == nil {
				return m, nil
			}
			switch msg.String() {
			case "q", "esc", "l":
				m.mode = normalMode
				return m, nil
			case "j", "down", "n":
				if len(doc.links) > 0 {
					doc.selectedLink = (doc.selectedLink + 1) % len(doc.links)
					m.jumpToSelectedLink()
				}
				return m, nil
			case "k", "up", "N":
				if len(doc.links) > 0 {
					doc.selectedLink--
					if doc.selectedLink < 0 {
						doc.selectedLink = len(doc.links) - 1
					}
					m.jumpToSelectedLink()
				}
				return m, nil
			case "enter":
				if len(doc.links) > 0 && doc.selectedLink < len(doc.links) {
					return m, m.followLink(&doc.links[doc.selectedLink])
				}
				return m, nil
			}
			return m, nil
		}

		// Normal mode
		// Check string representation for all keys since Type doesn't always work reliably
		keyStr := msg.String()

		// Handle navigation keys
		if keyStr == "down" || keyStr == "j" {
			m.moveCursorDown()
			return m, nil
		}
		if keyStr == "up" || keyStr == "k" {
			m.moveCursorUp()
			return m, nil
		}
		if keyStr == "pgdown" {
			// Move by page height
			for i := 0; i < m.viewport.Height; i++ {
				m.moveCursorDown()
			}
			return m, nil
		}
		if keyStr == "pgup" {
			// Move by page height
			for i := 0; i < m.viewport.Height; i++ {
				m.moveCursorUp()
			}
			return m, nil
		}

		// Handle other keys
		switch keyStr {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "g":
			doc := m.currentDoc()
			if doc != nil {
				doc.cursorLine = 0
			}
			m.viewport.GotoTop()
			return m, nil
		case "G":
			doc := m.currentDoc()
			if doc != nil && len(doc.renderedLines) > 0 {
				doc.cursorLine = len(doc.renderedLines) - 1
			}
			m.viewport.GotoBottom()
			return m, nil
		case "/", "ctrl+f":
			m.mode = searchMode
			m.searchInput.Focus()
			m.searchInput.SetValue("")
			return m, nil
		case "n":
			doc := m.currentDoc()
			if doc != nil && len(doc.searchMatches) > 0 {
				doc.currentMatch = (doc.currentMatch + 1) % len(doc.searchMatches)
				m.jumpToMatch()
			}
			return m, nil
		case "N":
			doc := m.currentDoc()
			if doc != nil && len(doc.searchMatches) > 0 {
				doc.currentMatch--
				if doc.currentMatch < 0 {
					doc.currentMatch = len(doc.searchMatches) - 1
				}
				m.jumpToMatch()
			}
			return m, nil
		case "t":
			doc := m.currentDoc()
			if doc != nil {
				doc.tocVisible = !doc.tocVisible
				if doc.tocVisible {
					m.mode = tocMode
					doc.tocSelected = 0
				}
			}
			return m, nil
		case "l":
			// Enter link mode
			doc := m.currentDoc()
			if doc != nil && len(doc.links) > 0 {
				m.mode = linkMode
				doc.selectedLink = 0
				m.jumpToSelectedLink()
			}
			return m, nil
		case "enter":
			// Follow link at cursor position
			if link := m.getLinkAtCurrentLine(); link != nil {
				return m, m.followLink(link)
			}
			return m, nil
		case "b", "alt+left":
			m.goBack()
			return m, nil
		case "f", "alt+right":
			m.goForward()
			return m, nil
		case "tab":
			m.nextTab()
			return m, nil
		case "shift+tab":
			m.prevTab()
			return m, nil
		case "x":
			m.closeTab()
			if len(m.documents) == 0 {
				return m, tea.Quit
			}
			return m, nil
		case "1", "2", "3", "4", "5", "6", "7", "8", "9":
			tabNum := int(keyStr[0] - '0')
			if tabNum > 0 && tabNum <= len(m.documents) {
				m.switchToTab(tabNum - 1)
			}
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		headerHeight := 2
		footerHeight := 2
		verticalMargins := headerHeight + footerHeight

		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-verticalMargins)
			m.viewport.YPosition = headerHeight
			m.renderContent()
			m.extractTOC()
			m.extractLinks()
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - verticalMargins
			m.renderContent()
		}
	}

	// Don't pass key messages to viewport in normal mode (we handle cursor ourselves)
	// But do pass other messages (like mouse events) to viewport
	if m.mode != normalMode {
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		// In normal mode, only pass non-key messages to viewport
		if _, isKeyMsg := msg.(tea.KeyMsg); !isKeyMsg {
			m.viewport, cmd = m.viewport.Update(msg)
			cmds = append(cmds, cmd)
		}
	}
	return m, tea.Batch(cmds...)
}

func (m *model) renderContent() {
	doc := m.currentDoc()
	if doc == nil || m.viewport.Width == 0 {
		return
	}

	renderer, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle(m.style),
		glamour.WithWordWrap(m.viewport.Width-4),
	)
	if err != nil {
		m.viewport.SetContent("Error rendering markdown: " + err.Error())
		return
	}

	// Render markdown normally first
	rendered, err := renderer.Render(doc.content)
	if err != nil {
		m.viewport.SetContent("Error rendering markdown: " + err.Error())
		return
	}

	// Apply search highlighting to the rendered output
	if doc.searchQuery != "" {
		rendered = m.highlightRenderedMatches(rendered)
	}

	// Highlight all links to make them visible
	rendered = m.highlightAllLinks(rendered)

	// If in link mode, highlight the selected link
	if m.mode == linkMode && len(doc.links) > 0 && doc.selectedLink < len(doc.links) {
		rendered = m.highlightSelectedLink(rendered, &doc.links[doc.selectedLink])
	}

	doc.renderedLines = strings.Split(rendered, "\n")

	// Add cursor indicator to show current position
	rendered = m.addCursorIndicator(doc.renderedLines)

	m.viewport.SetContent(rendered)
}

func (m *model) highlightRenderedMatches(rendered string) string {
	doc := m.currentDoc()
	if doc == nil || doc.searchQuery == "" {
		return rendered
	}

	// Create case-insensitive regex for the search query
	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(doc.searchQuery))
	if err != nil {
		return rendered
	}

	// Use inverse video to highlight - swaps foreground/background colors
	// This preserves whatever styling is already there
	highlightStart := "\033[7m"  // Inverse video on
	highlightEnd := "\033[27m"   // Inverse video off

	// Replace all matches with highlighted version
	result := re.ReplaceAllStringFunc(rendered, func(match string) string {
		return highlightStart + match + highlightEnd
	})

	return result
}

func (m *model) highlightAllLinks(rendered string) string {
	doc := m.currentDoc()
	if doc == nil {
		return rendered
	}
	// Make all links underlined and blue-ish so they're always visible
	for i := range doc.links {
		linkText := doc.links[i].text
		escapedText := regexp.QuoteMeta(linkText)

		re, err := regexp.Compile(escapedText)
		if err != nil {
			continue
		}

		// Underline + blue color
		highlightStart := "\033[4m\033[38;5;33m"  // Underline + blue
		highlightEnd := "\033[24m\033[39m"        // No underline + default color

		// Replace first occurrence (to avoid highlighting same text multiple times)
		found := false
		rendered = re.ReplaceAllStringFunc(rendered, func(match string) string {
			if !found {
				found = true
				return highlightStart + match + highlightEnd
			}
			return match
		})
	}
	return rendered
}

func (m *model) highlightSelectedLink(rendered string, link *link) string {
	// Highlight the selected link with bright cyan background and arrows
	linkText := link.text
	escapedText := regexp.QuoteMeta(linkText)

	re, err := regexp.Compile(escapedText)
	if err != nil {
		return rendered
	}

	// Bright cyan background with black text and arrows
	highlightStart := "\033[48;5;51m\033[38;5;16m"
	highlightEnd := "\033[0m"

	// Only highlight the first occurrence
	found := false
	result := re.ReplaceAllStringFunc(rendered, func(match string) string {
		if !found {
			found = true
			return highlightStart + " ► " + match + " ◄ " + highlightEnd
		}
		return match
	})

	return result
}

func (m *model) addCursorIndicator(lines []string) string {
	doc := m.currentDoc()
	if doc == nil {
		return strings.Join(lines, "\n")
	}
	// Add a visual cursor indicator to show the current line
	// doc.cursorLine is the absolute line number in the document

	// Make a copy of lines and add cursor to the appropriate line
	modifiedLines := make([]string, len(lines))
	copy(modifiedLines, lines)

	if doc.cursorLine >= 0 && doc.cursorLine < len(modifiedLines) {
		// Add a cursor indicator with subtle background
		cursorMarker := "\033[48;5;236m▶\033[0m " // Dark gray background with arrow
		modifiedLines[doc.cursorLine] = cursorMarker + modifiedLines[doc.cursorLine]
	}

	return strings.Join(modifiedLines, "\n")
}

func (m *model) performSearch() {
	doc := m.currentDoc()
	if doc == nil {
		return
	}
	doc.searchMatches = nil
	if doc.searchQuery == "" {
		return
	}

	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(doc.searchQuery))
	if err != nil {
		return
	}

	for i, line := range doc.renderedLines {
		if re.MatchString(line) {
			doc.searchMatches = append(doc.searchMatches, i)
		}
	}
}

func (m *model) jumpToMatch() {
	doc := m.currentDoc()
	if doc == nil || len(doc.searchMatches) == 0 || doc.currentMatch >= len(doc.searchMatches) {
		return
	}

	targetLine := doc.searchMatches[doc.currentMatch]
	m.viewport.SetYOffset(targetLine)
}

func (m *model) jumpToSelectedLink() {
	doc := m.currentDoc()
	if doc == nil || len(doc.links) == 0 || doc.selectedLink >= len(doc.links) {
		return
	}

	// Jump to the line where the selected link is
	// Use the same heuristic as TOC (line * 2)
	targetLine := doc.links[doc.selectedLink].line * 2
	if targetLine < len(doc.renderedLines) {
		m.viewport.SetYOffset(targetLine)
	}
}

func (m *model) moveCursorDown() {
	doc := m.currentDoc()
	if doc == nil {
		return
	}
	if len(doc.renderedLines) == 0 {
		return
	}

	// Move cursor down one line
	if doc.cursorLine < len(doc.renderedLines)-1 {
		doc.cursorLine++
	}

	// Auto-scroll viewport if cursor goes off bottom of screen
	viewportBottom := m.viewport.YOffset + m.viewport.Height - 1
	if doc.cursorLine > viewportBottom {
		m.viewport.LineDown(1)
	}
}

func (m *model) moveCursorUp() {
	doc := m.currentDoc()
	if doc == nil {
		return
	}
	// Move cursor up one line
	if doc.cursorLine > 0 {
		doc.cursorLine--
	}

	// Auto-scroll viewport if cursor goes off top of screen
	if doc.cursorLine < m.viewport.YOffset {
		m.viewport.LineUp(1)
	}
}

func (m *model) extractTOC() {
	doc := m.currentDoc()
	if doc == nil {
		return
	}
	doc.tocEntries = nil
	lines := strings.Split(doc.rawContent, "\n")

	headerRe := regexp.MustCompile(`^(#{1,6})\s+(.+)$`)

	for i, line := range lines {
		if matches := headerRe.FindStringSubmatch(line); matches != nil {
			level := len(matches[1])
			title := strings.TrimSpace(matches[2])
			doc.tocEntries = append(doc.tocEntries, tocEntry{
				level: level,
				title: title,
				line:  i,
			})
		}
	}
}

func (m *model) extractLinks() {
	doc := m.currentDoc()
	if doc == nil {
		return
	}
	doc.links = nil
	lines := strings.Split(doc.rawContent, "\n")

	// Match markdown links: [text](url)
	linkRe := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)

	for i, line := range lines {
		matches := linkRe.FindAllStringSubmatch(line, -1)
		for _, match := range matches {
			if len(match) >= 3 {
				doc.links = append(doc.links, link{
					text: match[1],
					url:  match[2],
					line: i,
				})
			}
		}
	}
}

func (m *model) getLinkAtCurrentLine() *link {
	doc := m.currentDoc()
	if doc == nil {
		return nil
	}
	// doc.cursorLine is the absolute line where the cursor is

	// Check if any link is near the cursor line
	for i := range doc.links {
		// Rough heuristic: rendered line is approximately 2x source line
		renderedLine := doc.links[i].line * 2
		// Check if link is within 3 lines of cursor
		if renderedLine >= doc.cursorLine-3 && renderedLine <= doc.cursorLine+3 {
			return &doc.links[i]
		}
	}
	return nil
}

func (m *model) followLink(l *link) tea.Cmd {
	doc := m.currentDoc()
	if doc == nil {
		return nil
	}

	// Save current state to history
	m.history = append(m.history[:m.historyIndex+1], historyEntry{
		content:  doc.rawContent,
		filePath: doc.filePath,
		yOffset:  m.viewport.YOffset,
	})
	m.historyIndex = len(m.history) - 1

	// Determine link type and handle accordingly
	url := l.url

	// Check if it's a web URL
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		m.openInBrowser(url)
		return nil
	}

	// Check if it's an anchor link (same document)
	if strings.HasPrefix(url, "#") {
		m.jumpToAnchor(url[1:])
		return nil
	}

	// Otherwise treat as file path (relative or absolute)
	targetPath := url
	if !filepath.IsAbs(targetPath) {
		// Resolve relative to current file's directory
		baseDir := filepath.Dir(doc.filePath)
		targetPath = filepath.Join(baseDir, targetPath)
	}

	// Clean the path
	targetPath = filepath.Clean(targetPath)

	// Check if file exists
	if _, err := os.Stat(targetPath); os.IsNotExist(err) {
		return nil // File doesn't exist, do nothing
	}

	// Read and load the new file
	content, err := os.ReadFile(targetPath)
	if err != nil {
		return nil
	}

	doc.rawContent = string(content)
	doc.content = string(content)
	doc.filePath = targetPath
	doc.fileName = filepath.Base(targetPath)
	doc.searchQuery = ""
	doc.searchMatches = nil
	m.renderContent()
	m.extractTOC()
	m.extractLinks()
	m.viewport.GotoTop()

	return nil
}

func (m *model) openInBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	}
	if cmd != nil {
		cmd.Start()
	}
}

func (m *model) jumpToAnchor(anchor string) {
	doc := m.currentDoc()
	if doc == nil {
		return
	}
	// Convert anchor to header text (rough match)
	anchorLower := strings.ToLower(anchor)
	anchorLower = strings.ReplaceAll(anchorLower, "-", " ")

	for _, entry := range doc.tocEntries {
		titleLower := strings.ToLower(entry.title)
		if strings.Contains(titleLower, anchorLower) {
			m.jumpToTOCEntry(entry)
			return
		}
	}
}

func (m *model) goBack() {
	doc := m.currentDoc()
	if doc == nil || m.historyIndex <= 0 {
		return
	}

	m.historyIndex--
	entry := m.history[m.historyIndex]

	doc.rawContent = entry.content
	doc.content = entry.content
	doc.filePath = entry.filePath
	doc.fileName = filepath.Base(entry.filePath)
	doc.searchQuery = ""
	doc.searchMatches = nil
	m.renderContent()
	m.extractTOC()
	m.extractLinks()
	m.viewport.SetYOffset(entry.yOffset)
}

func (m *model) goForward() {
	doc := m.currentDoc()
	if doc == nil || m.historyIndex >= len(m.history)-1 {
		return
	}

	m.historyIndex++
	entry := m.history[m.historyIndex]

	doc.rawContent = entry.content
	doc.content = entry.content
	doc.filePath = entry.filePath
	doc.fileName = filepath.Base(entry.filePath)
	doc.searchQuery = ""
	doc.searchMatches = nil
	m.renderContent()
	m.extractTOC()
	m.extractLinks()
	m.viewport.SetYOffset(entry.yOffset)
}

func (m *model) jumpToTOCEntry(entry tocEntry) {
	doc := m.currentDoc()
	if doc == nil {
		return
	}
	// Find the approximate position in rendered content
	// This is a simple heuristic - could be improved
	targetLine := entry.line * 2 // Rough estimate
	if targetLine < len(doc.renderedLines) {
		m.viewport.SetYOffset(targetLine)
	}
}

// nextTab switches to the next tab
func (m *model) nextTab() {
	if len(m.documents) == 0 {
		return
	}
	// Save current viewport position
	if doc := m.currentDoc(); doc != nil {
		doc.yOffset = m.viewport.YOffset
	}

	m.activeTab = (m.activeTab + 1) % len(m.documents)
	m.switchToTab(m.activeTab)
}

// prevTab switches to the previous tab
func (m *model) prevTab() {
	if len(m.documents) == 0 {
		return
	}
	// Save current viewport position
	if doc := m.currentDoc(); doc != nil {
		doc.yOffset = m.viewport.YOffset
	}

	m.activeTab--
	if m.activeTab < 0 {
		m.activeTab = len(m.documents) - 1
	}
	m.switchToTab(m.activeTab)
}

// switchToTab switches to a specific tab by index
func (m *model) switchToTab(index int) {
	if index < 0 || index >= len(m.documents) {
		return
	}
	// Save current tab's viewport position
	if doc := m.currentDoc(); doc != nil {
		doc.yOffset = m.viewport.YOffset
	}

	m.activeTab = index
	doc := m.currentDoc()
	if doc == nil {
		return
	}

	// Restore viewport position
	m.viewport.SetYOffset(doc.yOffset)

	// Re-render content for new tab
	m.renderContent()
	m.extractTOC()
	m.extractLinks()
}

// closeTab closes the current tab
func (m *model) closeTab() {
	if len(m.documents) == 0 {
		return
	}

	// Remove the current tab
	m.documents = append(m.documents[:m.activeTab], m.documents[m.activeTab+1:]...)

	// Adjust active tab index
	if len(m.documents) == 0 {
		return
	}
	if m.activeTab >= len(m.documents) {
		m.activeTab = len(m.documents) - 1
	}

	// Switch to the new active tab
	m.switchToTab(m.activeTab)
}

func (m model) getViewportWithCursor() string {
	doc := m.currentDoc()
	if doc == nil {
		return ""
	}
	// Get the visible lines based on viewport offset
	startLine := m.viewport.YOffset
	endLine := startLine + m.viewport.Height

	if endLine > len(doc.renderedLines) {
		endLine = len(doc.renderedLines)
	}
	if startLine >= len(doc.renderedLines) {
		return ""
	}

	// Make a copy of the visible lines so we don't modify the original
	visibleLines := make([]string, endLine-startLine)
	copy(visibleLines, doc.renderedLines[startLine:endLine])

	// Add cursor indicator to the visible lines
	// The cursor position relative to the visible window is:
	// cursorLine - startLine
	relativeCursorPos := doc.cursorLine - startLine

	if relativeCursorPos >= 0 && relativeCursorPos < len(visibleLines) {
		cursorMarker := "\033[48;5;236m▶\033[0m " // Dark gray background with arrow
		visibleLines[relativeCursorPos] = cursorMarker + visibleLines[relativeCursorPos]
	}

	return strings.Join(visibleLines, "\n")
}

func (m model) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}

	doc := m.currentDoc()
	if doc == nil {
		return "\n  No documents open"
	}

	// Header with tabs
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("99")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		Width(m.viewport.Width)

	watchIndicator := ""
	if m.watchMode {
		watchIndicator = " 🔄"
	}

	// Build tab display
	var headerText string
	if len(m.documents) > 1 {
		var tabs []string
		for i, d := range m.documents {
			tabNum := i + 1
			if i == m.activeTab {
				// Active tab with highlight
				tabs = append(tabs, fmt.Sprintf("[%d:%s]", tabNum, d.fileName))
			} else {
				// Inactive tab
				tabs = append(tabs, fmt.Sprintf(" %d:%s ", tabNum, d.fileName))
			}
		}
		headerText = fmt.Sprintf(" %s%s", strings.Join(tabs, " "), watchIndicator)
	} else {
		headerText = fmt.Sprintf(" 📄 %s%s", doc.fileName, watchIndicator)
	}

	header := headerStyle.Render(headerText)

	// Footer
	var footer string
	if m.mode == searchMode {
		footer = m.renderSearchFooter()
	} else if m.mode == linkMode {
		footer = m.renderLinkFooter()
	} else {
		footer = m.renderNormalFooter()
	}

	// TOC Sidebar
	if doc.tocVisible {
		return m.renderWithTOC(header, footer)
	}

	// Get viewport content with cursor indicator
	viewportContent := m.getViewportWithCursor()
	return fmt.Sprintf("%s\n%s\n%s", header, viewportContent, footer)
}

func (m model) renderNormalFooter() string {
	doc := m.currentDoc()
	if doc == nil {
		return ""
	}

	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderTop(true).
		Width(m.viewport.Width)

	scrollPercent := int(m.viewport.ScrollPercent() * 100)
	position := fmt.Sprintf("%d%%", scrollPercent)
	if scrollPercent >= 100 {
		position = "Bottom"
	} else if scrollPercent == 0 {
		position = "Top"
	}

	// Add history navigation hints
	historyInfo := ""
	if len(m.history) > 0 {
		historyInfo = " • b/f: back/forward"
	}

	// Add tab navigation hints if multiple tabs
	tabHint := ""
	if len(m.documents) > 1 {
		tabHint = " • Tab/x: switch/close"
	}

	// Add link mode hint
	linkHint := ""
	if len(doc.links) > 0 {
		linkHint = fmt.Sprintf(" • l: links (%d)", len(doc.links))
	}

	// Show link info if cursor is on a link
	cursorLinkInfo := ""
	if link := m.getLinkAtCurrentLine(); link != nil {
		cursorLinkInfo = fmt.Sprintf(" • 🔗 [%s]", link.text)
	}

	instructions := "↑/↓: scroll • /: search • t: TOC • g/G: top/bottom • q: quit"
	if doc.searchQuery != "" {
		matchInfo := fmt.Sprintf(" [%d/%d matches]", doc.currentMatch+1, len(doc.searchMatches))
		instructions = "n/N: next/prev • " + instructions + matchInfo
	}

	footerText := fmt.Sprintf(" %s%s%s%s%s | %s", instructions, historyInfo, tabHint, linkHint, cursorLinkInfo, position)
	return footerStyle.Render(footerText)
}

func (m model) renderLinkFooter() string {
	doc := m.currentDoc()
	if doc == nil {
		return ""
	}

	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderTop(true).
		Width(m.viewport.Width)

	var linkInfo string
	if len(doc.links) > 0 && doc.selectedLink < len(doc.links) {
		link := doc.links[doc.selectedLink]
		linkInfo = fmt.Sprintf("Link %d/%d: [%s](%s)", doc.selectedLink+1, len(doc.links), link.text, link.url)
	} else {
		linkInfo = "No links in document"
	}

	instructions := "j/k or ↑/↓: navigate • Enter: follow • Esc: exit link mode"
	footerText := fmt.Sprintf(" %s | %s", instructions, linkInfo)
	return footerStyle.Render(footerText)
}

func (m model) renderSearchFooter() string {
	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderTop(true).
		Width(m.viewport.Width)

	searchPrompt := fmt.Sprintf(" Search: %s", m.searchInput.View())
	return footerStyle.Render(searchPrompt)
}

func (m model) renderWithTOC(header, footer string) string {
	doc := m.currentDoc()
	if doc == nil {
		return ""
	}

	tocWidth := 40

	tocStyle := lipgloss.NewStyle().
		Width(tocWidth).
		Height(m.viewport.Height).
		BorderStyle(lipgloss.NormalBorder()).
		BorderRight(true).
		Padding(1)

	var tocContent strings.Builder
	tocContent.WriteString(lipgloss.NewStyle().Bold(true).Render("Table of Contents"))
	tocContent.WriteString("\n\n")

	for i, entry := range doc.tocEntries {
		indent := strings.Repeat("  ", entry.level-1)
		prefix := "  "
		if i == doc.tocSelected {
			prefix = "→ "
		}
		line := fmt.Sprintf("%s%s%s\n", prefix, indent, entry.title)
		if i == doc.tocSelected {
			line = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99")).Render(line)
		}
		tocContent.WriteString(line)
	}

	toc := tocStyle.Render(tocContent.String())

	// Adjust viewport width for content
	viewportContent := m.viewport.View()

	contentArea := lipgloss.JoinHorizontal(lipgloss.Top, toc, viewportContent)

	return fmt.Sprintf("%s\n%s\n%s", header, contentArea, footer)
}

// Start launches the markdown viewer with multiple files
func Start(files []string, watchMode bool, style string) error {
	if len(files) == 0 {
		return fmt.Errorf("no files provided")
	}

	ti := textinput.New()
	ti.Placeholder = "Search..."
	ti.CharLimit = 100

	// Create document for each file
	documents := make([]document, 0, len(files))
	for _, filePath := range files {
		content, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("error reading file %s: %w", filePath, err)
		}

		documents = append(documents, document{
			content:    string(content),
			rawContent: string(content),
			fileName:   filepath.Base(filePath),
			filePath:   filePath,
			yOffset:    0,
			cursorLine: 0,
		})
	}

	m := model{
		documents:    documents,
		activeTab:    0,
		ready:        false,
		mode:         normalMode,
		searchInput:  ti,
		watchMode:    watchMode,
		style:        style,
		history:      make([]historyEntry, 0),
		historyIndex: -1,
	}

	p := tea.NewProgram(
		m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running viewer: %w", err)
	}

	return nil
}
