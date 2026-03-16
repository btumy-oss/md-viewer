package viewer

import (
	"testing"
)

func TestExtractLinks(t *testing.T) {
	m := &model{
		rawContent: `# Test Document

Here's a [local link](file.md) and a [web link](https://example.com).

Also an [anchor link](#section).
`,
	}

	m.extractLinks()

	if len(m.links) != 3 {
		t.Errorf("Expected 3 links, got %d", len(m.links))
	}

	// Test first link
	if m.links[0].text != "local link" {
		t.Errorf("Expected 'local link', got '%s'", m.links[0].text)
	}
	if m.links[0].url != "file.md" {
		t.Errorf("Expected 'file.md', got '%s'", m.links[0].url)
	}

	// Test second link
	if m.links[1].text != "web link" {
		t.Errorf("Expected 'web link', got '%s'", m.links[1].text)
	}
	if m.links[1].url != "https://example.com" {
		t.Errorf("Expected 'https://example.com', got '%s'", m.links[1].url)
	}

	// Test third link
	if m.links[2].text != "anchor link" {
		t.Errorf("Expected 'anchor link', got '%s'", m.links[2].text)
	}
	if m.links[2].url != "#section" {
		t.Errorf("Expected '#section', got '%s'", m.links[2].url)
	}
}

func TestExtractTOC(t *testing.T) {
	m := &model{
		rawContent: `# Header 1

Some content.

## Header 2

More content.

### Header 3

Even more.
`,
	}

	m.extractTOC()

	if len(m.tocEntries) != 3 {
		t.Errorf("Expected 3 TOC entries, got %d", len(m.tocEntries))
	}

	if m.tocEntries[0].title != "Header 1" {
		t.Errorf("Expected 'Header 1', got '%s'", m.tocEntries[0].title)
	}
	if m.tocEntries[0].level != 1 {
		t.Errorf("Expected level 1, got %d", m.tocEntries[0].level)
	}

	if m.tocEntries[1].title != "Header 2" {
		t.Errorf("Expected 'Header 2', got '%s'", m.tocEntries[1].title)
	}
	if m.tocEntries[1].level != 2 {
		t.Errorf("Expected level 2, got %d", m.tocEntries[1].level)
	}
}

func TestLinkParsing(t *testing.T) {
	// Test various link formats
	testCases := []struct {
		name     string
		markdown string
		expected int
	}{
		{
			name:     "Multiple links on one line",
			markdown: "Check [link1](url1) and [link2](url2)",
			expected: 2,
		},
		{
			name:     "Link with special characters",
			markdown: "[Complex Link!](https://example.com/path?query=value&other=123)",
			expected: 1,
		},
		{
			name:     "No links",
			markdown: "Just plain text with no links",
			expected: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := &model{rawContent: tc.markdown}
			m.extractLinks()
			if len(m.links) != tc.expected {
				t.Errorf("Expected %d links, got %d", tc.expected, len(m.links))
			}
		})
	}
}
