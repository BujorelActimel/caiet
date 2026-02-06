package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var asciiArt = `
	    ╭───────────────────╮
    	│ ┌───────────────┐ │
    	│ │ ───────────── │ │
    	│ │ ───────────── │ │
    	│ │ ─────────     │ │
    	│ │               │ │
    	│ │               │ │
    	│ └───────────────┘ │
    	╰───────────────────╯
`

var titleArt = `
  ██████╗ █████╗ ██╗███████╗████████╗
 ██╔════╝██╔══██╗██║██╔════╝╚══██╔══╝
 ██║     ███████║██║█████╗     ██║
 ██║     ██╔══██║██║██╔══╝     ██║
 ╚██████╗██║  ██║██║███████╗   ██║
  ╚═════╝╚═╝  ╚═╝╚═╝╚══════╝   ╚═╝
`

var welcomeHints = []struct {
	key  string
	desc string
}{
	{"Ctrl+N", "New buffer"},
	{"Ctrl+O", "Open file"},
	{"Ctrl+K Ctrl+O", "Open folder"},
	{"Alt+Right", "Next buffer"},
	{"Alt+Left", "Previous buffer"},
	{"Ctrl+W", "Close buffer"},
	{"Ctrl+Q", "Quit"},
}

// renderWelcome renders the welcome screen with ASCII art and hints.
func renderWelcome(width, height int) string {
	// Styles
	artStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("39"))

	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("212")).
		Bold(true)

	hintKeyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("229"))

	hintDescStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("250"))

	// Build the hints block with fixed-width keys
	maxKeyLen := 0
	for _, hint := range welcomeHints {
		if len(hint.key) > maxKeyLen {
			maxKeyLen = len(hint.key)
		}
	}

	var hintLines []string
	for _, hint := range welcomeHints {
		// Pad key to maxKeyLen for alignment
		paddedKey := hint.key + strings.Repeat(" ", maxKeyLen-len(hint.key))
		line := hintKeyStyle.Render(paddedKey) + "  " + hintDescStyle.Render(hint.desc)
		hintLines = append(hintLines, line)
	}

	// Build content block (not centered yet)
	var contentLines []string

	// Add ASCII art lines
	artLines := strings.Split(asciiArt, "\n")
	for _, line := range artLines {
		if line != "" {
			contentLines = append(contentLines, artStyle.Render(line))
		}
	}

	contentLines = append(contentLines, "")

	// Add title art
	titleLines := strings.Split(titleArt, "\n")
	for _, line := range titleLines {
		if line != "" {
			contentLines = append(contentLines, titleStyle.Render(line))
		}
	}

	contentLines = append(contentLines, "")
	contentLines = append(contentLines, "")

	// Add hint lines
	contentLines = append(contentLines, hintLines...)

	// Find max content width for block centering
	maxContentWidth := 0
	for _, line := range contentLines {
		w := lipgloss.Width(line)
		if w > maxContentWidth {
			maxContentWidth = w
		}
	}

	// Calculate left padding to center the block
	leftPad := (width - maxContentWidth) / 2
	if leftPad < 0 {
		leftPad = 0
	}
	padding := strings.Repeat(" ", leftPad)

	// Apply padding to all lines
	var paddedLines []string
	for _, line := range contentLines {
		paddedLines = append(paddedLines, padding+line)
	}

	// Calculate vertical padding
	contentHeight := len(paddedLines)
	topPadding := (height - contentHeight) / 2
	if topPadding < 0 {
		topPadding = 0
	}

	// Build final output
	var result strings.Builder

	// Top padding
	for i := 0; i < topPadding; i++ {
		result.WriteString("\n")
	}

	// Content
	result.WriteString(strings.Join(paddedLines, "\n"))

	// Bottom padding
	usedHeight := topPadding + contentHeight
	for i := usedHeight; i < height; i++ {
		result.WriteString("\n")
	}

	return result.String()
}
