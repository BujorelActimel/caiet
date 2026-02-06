package ui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// FileDialogMode determines the dialog behavior.
type FileDialogMode int

const (
	FileDialogOpen FileDialogMode = iota
	FileDialogSave
	FileDialogOpenFolder
)

var (
	fdDirStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("111")).
			Bold(true)

	fdFileStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	fdSelectedStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230"))

	fdPathStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")).
			Italic(true)

	fdLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	fdInputLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("212")).
				Bold(true)
)

// FileEntry represents a file or directory in the listing.
type FileEntry struct {
	Name  string
	IsDir bool
}

// FileDialog is a modal for opening/saving files with directory navigation.
type FileDialog struct {
	mode       FileDialogMode
	currentDir string
	entries    []FileEntry  // All entries in current directory
	filtered   []FileEntry  // Filtered entries based on search
	selected   int
	input      textinput.Model
	focusInput bool
	err        error

	width  int
	height int
}

// NewFileDialog creates a new file dialog.
func NewFileDialog(mode FileDialogMode, startDir string) *FileDialog {
	if startDir == "" {
		startDir, _ = os.Getwd()
	}

	ti := textinput.New()
	ti.CharLimit = 256
	ti.Width = 30

	if mode == FileDialogSave {
		ti.Placeholder = "filename.txt"
	} else {
		ti.Placeholder = "type to search..."
	}
	ti.Focus() // Focus before copying to struct

	fd := &FileDialog{
		mode:       mode,
		currentDir: startDir,
		input:      ti,
		focusInput: true, // Always start focused
		width:      50,
		height:     18,
	}

	fd.loadEntries()
	return fd
}

// loadEntries reads the current directory.
func (f *FileDialog) loadEntries() {
	f.entries = nil
	f.selected = 0

	files, err := os.ReadDir(f.currentDir)
	if err != nil {
		f.err = err
		return
	}

	// Add current directory selector for folder mode
	if f.mode == FileDialogOpenFolder {
		f.entries = append(f.entries, FileEntry{Name: ".", IsDir: true})
	}

	// Add parent directory
	if f.currentDir != "/" {
		f.entries = append(f.entries, FileEntry{Name: "..", IsDir: true})
	}

	// Separate dirs and files
	var dirs, regularFiles []FileEntry
	for _, file := range files {
		// Skip hidden files
		if strings.HasPrefix(file.Name(), ".") {
			continue
		}

		entry := FileEntry{
			Name:  file.Name(),
			IsDir: file.IsDir(),
		}

		if file.IsDir() {
			dirs = append(dirs, entry)
		} else if f.mode != FileDialogOpenFolder {
			// Only show files if not in folder mode
			regularFiles = append(regularFiles, entry)
		}
	}

	// Sort alphabetically
	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name)
	})
	sort.Slice(regularFiles, func(i, j int) bool {
		return strings.ToLower(regularFiles[i].Name) < strings.ToLower(regularFiles[j].Name)
	})

	f.entries = append(f.entries, dirs...)
	f.entries = append(f.entries, regularFiles...)
	f.applyFilter()
}

// applyFilter filters entries based on the current input text.
func (f *FileDialog) applyFilter() {
	query := strings.ToLower(f.input.Value())

	if query == "" {
		// No filter - show all entries
		f.filtered = f.entries
		return
	}

	f.filtered = nil
	for _, entry := range f.entries {
		// Always include parent directory navigation
		if entry.Name == ".." || entry.Name == "." {
			f.filtered = append(f.filtered, entry)
			continue
		}

		if fuzzyMatch(strings.ToLower(entry.Name), query) {
			f.filtered = append(f.filtered, entry)
		}
	}

	// Reset selection if out of bounds
	if f.selected >= len(f.filtered) {
		f.selected = 0
	}
}

// fuzzyMatch checks if the pattern characters appear in order in the string.
func fuzzyMatch(s, pattern string) bool {
	if pattern == "" {
		return true
	}

	pIdx := 0
	for _, r := range s {
		if pIdx < len(pattern) && r == rune(pattern[pIdx]) {
			pIdx++
		}
	}
	return pIdx == len(pattern)
}

// Title returns the dialog title based on mode.
func (f *FileDialog) Title() string {
	switch f.mode {
	case FileDialogSave:
		return "Save As"
	case FileDialogOpenFolder:
		return "Open Folder"
	default:
		return "Open File"
	}
}

// Update handles input for the file dialog.
// Returns (done, selectedPath) - empty path means cancelled.
func (f *FileDialog) Update(msg tea.KeyMsg) (bool, string) {
	switch msg.Type {
	case tea.KeyEsc:
		return true, "" // Cancelled

	case tea.KeyTab:
		if f.mode == FileDialogSave {
			f.focusInput = !f.focusInput
			if f.focusInput {
				f.input.Focus()
			} else {
				f.input.Blur()
			}
		}
		return false, ""

	case tea.KeyEnter:
		return f.handleEnter()

	case tea.KeyUp:
		if f.selected > 0 {
			f.selected--
		}
		return false, ""

	case tea.KeyDown:
		if f.selected < len(f.filtered)-1 {
			f.selected++
		}
		return false, ""

	case tea.KeyBackspace:
		if f.mode == FileDialogOpen || f.mode == FileDialogOpenFolder {
			if f.input.Value() == "" {
				// No filter text - go up a directory
				f.currentDir = filepath.Dir(f.currentDir)
				f.loadEntries()
			} else {
				// Remove character from filter
				var cmd tea.Cmd
				f.input, cmd = f.input.Update(msg)
				_ = cmd
				f.applyFilter()
			}
		} else if f.focusInput {
			var cmd tea.Cmd
			f.input, cmd = f.input.Update(msg)
			_ = cmd
		}
		return false, ""

	case tea.KeyRunes, tea.KeySpace:
		// Handle text input for filtering
		if f.mode == FileDialogOpen || f.mode == FileDialogOpenFolder {
			var cmd tea.Cmd
			f.input, cmd = f.input.Update(msg)
			_ = cmd
			f.applyFilter()
			return false, ""
		} else if f.focusInput {
			var cmd tea.Cmd
			f.input, cmd = f.input.Update(msg)
			_ = cmd
		}
		return false, ""
	}

	return false, ""
}

// handleEnter processes the Enter key based on mode and focus.
func (f *FileDialog) handleEnter() (bool, string) {
	if f.mode == FileDialogSave && f.focusInput {
		// Save mode with input focused - save with typed name
		filename := f.input.Value()
		if filename == "" {
			return false, ""
		}
		return true, filepath.Join(f.currentDir, filename)
	}

	if f.mode == FileDialogOpenFolder {
		if f.selected < len(f.filtered) {
			entry := f.filtered[f.selected]
			if entry.IsDir {
				if entry.Name == "." {
					// Select current directory
					return true, f.currentDir
				}
				if entry.Name == ".." {
					f.currentDir = filepath.Dir(f.currentDir)
					f.input.SetValue("") // Clear filter on directory change
					f.loadEntries()
					return false, ""
				}
				// Enter the directory
				f.currentDir = filepath.Join(f.currentDir, entry.Name)
				f.input.SetValue("") // Clear filter on directory change
				f.loadEntries()
				return false, ""
			}
		}
		return false, ""
	}

	// Open/Save mode - handle selected entry
	if f.selected >= len(f.filtered) {
		return false, ""
	}

	entry := f.filtered[f.selected]
	if entry.IsDir {
		// Enter directory
		if entry.Name == ".." {
			f.currentDir = filepath.Dir(f.currentDir)
		} else {
			f.currentDir = filepath.Join(f.currentDir, entry.Name)
		}
		f.input.SetValue("") // Clear filter on directory change
		f.loadEntries()
		return false, ""
	}

	// Selected a file
	if f.mode == FileDialogOpen {
		return true, filepath.Join(f.currentDir, entry.Name)
	}

	// Save mode - use filename
	f.input.SetValue(entry.Name)
	f.focusInput = true
	f.input.Focus()
	return false, ""
}

// View renders the file dialog content.
func (f *FileDialog) View() string {
	var b strings.Builder

	// Search input for Open mode
	if f.mode == FileDialogOpen || f.mode == FileDialogOpenFolder {
		b.WriteString(fdInputLabelStyle.Render("> "))
		b.WriteString(f.input.View())
		b.WriteString("\n")
	}

	// Current path
	path := f.currentDir
	if len(path) > f.width-10 {
		path = "..." + path[len(path)-f.width+13:]
	}
	b.WriteString(fdPathStyle.Render(path))
	b.WriteString("\n\n")

	// File listing
	listHeight := f.height - 10 // Account for search input and path
	if f.mode == FileDialogSave {
		listHeight -= 2 // Room for filename input
	}

	startIdx := 0
	if f.selected >= listHeight {
		startIdx = f.selected - listHeight + 1
	}

	endIdx := startIdx + listHeight
	if endIdx > len(f.filtered) {
		endIdx = len(f.filtered)
	}

	for i := startIdx; i < endIdx; i++ {
		entry := f.filtered[i]
		name := entry.Name

		if entry.IsDir {
			name = name + "/"
		}

		// Truncate if too long
		maxNameLen := f.width - 8
		if len(name) > maxNameLen {
			name = name[:maxNameLen-3] + "..."
		}

		var line string
		if entry.IsDir {
			line = fdDirStyle.Render(name)
		} else {
			line = fdFileStyle.Render(name)
		}

		if i == f.selected {
			line = fdSelectedStyle.Render(name)
		}

		b.WriteString("  " + line + "\n")
	}

	// Pad remaining lines
	for i := endIdx - startIdx; i < listHeight; i++ {
		b.WriteString("\n")
	}

	// Input field for save mode
	if f.mode == FileDialogSave {
		b.WriteString("\n")
		inputLabel := fdInputLabelStyle.Render("Filename: ")
		b.WriteString(inputLabel)
		b.WriteString(f.input.View())
		b.WriteString("\n")
	}

	b.WriteString("\n")

	// Help text
	var help string
	switch f.mode {
	case FileDialogSave:
		help = "Tab: switch • Enter: confirm • Esc: cancel"
	case FileDialogOpenFolder:
		help = "Type to filter • Enter: open • Esc: cancel"
	default:
		help = "Type to filter • Enter: open • Esc: cancel"
	}
	b.WriteString(fdLabelStyle.Render(help))

	return b.String()
}

// Render renders the dialog as a floating panel.
func (f *FileDialog) Render(screenWidth, screenHeight int) string {
	panel := NewFloatingPanel(f.Title(), f.width, f.height)
	return panel.Render(f.View(), screenWidth, screenHeight)
}

// RenderOverlay renders the dialog overlaid on background content.
func (f *FileDialog) RenderOverlay(background string, screenWidth, screenHeight int) string {
	panel := NewFloatingPanel(f.Title(), f.width, f.height)
	return panel.OverlayOn(f.View(), background, screenWidth, screenHeight)
}
