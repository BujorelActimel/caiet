package ui

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/BujorelActimel/caiet/editor"
	"github.com/BujorelActimel/caiet/input"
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

	// keymap for key binding lookup
	keymap *input.Keymap

	// chordHandler manages chord sequences with timeout
	chordHandler *input.ChordHandler

	// isDragging tracks mouse drag for selection
	isDragging bool
}

// New creates a new UI model.
func New() Model {
	return Model{
		Editor:       editor.New(),
		statusHeight: 1,
		mode:         ModeEdit,
		keymap:       input.NewDefaultKeymap(),
		chordHandler: input.NewChordHandler(),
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

	case input.ChordTimeoutMsg:
		if m.chordHandler.HandleTimeout(msg) {
			m.message = ""
		}
		return m, nil
	}

	return m, nil
}

// handleKey processes keyboard input in edit mode.
func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Clear any previous message
	m.message = ""

	// Handle chord sequences
	if m.chordHandler.IsActive() {
		return m.handleChord(msg)
	}

	// Look up action from keymap
	action := m.keymap.Lookup(msg)

	// Handle special cases not in keymap
	if action == input.ActionNone {
		// Handle rune input
		if msg.Type == tea.KeyRunes {
			for _, r := range msg.Runes {
				m.Editor.InsertRune(r)
			}
			return m, nil
		}
		if msg.Type == tea.KeySpace {
			m.Editor.InsertRune(' ')
			return m, nil
		}
		return m, nil
	}

	return m.dispatchAction(action)
}

// handleChord processes the second key in a chord sequence.
func (m Model) handleChord(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	prefix := m.chordHandler.Prefix()
	m.chordHandler.Clear()
	m.message = ""

	action := m.keymap.LookupChord(prefix, msg)
	if action == input.ActionNone {
		return m, nil
	}

	return m.dispatchAction(action)
}

// dispatchAction routes an action to the appropriate editor method.
func (m Model) dispatchAction(action input.Action) (tea.Model, tea.Cmd) {
	switch action {
	// File operations
	case input.ActionSave:
		return m.save()
	case input.ActionOpen:
		return m.openFile()
	case input.ActionOpenFolder:
		return m.openFolder()
	case input.ActionQuit:
		return m, tea.Quit
	case input.ActionClose:
		return m, tea.Quit

	// Undo/Redo
	case input.ActionUndo:
		m.Editor.Undo()
	case input.ActionRedo:
		m.Editor.Redo()

	// Clipboard
	case input.ActionCut:
		m.Editor.Cut()
	case input.ActionCopy:
		m.Editor.Copy()
	case input.ActionPaste:
		m.Editor.Paste()

	// Line operations
	case input.ActionDeleteLine:
		m.Editor.DeleteLine()
	case input.ActionMoveLineUp:
		m.Editor.MoveLineUp()
	case input.ActionMoveLineDown:
		m.Editor.MoveLineDown()
	case input.ActionToggleComment:
		m.Editor.ToggleComment()

	// Selection
	case input.ActionSelectAll:
		m.Editor.SelectAll()

	// Movement (without selection)
	case input.ActionMoveLeft:
		m.Editor.MoveCursorLeft(false)
	case input.ActionMoveRight:
		m.Editor.MoveCursorRight(false)
	case input.ActionMoveUp:
		m.Editor.MoveCursorUp(false)
	case input.ActionMoveDown:
		m.Editor.MoveCursorDown(false)
	case input.ActionMoveWordLeft:
		m.Editor.MoveCursorWordLeft(false)
	case input.ActionMoveWordRight:
		m.Editor.MoveCursorWordRight(false)
	case input.ActionMoveLineStart:
		m.Editor.MoveCursorToLineStart(false)
	case input.ActionMoveLineEnd:
		m.Editor.MoveCursorToLineEnd(false)
	case input.ActionPageUp:
		m.Editor.PageUp()
	case input.ActionPageDown:
		m.Editor.PageDown()

	// Movement (with selection)
	case input.ActionSelectLeft:
		m.Editor.MoveCursorLeft(true)
	case input.ActionSelectRight:
		m.Editor.MoveCursorRight(true)
	case input.ActionSelectUp:
		m.Editor.MoveCursorUp(true)
	case input.ActionSelectDown:
		m.Editor.MoveCursorDown(true)
	case input.ActionSelectWordLeft:
		m.Editor.MoveCursorWordLeft(true)
	case input.ActionSelectWordRight:
		m.Editor.MoveCursorWordRight(true)
	case input.ActionSelectLineStart:
		m.Editor.MoveCursorToLineStart(true)
	case input.ActionSelectLineEnd:
		m.Editor.MoveCursorToLineEnd(true)

	// Text input
	case input.ActionInsertNewline:
		m.Editor.InsertNewline()
	case input.ActionInsertTab:
		m.Editor.InsertTab()
	case input.ActionBackspace:
		m.Editor.Backspace()
	case input.ActionDelete:
		m.Editor.Delete()

	// UI
	case input.ActionEscape:
		m.Editor.Cursor.ClearSelection()
		m.chordHandler.Clear()

	// Chord starters
	case input.ActionChordCtrlK:
		m.message = "Ctrl+K ..."
		return m, m.chordHandler.StartChord(input.ChordPrefix(action))
	}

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

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		m.Editor.Viewport.ScrollUp(3)
		return m, nil
	case tea.MouseButtonWheelDown:
		m.Editor.Viewport.ScrollDown(3, m.Editor.Buffer.LineCount())
		return m, nil
	}

	switch msg.Action {
	case tea.MouseActionPress:
		if msg.Button == tea.MouseButtonLeft {
			m.isDragging = true
			// Move cursor on click, selection starts on drag
			m.Editor.SetCursorFromScreen(msg.X, msg.Y, gutterWidth, false, false)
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
