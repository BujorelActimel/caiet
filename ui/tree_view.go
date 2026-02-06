package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/BujorelActimel/caiet/fs"
	"github.com/charmbracelet/lipgloss"
)

const (
	TreeDefaultWidth = 25
	TreeMinWidth     = 15
)

var (
	treeHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("252")).
			Background(lipgloss.Color("236")).
			Padding(0, 1)

	treeDirStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("75"))

	treeDirExpandedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("75"))

	treeFileStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	treeSelectedStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("24")).
				Foreground(lipgloss.Color("255"))

	treeBorderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))
)

// TreeView represents the file tree sidebar.
type TreeView struct {
	Tree     *fs.Tree
	Selected int
	Scroll   int
	Width    int
	Height   int
	Focused  bool
}

// NewTreeView creates a new tree view for the given root path.
func NewTreeView(rootPath string) (*TreeView, error) {
	tree, err := fs.NewTree(rootPath)
	if err != nil {
		return nil, err
	}

	return &TreeView{
		Tree:     tree,
		Selected: 0,
		Scroll:   0,
		Width:    TreeDefaultWidth,
		Focused:  false,
	}, nil
}

// SetSize updates the tree view dimensions.
func (tv *TreeView) SetSize(width, height int) {
	tv.Width = width
	tv.Height = height
}

// Entries returns the flattened visible entries.
func (tv *TreeView) Entries() []fs.FlattenedEntry {
	return tv.Tree.Flatten()
}

// SelectedEntry returns the currently selected entry, or nil if none.
func (tv *TreeView) SelectedEntry() *fs.FlattenedEntry {
	entries := tv.Entries()
	if tv.Selected < 0 || tv.Selected >= len(entries) {
		return nil
	}
	return &entries[tv.Selected]
}

// MoveUp moves the selection up.
func (tv *TreeView) MoveUp() {
	if tv.Selected > 0 {
		tv.Selected--
		tv.ensureVisible()
	}
}

// MoveDown moves the selection down.
func (tv *TreeView) MoveDown() {
	entries := tv.Entries()
	if tv.Selected < len(entries)-1 {
		tv.Selected++
		tv.ensureVisible()
	}
}

// ensureVisible adjusts scroll to keep selected item visible.
func (tv *TreeView) ensureVisible() {
	// Account for header line
	visibleHeight := tv.Height - 1
	if visibleHeight < 1 {
		visibleHeight = 1
	}

	if tv.Selected < tv.Scroll {
		tv.Scroll = tv.Selected
	} else if tv.Selected >= tv.Scroll+visibleHeight {
		tv.Scroll = tv.Selected - visibleHeight + 1
	}
}

// Expand expands the selected directory.
func (tv *TreeView) Expand() {
	entry := tv.SelectedEntry()
	if entry != nil && entry.Node.IsDir {
		tv.Tree.Expand(entry.Node)
	}
}

// Collapse collapses the selected directory, or moves to parent.
func (tv *TreeView) Collapse() {
	entry := tv.SelectedEntry()
	if entry == nil {
		return
	}

	if entry.Node.IsDir && entry.Node.Expanded {
		tv.Tree.Collapse(entry.Node)
	} else if entry.Node.Parent != nil {
		// Move selection to parent
		entries := tv.Entries()
		for i, e := range entries {
			if e.Node == entry.Node.Parent {
				tv.Selected = i
				tv.ensureVisible()
				break
			}
		}
	}
}

// Toggle toggles expand/collapse for directories.
func (tv *TreeView) Toggle() {
	entry := tv.SelectedEntry()
	if entry != nil && entry.Node.IsDir {
		tv.Tree.ToggleExpand(entry.Node)
	}
}

// SelectedPath returns the path of the selected entry.
func (tv *TreeView) SelectedPath() string {
	entry := tv.SelectedEntry()
	if entry != nil {
		return entry.Node.Path
	}
	return ""
}

// IsSelectedDir returns true if the selected entry is a directory.
func (tv *TreeView) IsSelectedDir() bool {
	entry := tv.SelectedEntry()
	return entry != nil && entry.Node.IsDir
}

// Refresh reloads the tree from disk.
func (tv *TreeView) Refresh() {
	tv.Tree.Refresh()
}

// SetRoot changes the tree root to a new path.
func (tv *TreeView) SetRoot(path string) error {
	tree, err := fs.NewTree(path)
	if err != nil {
		return err
	}
	tv.Tree = tree
	tv.Selected = 0
	tv.Scroll = 0
	return nil
}

// renderTreeView renders the tree view sidebar.
func renderTreeView(tv *TreeView, width, height int) string {
	if tv == nil || tv.Tree == nil {
		return renderEmptyTree(width, height)
	}

	var lines []string

	// Header
	headerText := tv.Tree.Root.Name
	if len(headerText) > width-2 {
		headerText = headerText[:width-5] + "..."
	}
	header := treeHeaderStyle.Width(width).Render(headerText)
	lines = append(lines, header)

	entries := tv.Entries()
	contentHeight := height - 1 // -1 for header

	// Calculate visible range
	startIdx := tv.Scroll
	endIdx := startIdx + contentHeight
	if endIdx > len(entries) {
		endIdx = len(entries)
	}

	// Render visible entries
	for i := startIdx; i < endIdx; i++ {
		entry := entries[i]
		line := renderTreeEntry(entry, width, i == tv.Selected, tv.Focused)
		lines = append(lines, line)
	}

	// Pad remaining lines
	for i := len(lines); i < height; i++ {
		lines = append(lines, strings.Repeat(" ", width))
	}

	return strings.Join(lines, "\n")
}

// renderTreeEntry renders a single tree entry.
func renderTreeEntry(entry fs.FlattenedEntry, width int, selected, focused bool) string {
	node := entry.Node

	// Build indent (2 spaces per level)
	indentWidth := entry.Level * 2
	indent := strings.Repeat(" ", indentWidth)

	// Build icon
	var icon string
	var iconWidth int
	if node.IsDir {
		if node.Expanded {
			icon = "📂"
		} else {
			icon = "📁"
		}
		iconWidth = 2 // emoji width
	} else {
		icon = " "
		iconWidth = 1
	}
	icon += " " // space after icon
	iconWidth++

	// Build name with truncation
	name := node.Name
	availableWidth := width - indentWidth - iconWidth
	if availableWidth < 3 {
		availableWidth = 3
	}
	nameRunes := []rune(name)
	if len(nameRunes) > availableWidth {
		name = string(nameRunes[:availableWidth-3]) + "..."
	}

	// Calculate content and padding
	content := indent + icon + name
	contentWidth := indentWidth + iconWidth + utf8.RuneCountInString(name)
	padding := ""
	if contentWidth < width {
		padding = strings.Repeat(" ", width-contentWidth)
	}

	// Apply selection style (covers full width)
	if selected {
		if focused {
			return treeSelectedStyle.Width(width).Render(content)
		}
		dimmedSelection := lipgloss.NewStyle().
			Background(lipgloss.Color("238")).
			Foreground(lipgloss.Color("252"))
		return dimmedSelection.Width(width).Render(content)
	}

	// Apply styling to name only
	var styledName string
	if node.IsDir {
		styledName = treeDirStyle.Render(name)
	} else {
		styledName = treeFileStyle.Render(name)
	}

	return indent + icon + styledName + padding
}

// renderEmptyTree renders a placeholder when no tree is loaded.
func renderEmptyTree(width, height int) string {
	var lines []string

	header := treeHeaderStyle.Width(width).Render("No folder open")
	lines = append(lines, header)

	msg := "  Open folder: Ctrl+K, Ctrl+O"
	if len(msg) > width {
		msg = msg[:width]
	}
	lines = append(lines, msg)

	for i := len(lines); i < height; i++ {
		lines = append(lines, strings.Repeat(" ", width))
	}

	return strings.Join(lines, "\n")
}

// renderTreeBorder renders the vertical border between tree and editor.
func renderTreeBorder(height int) string {
	border := treeBorderStyle.Render("│")
	lines := make([]string, height)
	for i := range lines {
		lines[i] = border
	}
	return strings.Join(lines, "\n")
}
