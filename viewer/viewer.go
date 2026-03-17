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
}

type model struct {
	viewport     viewport.Model
	content      string
	rawContent   string
	fileName     string
	filePath     string
	ready        bool
	mode         viewMode
	searchInput  textinput.Model
	searchQuery  string
	searchMatches []int
	currentMatch int
	tocEntries   []tocEntry
	tocVisible   bool
	tocSelected  int
	watchMode    bool
	renderedLines []string
	width        int
	height       int
	style        string
	links        []link
	selectedLink int
	history      []historyEntry
	historyIndex int
}

func (m model) Init() tea.Cmd {
	if m.watchMode {
		return tea.Batch(textinput.Blink, watchFile(m.filePath))
	}
	return textinput.Blink
}

func watchFile(filePath string) tea.Cmd {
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
					return fileReloadMsg{content: string(content)}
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
		m.rawContent = msg.content
		m.content = msg.content
		m.renderContent()
		m.extractTOC()
		m.extractLinks()
		cmds = append(cmds, watchFile(m.filePath))

	case tea.KeyMsg:
		if m.mode == searchMode {
			switch msg.String() {
			case "enter":
				m.mode = normalMode
				m.searchQuery = m.searchInput.Value()
				if m.searchQuery != "" {
					m.renderContent() // Re-render with highlighting
					m.performSearch()
					if len(m.searchMatches) > 0 {
						m.currentMatch = 0
						m.jumpToMatch()
					}
				}
				return m, nil
			case "esc":
				m.mode = normalMode
				m.searchInput.SetValue("")
				m.searchQuery = ""
				m.searchMatches = nil
				m.currentMatch = 0
				m.renderContent()
				return m, nil
			default:
				m.searchInput, cmd = m.searchInput.Update(msg)
				return m, cmd
			}
		}

		if m.mode == tocMode {
			switch msg.String() {
			case "q", "esc", "t":
				m.tocVisible = false
				m.mode = normalMode
				return m, nil
			case "up", "k":
				if m.tocSelected > 0 {
					m.tocSelected--
				}
				return m, nil
			case "down", "j":
				if m.tocSelected < len(m.tocEntries)-1 {
					m.tocSelected++
				}
				return m, nil
			case "enter":
				if m.tocSelected < len(m.tocEntries) {
					m.jumpToTOCEntry(m.tocEntries[m.tocSelected])
					m.tocVisible = false
					m.mode = normalMode
				}
				return m, nil
			}
			return m, nil
		}

		if m.mode == linkMode {
			switch msg.String() {
			case "q", "esc", "l":
				m.mode = normalMode
				return m, nil
			case "j", "down", "n":
				if len(m.links) > 0 {
					m.selectedLink = (m.selectedLink + 1) % len(m.links)
					m.jumpToSelectedLink()
				}
				return m, nil
			case "k", "up", "N":
				if len(m.links) > 0 {
					m.selectedLink--
					if m.selectedLink < 0 {
						m.selectedLink = len(m.links) - 1
					}
					m.jumpToSelectedLink()
				}
				return m, nil
			case "enter":
				if len(m.links) > 0 && m.selectedLink < len(m.links) {
					return m, m.followLink(&m.links[m.selectedLink])
				}
				return m, nil
			}
			return m, nil
		}

		// Normal mode
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "g":
			m.viewport.GotoTop()
			return m, nil
		case "G":
			m.viewport.GotoBottom()
			return m, nil
		case "/", "ctrl+f":
			m.mode = searchMode
			m.searchInput.Focus()
			m.searchInput.SetValue("")
			return m, nil
		case "n":
			if len(m.searchMatches) > 0 {
				m.currentMatch = (m.currentMatch + 1) % len(m.searchMatches)
				m.jumpToMatch()
			}
			return m, nil
		case "N":
			if len(m.searchMatches) > 0 {
				m.currentMatch--
				if m.currentMatch < 0 {
					m.currentMatch = len(m.searchMatches) - 1
				}
				m.jumpToMatch()
			}
			return m, nil
		case "t":
			m.tocVisible = !m.tocVisible
			if m.tocVisible {
				m.mode = tocMode
				m.tocSelected = 0
			}
			return m, nil
		case "l":
			// Enter link mode
			if len(m.links) > 0 {
				m.mode = linkMode
				m.selectedLink = 0
				m.jumpToSelectedLink()
			}
			return m, nil
		case "b", "alt+left":
			m.goBack()
			return m, nil
		case "f", "alt+right":
			m.goForward()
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

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m *model) renderContent() {
	if m.viewport.Width == 0 {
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
	rendered, err := renderer.Render(m.content)
	if err != nil {
		m.viewport.SetContent("Error rendering markdown: " + err.Error())
		return
	}

	// Apply search highlighting to the rendered output
	if m.searchQuery != "" {
		rendered = m.highlightRenderedMatches(rendered)
	}

	// Highlight all links to make them visible
	rendered = m.highlightAllLinks(rendered)

	// If in link mode, highlight the selected link
	if m.mode == linkMode && len(m.links) > 0 && m.selectedLink < len(m.links) {
		rendered = m.highlightSelectedLink(rendered, &m.links[m.selectedLink])
	}

	m.renderedLines = strings.Split(rendered, "\n")
	m.viewport.SetContent(rendered)
}

func (m *model) highlightRenderedMatches(rendered string) string {
	if m.searchQuery == "" {
		return rendered
	}

	// Create case-insensitive regex for the search query
	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(m.searchQuery))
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
	// Make all links underlined and blue-ish so they're always visible
	for i := range m.links {
		linkText := m.links[i].text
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

func (m *model) performSearch() {
	m.searchMatches = nil
	if m.searchQuery == "" {
		return
	}

	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(m.searchQuery))
	if err != nil {
		return
	}

	for i, line := range m.renderedLines {
		if re.MatchString(line) {
			m.searchMatches = append(m.searchMatches, i)
		}
	}
}

func (m *model) jumpToMatch() {
	if len(m.searchMatches) == 0 || m.currentMatch >= len(m.searchMatches) {
		return
	}

	targetLine := m.searchMatches[m.currentMatch]
	m.viewport.SetYOffset(targetLine)
}

func (m *model) jumpToSelectedLink() {
	if len(m.links) == 0 || m.selectedLink >= len(m.links) {
		return
	}

	// Jump to the line where the selected link is
	// Use the same heuristic as TOC (line * 2)
	targetLine := m.links[m.selectedLink].line * 2
	if targetLine < len(m.renderedLines) {
		m.viewport.SetYOffset(targetLine)
	}
}

func (m *model) extractTOC() {
	m.tocEntries = nil
	lines := strings.Split(m.rawContent, "\n")

	headerRe := regexp.MustCompile(`^(#{1,6})\s+(.+)$`)

	for i, line := range lines {
		if matches := headerRe.FindStringSubmatch(line); matches != nil {
			level := len(matches[1])
			title := strings.TrimSpace(matches[2])
			m.tocEntries = append(m.tocEntries, tocEntry{
				level: level,
				title: title,
				line:  i,
			})
		}
	}
}

func (m *model) extractLinks() {
	m.links = nil
	lines := strings.Split(m.rawContent, "\n")

	// Match markdown links: [text](url)
	linkRe := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)

	for i, line := range lines {
		matches := linkRe.FindAllStringSubmatch(line, -1)
		for _, match := range matches {
			if len(match) >= 3 {
				m.links = append(m.links, link{
					text: match[1],
					url:  match[2],
					line: i,
				})
			}
		}
	}
}

func (m *model) getLinkAtCurrentLine() *link {
	currentLine := m.viewport.YOffset
	// Account for rendering offset (headers, padding, etc.)
	// Check links near the current viewport position
	for i := range m.links {
		// Rough heuristic: rendered line is approximately 2x source line
		renderedLine := m.links[i].line * 2
		if renderedLine >= currentLine-2 && renderedLine <= currentLine+2 {
			return &m.links[i]
		}
	}
	return nil
}

func (m *model) followLink(l *link) tea.Cmd {
	// Save current state to history
	m.history = append(m.history[:m.historyIndex+1], historyEntry{
		content:  m.rawContent,
		filePath: m.filePath,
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
		baseDir := filepath.Dir(m.filePath)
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

	m.rawContent = string(content)
	m.content = string(content)
	m.filePath = targetPath
	m.fileName = filepath.Base(targetPath)
	m.searchQuery = ""
	m.searchMatches = nil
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
	// Convert anchor to header text (rough match)
	anchorLower := strings.ToLower(anchor)
	anchorLower = strings.ReplaceAll(anchorLower, "-", " ")

	for _, entry := range m.tocEntries {
		titleLower := strings.ToLower(entry.title)
		if strings.Contains(titleLower, anchorLower) {
			m.jumpToTOCEntry(entry)
			return
		}
	}
}

func (m *model) goBack() {
	if m.historyIndex <= 0 {
		return
	}

	m.historyIndex--
	entry := m.history[m.historyIndex]

	m.rawContent = entry.content
	m.content = entry.content
	m.filePath = entry.filePath
	m.fileName = filepath.Base(entry.filePath)
	m.searchQuery = ""
	m.searchMatches = nil
	m.renderContent()
	m.extractTOC()
	m.extractLinks()
	m.viewport.SetYOffset(entry.yOffset)
}

func (m *model) goForward() {
	if m.historyIndex >= len(m.history)-1 {
		return
	}

	m.historyIndex++
	entry := m.history[m.historyIndex]

	m.rawContent = entry.content
	m.content = entry.content
	m.filePath = entry.filePath
	m.fileName = filepath.Base(entry.filePath)
	m.searchQuery = ""
	m.searchMatches = nil
	m.renderContent()
	m.extractTOC()
	m.extractLinks()
	m.viewport.SetYOffset(entry.yOffset)
}

func (m *model) jumpToTOCEntry(entry tocEntry) {
	// Find the approximate position in rendered content
	// This is a simple heuristic - could be improved
	targetLine := entry.line * 2 // Rough estimate
	if targetLine < len(m.renderedLines) {
		m.viewport.SetYOffset(targetLine)
	}
}

func (m model) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}

	// Header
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
	header := headerStyle.Render(fmt.Sprintf(" 📄 %s%s", m.fileName, watchIndicator))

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
	if m.tocVisible {
		return m.renderWithTOC(header, footer)
	}

	return fmt.Sprintf("%s\n%s\n%s", header, m.viewport.View(), footer)
}

func (m model) renderNormalFooter() string {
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

	// Add link mode hint
	linkHint := ""
	if len(m.links) > 0 {
		linkHint = fmt.Sprintf(" • l: links (%d)", len(m.links))
	}

	instructions := "↑/↓: scroll • /: search • t: TOC • g/G: top/bottom • q: quit"
	if m.searchQuery != "" {
		matchInfo := fmt.Sprintf(" [%d/%d matches]", m.currentMatch+1, len(m.searchMatches))
		instructions = "n/N: next/prev • " + instructions + matchInfo
	}

	footerText := fmt.Sprintf(" %s%s%s | %s", instructions, historyInfo, linkHint, position)
	return footerStyle.Render(footerText)
}

func (m model) renderLinkFooter() string {
	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderTop(true).
		Width(m.viewport.Width)

	var linkInfo string
	if len(m.links) > 0 && m.selectedLink < len(m.links) {
		link := m.links[m.selectedLink]
		linkInfo = fmt.Sprintf("Link %d/%d: [%s](%s)", m.selectedLink+1, len(m.links), link.text, link.url)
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

	for i, entry := range m.tocEntries {
		indent := strings.Repeat("  ", entry.level-1)
		prefix := "  "
		if i == m.tocSelected {
			prefix = "→ "
		}
		line := fmt.Sprintf("%s%s%s\n", prefix, indent, entry.title)
		if i == m.tocSelected {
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

// Start launches the markdown viewer
func Start(content, fileName string, watchMode bool, style string) error {
	ti := textinput.New()
	ti.Placeholder = "Search..."
	ti.CharLimit = 100

	m := model{
		content:      content,
		rawContent:   content,
		fileName:     fileName,
		filePath:     fileName,
		ready:        false,
		mode:         normalMode,
		searchInput:  ti,
		watchMode:    watchMode,
		tocVisible:   false,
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
