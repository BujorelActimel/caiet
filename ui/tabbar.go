package ui

import (
	"path/filepath"
	"strings"

	"github.com/BujorelActimel/caiet/editor"
	"github.com/charmbracelet/lipgloss"
)

var (
	tabStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("250")).
			Background(lipgloss.Color("238")).
			Padding(0, 1)

	activeTabStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("255")).
			Background(lipgloss.Color("236")).
			Padding(0, 1).
			Bold(true)

	tabDirtyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214"))

	tabBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("235"))

	tabSeparator = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Render("│")
)

// renderTabBar renders the VS Code-style tab bar.
func renderTabBar(buffers []*editor.Editor, activeBuffer int, width int) string {
	if len(buffers) == 0 {
		return ""
	}

	var tabs []string

	for i, ed := range buffers {
		name := ed.Filepath
		if name == "" {
			name = "untitled"
		} else {
			name = filepath.Base(name)
		}

		// Add dirty indicator
		if ed.Dirty {
			name = tabDirtyStyle.Render("● ") + name
		}

		// Apply style based on active state
		var tab string
		if i == activeBuffer {
			tab = activeTabStyle.Render(name)
		} else {
			tab = tabStyle.Render(name)
		}

		tabs = append(tabs, tab)
	}

	// Join tabs with separators
	content := strings.Join(tabs, tabSeparator)

	// Pad to full width
	contentWidth := lipgloss.Width(content)
	if contentWidth < width {
		padding := strings.Repeat(" ", width-contentWidth)
		content = content + tabBarStyle.Render(padding)
	}

	return tabBarStyle.Width(width).Render(content)
}
