package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	floatingBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(1, 2)

	floatingTitle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
			Bold(true).
			Padding(0, 1)
)

// FloatingPanel represents a centered floating panel/modal.
type FloatingPanel struct {
	Title  string
	Width  int
	Height int
}

// NewFloatingPanel creates a new floating panel.
func NewFloatingPanel(title string, width, height int) *FloatingPanel {
	return &FloatingPanel{
		Title:  title,
		Width:  width,
		Height: height,
	}
}

// Render renders the floating panel with the given content, centered on screen.
func (f *FloatingPanel) Render(content string, screenWidth, screenHeight int) string {
	// Build the panel
	titleBar := floatingTitle.Render(f.Title)

	innerWidth := f.Width - 4 // Account for border and padding
	if innerWidth < 10 {
		innerWidth = 10
	}

	// Style the content area
	styledContent := lipgloss.NewStyle().
		Width(innerWidth).
		Height(f.Height - 4). // Account for border, padding, title
		Render(content)

	panel := titleBar + "\n" + styledContent

	// Apply border
	bordered := floatingBorder.
		Width(f.Width).
		Render(panel)

	// Center horizontally
	panelWidth := lipgloss.Width(bordered)
	leftPad := (screenWidth - panelWidth) / 2
	if leftPad < 0 {
		leftPad = 0
	}

	// Center vertically
	panelHeight := lipgloss.Height(bordered)
	topPad := (screenHeight - panelHeight) / 2
	if topPad < 0 {
		topPad = 0
	}

	// Build centered output
	lines := strings.Split(bordered, "\n")
	var result strings.Builder

	// Top padding
	for i := 0; i < topPad; i++ {
		result.WriteString(strings.Repeat(" ", screenWidth) + "\n")
	}

	// Panel lines with left padding
	padding := strings.Repeat(" ", leftPad)
	for _, line := range lines {
		result.WriteString(padding + line + "\n")
	}

	return result.String()
}

// OverlayOn renders the floating panel on top of existing content.
func (f *FloatingPanel) OverlayOn(content, background string, screenWidth, screenHeight int) string {
	// Get background lines
	bgLines := strings.Split(background, "\n")

	// Ensure we have enough background lines
	for len(bgLines) < screenHeight {
		bgLines = append(bgLines, "")
	}

	// Build the panel
	titleBar := floatingTitle.Render(f.Title)

	innerWidth := f.Width - 6 // Account for border and padding
	if innerWidth < 10 {
		innerWidth = 10
	}

	styledContent := lipgloss.NewStyle().
		Width(innerWidth).
		Render(content)

	panel := titleBar + "\n" + styledContent

	bordered := floatingBorder.Render(panel)

	// Calculate position
	panelLines := strings.Split(bordered, "\n")
	panelWidth := 0
	for _, line := range panelLines {
		w := lipgloss.Width(line)
		if w > panelWidth {
			panelWidth = w
		}
	}
	panelHeight := len(panelLines)

	leftPad := (screenWidth - panelWidth) / 2
	if leftPad < 0 {
		leftPad = 0
	}

	topPad := (screenHeight - panelHeight) / 2
	if topPad < 0 {
		topPad = 0
	}

	// Overlay panel on background using ANSI-aware slicing
	for i, panelLine := range panelLines {
		bgIdx := topPad + i
		if bgIdx >= 0 && bgIdx < len(bgLines) {
			panelVisibleWidth := lipgloss.Width(panelLine)
			rightStart := leftPad + panelVisibleWidth

			// Get left portion of background (before panel)
			leftPart := sliceAnsiString(bgLines[bgIdx], 0, leftPad)
			// Get right portion of background (after panel)
			rightPart := sliceAnsiString(bgLines[bgIdx], rightStart, screenWidth)

			// Combine: left background + reset + panel + reset + right background
			bgLines[bgIdx] = leftPart + "\x1b[0m" + panelLine + "\x1b[0m" + rightPart
		}
	}

	return strings.Join(bgLines[:screenHeight], "\n")
}

// sliceAnsiString extracts a substring by visible character positions, preserving ANSI codes.
func sliceAnsiString(s string, start, end int) string {
	var result strings.Builder
	visiblePos := 0
	inEscape := false
	escapeSeq := strings.Builder{}

	for _, r := range s {
		if r == '\x1b' {
			inEscape = true
			escapeSeq.Reset()
			escapeSeq.WriteRune(r)
			continue
		}

		if inEscape {
			escapeSeq.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
				// Include ANSI sequence if we're in the visible range
				if visiblePos >= start && visiblePos < end {
					result.WriteString(escapeSeq.String())
				}
			}
			continue
		}

		// Regular visible character
		if visiblePos >= start && visiblePos < end {
			result.WriteRune(r)
		}
		visiblePos++

		if visiblePos >= end {
			break
		}
	}

	// Pad with spaces if we didn't have enough characters
	for visiblePos < end && visiblePos >= start {
		result.WriteRune(' ')
		visiblePos++
	}

	return result.String()
}
