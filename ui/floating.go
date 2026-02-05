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

	// Pad background lines to full width
	for i := range bgLines {
		lineWidth := lipgloss.Width(bgLines[i])
		if lineWidth < screenWidth {
			bgLines[i] += strings.Repeat(" ", screenWidth-lineWidth)
		}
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

	// Overlay panel on background
	for i, panelLine := range panelLines {
		bgIdx := topPad + i
		if bgIdx >= 0 && bgIdx < len(bgLines) {
			bgRunes := []rune(bgLines[bgIdx])
			panelRunes := []rune(panelLine)

			// Ensure background line is long enough
			for len(bgRunes) < leftPad+len(panelRunes) {
				bgRunes = append(bgRunes, ' ')
			}

			// Replace portion with panel
			for j, r := range panelRunes {
				if leftPad+j < len(bgRunes) {
					bgRunes[leftPad+j] = r
				}
			}

			bgLines[bgIdx] = string(bgRunes)
		}
	}

	return strings.Join(bgLines[:screenHeight], "\n")
}
