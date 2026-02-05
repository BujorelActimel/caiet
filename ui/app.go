package ui

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/BujorelActimel/caiet/editor"
	tea "github.com/charmbracelet/bubbletea"
)

// Mode represents the current UI mode.
type Mode int

const (
	ModeEdit Mode = iota
	ModeFileDialog
)

// Model is the main bubbletea model for the editor.
type Model struct {
	Editor *editor.Editor

	width  int
	height int

	// statusHeight is reserved for the status bar
	statusHeight int

	// mode is the current UI mode
	mode Mode

	// fileDialog is the current file dialog (open/save)
	fileDialog *FileDialog

	// message shows temporary status messages
	message string

	// chordKey tracks if we're in a chord sequence (e.g., after Ctrl+K)
	chordKey string

	// isDragging tracks mouse drag for selection
	isDragging bool
}

// New creates a new UI model.
func New() Model {
	return Model{
		Editor:       editor.New(),
		statusHeight: 1,
		mode:         ModeEdit,
	}
}

// NewWithFile creates a new UI model with a file loaded.
func NewWithFile(path string) (Model, error) {
	m := New()
	err := m.Editor.OpenFile(path)
	if err != nil {
		return m, err
	}
	return m, nil
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.mode == ModeFileDialog {
			return m.handleFileDialogKey(msg)
		}
		return m.handleKey(msg)

	case tea.MouseMsg:
		if m.mode == ModeEdit {
			return m.handleMouse(msg)
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.Editor.SetSize(m.width, m.height-m.statusHeight)
		return m, nil
	}

	return m, nil
}

// handleKey processes keyboard input in edit mode.
func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Clear any previous message
	m.message = ""

	// Handle chord sequences
	if m.chordKey != "" {
		return m.handleChord(msg)
	}

	// Check for shift modifier
	shift := msg.Alt == false && containsShift(msg)

	switch msg.Type {
	case tea.KeyCtrlC:
		// Ctrl+C without selection = quit, with selection = copy (future)
		if !m.Editor.Cursor.HasSelection() {
			return m, tea.Quit
		}
		// TODO: copy to clipboard
		return m, nil

	case tea.KeyCtrlQ:
		return m, tea.Quit

	case tea.KeyCtrlS:
		return m.save()

	case tea.KeyCtrlO:
		return m.openFile()

	case tea.KeyCtrlZ:
		m.Editor.Undo()
		return m, nil

	case tea.KeyCtrlY:
		m.Editor.Redo()
		return m, nil

	case tea.KeyCtrlA:
		m.Editor.SelectAll()
		return m, nil

	case tea.KeyCtrlK:
		// Start chord sequence
		m.chordKey = "ctrl+k"
		m.message = "Ctrl+K ..."
		return m, nil

	case tea.KeyLeft:
		m.Editor.MoveCursorLeft(shift)
	case tea.KeyRight:
		m.Editor.MoveCursorRight(shift)
	case tea.KeyUp:
		m.Editor.MoveCursorUp(shift)
	case tea.KeyDown:
		m.Editor.MoveCursorDown(shift)

	case tea.KeyShiftLeft:
		m.Editor.MoveCursorLeft(true)
	case tea.KeyShiftRight:
		m.Editor.MoveCursorRight(true)
	case tea.KeyShiftUp:
		m.Editor.MoveCursorUp(true)
	case tea.KeyShiftDown:
		m.Editor.MoveCursorDown(true)

	case tea.KeyHome:
		m.Editor.MoveCursorToLineStart(shift)
	case tea.KeyEnd:
		m.Editor.MoveCursorToLineEnd(shift)
	case tea.KeyShiftHome:
		m.Editor.MoveCursorToLineStart(true)
	case tea.KeyShiftEnd:
		m.Editor.MoveCursorToLineEnd(true)

	case tea.KeyPgUp:
		m.Editor.PageUp()
	case tea.KeyPgDown:
		m.Editor.PageDown()

	case tea.KeyEnter:
		m.Editor.InsertNewline()
	case tea.KeyTab:
		m.Editor.InsertTab()
	case tea.KeyBackspace:
		m.Editor.Backspace()
	case tea.KeyDelete:
		m.Editor.Delete()

	case tea.KeyCtrlLeft:
		m.Editor.MoveCursorWordLeft(false)
	case tea.KeyCtrlRight:
		m.Editor.MoveCursorWordRight(false)
	case tea.KeyCtrlShiftLeft:
		m.Editor.MoveCursorWordLeft(true)
	case tea.KeyCtrlShiftRight:
		m.Editor.MoveCursorWordRight(true)

	case tea.KeyRunes:
		for _, r := range msg.Runes {
			m.Editor.InsertRune(r)
		}

	case tea.KeySpace:
		m.Editor.InsertRune(' ')

	case tea.KeyEsc:
		m.Editor.Cursor.ClearSelection()
		m.chordKey = ""
	}

	return m, nil
}

// containsShift checks if shift modifier is present.
func containsShift(msg tea.KeyMsg) bool {
	return msg.String() != "" && len(msg.String()) > 0 && msg.String()[0] >= 'A' && msg.String()[0] <= 'Z'
}

// handleChord processes the second key in a chord sequence.
func (m Model) handleChord(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	chord := m.chordKey
	m.chordKey = ""
	m.message = ""

	if chord == "ctrl+k" {
		switch msg.Type {
		case tea.KeyCtrlO:
			// Ctrl+K, Ctrl+O - Open folder
			return m.openFolder()
		case tea.KeyCtrlK:
			// Ctrl+K, Ctrl+K - could be used for something else
			return m, nil
		}
	}

	// Unknown chord - ignore
	return m, nil
}

// handleMouse processes mouse input.
func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	// Check if click is in editor area (not status bar)
	editorHeight := m.height - m.statusHeight
	if msg.Y >= editorHeight {
		return m, nil
	}

	gutterWidth := GutterWidth(m.Editor.Buffer.LineCount())

	switch msg.Action {
	case tea.MouseActionPress:
		if msg.Button == tea.MouseButtonLeft {
			m.isDragging = true
			// Start selection on click
			m.Editor.SetCursorFromScreen(msg.X, msg.Y, gutterWidth, true, false)
		}

	case tea.MouseActionRelease:
		m.isDragging = false

	case tea.MouseActionMotion:
		if m.isDragging {
			// Extend selection while dragging
			m.Editor.SetCursorFromScreen(msg.X, msg.Y, gutterWidth, false, true)
		}
	}

	return m, nil
}

// handleFileDialogKey processes keyboard input in file dialog mode.
func (m Model) handleFileDialogKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	done, path := m.fileDialog.Update(msg)

	if done {
		m.mode = ModeEdit

		if path != "" {
			switch m.fileDialog.mode {
			case FileDialogSave:
				return m.handleSaveComplete(path)
			case FileDialogOpen:
				return m.handleOpenComplete(path)
			case FileDialogOpenFolder:
				return m.handleFolderSelected(path)
			}
		}

		m.fileDialog = nil
	}

	return m, nil
}

// handleSaveComplete handles completion of save dialog.
func (m Model) handleSaveComplete(path string) (tea.Model, tea.Cmd) {
	err := m.Editor.SaveAs(path)
	if err != nil {
		m.message = "Error: " + err.Error()
	} else {
		m.message = "Saved: " + filepath.Base(path)
	}
	m.fileDialog = nil
	return m, nil
}

// handleOpenComplete handles completion of open dialog.
func (m Model) handleOpenComplete(path string) (tea.Model, tea.Cmd) {
	err := m.Editor.OpenFile(path)
	if err != nil {
		m.message = "Error: " + err.Error()
	} else {
		m.message = "Opened: " + filepath.Base(path)
	}
	m.fileDialog = nil
	return m, nil
}

// handleFolderSelected handles selection of a folder.
func (m Model) handleFolderSelected(path string) (tea.Model, tea.Cmd) {
	err := os.Chdir(path)
	if err != nil {
		m.message = "Error: " + err.Error()
	} else {
		m.message = "Folder: " + path
	}
	m.mode = ModeEdit
	m.fileDialog = nil
	return m, nil
}

// save attempts to save the file, prompting for filename if needed.
func (m Model) save() (tea.Model, tea.Cmd) {
	err := m.Editor.Save()
	if err != nil {
		if errors.Is(err, editor.ErrNoFilepath) {
			// No filepath - open save dialog
			m.mode = ModeFileDialog
			m.fileDialog = NewFileDialog(FileDialogSave, "")
			return m, nil
		}
		m.message = "Error: " + err.Error()
		return m, nil
	}

	m.message = "Saved"
	return m, nil
}

// openFile opens the file dialog for opening a file.
func (m Model) openFile() (tea.Model, tea.Cmd) {
	m.mode = ModeFileDialog
	m.fileDialog = NewFileDialog(FileDialogOpen, "")
	return m, nil
}

// openFolder opens the file dialog for opening a folder.
func (m Model) openFolder() (tea.Model, tea.Cmd) {
	m.mode = ModeFileDialog
	m.fileDialog = NewFileDialog(FileDialogOpenFolder, "")
	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	editorView := renderEditor(m.Editor, m.width, m.height-m.statusHeight)
	statusBar := renderStatusBar(m.Editor, m.width, m.message)

	background := editorView + "\n" + statusBar

	if m.mode == ModeFileDialog && m.fileDialog != nil {
		return m.fileDialog.RenderOverlay(background, m.width, m.height)
	}

	return background
}
