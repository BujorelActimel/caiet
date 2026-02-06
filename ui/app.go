package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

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
	// Multiple buffer support
	buffers      []*editor.Editor
	activeBuffer int

	width  int
	height int

	// statusHeight is reserved for the status bar
	statusHeight int

	// mode is the current UI mode
	mode Mode

	// fileDialog is the current file dialog (open/save)
	fileDialog *FileDialog

	// treeView is the file tree sidebar
	treeView *TreeView

	// treeOpen controls whether the tree view is visible
	treeOpen bool

	// treeFocused indicates if tree has keyboard focus
	treeFocused bool

	// message shows temporary status messages
	message string

	// keymap for key binding lookup
	keymap *input.Keymap

	// chordHandler manages chord sequences with timeout
	chordHandler *input.ChordHandler

	// isDragging tracks mouse drag for selection
	isDragging bool
}

// New creates a new UI model with no buffers (shows welcome screen).
func New() Model {
	return Model{
		buffers:      nil,
		activeBuffer: -1,
		statusHeight: 1,
		mode:         ModeEdit,
		keymap:       input.NewDefaultKeymap(),
		chordHandler: input.NewChordHandler(),
	}
}

// NewWithFile creates a new UI model with a file loaded.
func NewWithFile(path string) (Model, error) {
	m := New()
	ed := editor.New()
	err := ed.OpenFile(path)
	if err != nil {
		return m, err
	}
	m.buffers = append(m.buffers, ed)
	m.activeBuffer = 0
	return m, nil
}

// Editor returns the currently active editor, or nil if no buffers.
func (m *Model) Editor() *editor.Editor {
	if m.activeBuffer < 0 || m.activeBuffer >= len(m.buffers) {
		return nil
	}
	return m.buffers[m.activeBuffer]
}

// HasBuffers returns true if there are open buffers.
func (m *Model) HasBuffers() bool {
	return len(m.buffers) > 0
}

// treeWidth returns the width of the tree view sidebar.
func (m *Model) treeWidth() int {
	if !m.treeOpen || m.treeView == nil {
		return 0
	}
	return TreeDefaultWidth
}

// editorWidth returns the available width for the editor.
func (m *Model) editorWidth() int {
	treeW := m.treeWidth()
	if treeW > 0 {
		return m.width - treeW - 1 // -1 for border
	}
	return m.width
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
		// Update size for all buffers (account for tab bar + status bar)
		editorHeight := m.height - m.statusHeight - 1 // -1 for tab bar
		editorWidth := m.editorWidth()
		for _, ed := range m.buffers {
			ed.SetSize(editorWidth, editorHeight)
		}
		// Update tree view size
		if m.treeView != nil {
			m.treeView.SetSize(m.treeWidth(), m.height)
		}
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

	// Toggle tree view (works regardless of focus)
	if action == input.ActionToggleTreeView {
		return m.toggleTreeView()
	}

	// If tree is focused, handle tree-specific keys
	if m.treeFocused && m.treeOpen && m.treeView != nil {
		return m.handleTreeKey(msg, action)
	}

	// If no buffers, only allow certain actions
	if !m.HasBuffers() {
		switch action {
		case input.ActionQuit:
			return m, tea.Quit
		case input.ActionNewBuffer:
			return m.newBuffer()
		case input.ActionOpen:
			return m.openFile()
		case input.ActionOpenFolder:
			return m.openFolder()
		case input.ActionChordCtrlK:
			m.message = "Ctrl+K ..."
			return m, m.chordHandler.StartChord(input.ChordPrefix(action))
		}
		return m, nil
	}

	// Handle special cases not in keymap
	if action == input.ActionNone {
		// Handle rune input
		if msg.Type == tea.KeyRunes {
			for _, r := range msg.Runes {
				m.Editor().InsertRune(r)
			}
			return m, nil
		}
		if msg.Type == tea.KeySpace {
			m.Editor().InsertRune(' ')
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
	ed := m.Editor()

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

	// Buffer management
	case input.ActionNewBuffer:
		return m.newBuffer()
	case input.ActionCloseBuffer:
		return m.closeBuffer()
	case input.ActionNextBuffer:
		return m.nextBuffer()
	case input.ActionPrevBuffer:
		return m.prevBuffer()

	// Undo/Redo
	case input.ActionUndo:
		if ed != nil {
			ed.Undo()
		}
	case input.ActionRedo:
		if ed != nil {
			ed.Redo()
		}

	// Clipboard
	case input.ActionCut:
		if ed != nil {
			ed.Cut()
		}
	case input.ActionCopy:
		if ed != nil {
			ed.Copy()
		}
	case input.ActionPaste:
		if ed != nil {
			ed.Paste()
		}

	// Line operations
	case input.ActionDeleteLine:
		if ed != nil {
			ed.DeleteLine()
		}
	case input.ActionMoveLineUp:
		if ed != nil {
			ed.MoveLineUp()
		}
	case input.ActionMoveLineDown:
		if ed != nil {
			ed.MoveLineDown()
		}
	case input.ActionToggleComment:
		if ed != nil {
			ed.ToggleComment()
		}

	// Selection
	case input.ActionSelectAll:
		if ed != nil {
			ed.SelectAll()
		}

	// Movement (without selection)
	case input.ActionMoveLeft:
		if ed != nil {
			ed.MoveCursorLeft(false)
		}
	case input.ActionMoveRight:
		if ed != nil {
			ed.MoveCursorRight(false)
		}
	case input.ActionMoveUp:
		if ed != nil {
			ed.MoveCursorUp(false)
		}
	case input.ActionMoveDown:
		if ed != nil {
			ed.MoveCursorDown(false)
		}
	case input.ActionMoveWordLeft:
		if ed != nil {
			ed.MoveCursorWordLeft(false)
		}
	case input.ActionMoveWordRight:
		if ed != nil {
			ed.MoveCursorWordRight(false)
		}
	case input.ActionMoveLineStart:
		if ed != nil {
			ed.MoveCursorToLineStart(false)
		}
	case input.ActionMoveLineEnd:
		if ed != nil {
			ed.MoveCursorToLineEnd(false)
		}
	case input.ActionPageUp:
		if ed != nil {
			ed.PageUp()
		}
	case input.ActionPageDown:
		if ed != nil {
			ed.PageDown()
		}

	// Movement (with selection)
	case input.ActionSelectLeft:
		if ed != nil {
			ed.MoveCursorLeft(true)
		}
	case input.ActionSelectRight:
		if ed != nil {
			ed.MoveCursorRight(true)
		}
	case input.ActionSelectUp:
		if ed != nil {
			ed.MoveCursorUp(true)
		}
	case input.ActionSelectDown:
		if ed != nil {
			ed.MoveCursorDown(true)
		}
	case input.ActionSelectWordLeft:
		if ed != nil {
			ed.MoveCursorWordLeft(true)
		}
	case input.ActionSelectWordRight:
		if ed != nil {
			ed.MoveCursorWordRight(true)
		}
	case input.ActionSelectLineStart:
		if ed != nil {
			ed.MoveCursorToLineStart(true)
		}
	case input.ActionSelectLineEnd:
		if ed != nil {
			ed.MoveCursorToLineEnd(true)
		}

	// Text input
	case input.ActionInsertNewline:
		if ed != nil {
			ed.InsertNewline()
		}
	case input.ActionInsertTab:
		if ed != nil {
			ed.InsertTab()
		}
	case input.ActionBackspace:
		if ed != nil {
			ed.Backspace()
		}
	case input.ActionDelete:
		if ed != nil {
			ed.Delete()
		}

	// UI
	case input.ActionEscape:
		if ed != nil {
			ed.Cursor.ClearSelection()
		}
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
	ed := m.Editor()

	// Tab bar is at Y=0
	if msg.Y == 0 {
		// Handle tab bar clicks
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			return m.handleTabBarClick(msg.X)
		}
		return m, nil
	}

	// Check if click is in tree view area
	treeW := m.treeWidth()
	if treeW > 0 && msg.X < treeW {
		return m.handleTreeMouse(msg)
	}

	if ed == nil {
		return m, nil
	}

	// Check if click is in editor area (between tab bar and status bar)
	editorHeight := m.height - m.statusHeight - 1 // -1 for tab bar
	if msg.Y > editorHeight {
		return m, nil
	}

	// Adjust Y for tab bar offset
	adjustedY := msg.Y - 1

	// Adjust X for tree view
	adjustedX := msg.X - treeW
	if treeW > 0 {
		adjustedX-- // Account for border
	}

	gutterWidth := GutterWidth(ed.Buffer.LineCount())

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		ed.Viewport.ScrollUp(3)
		return m, nil
	case tea.MouseButtonWheelDown:
		ed.Viewport.ScrollDown(3, ed.Buffer.LineCount())
		return m, nil
	}

	switch msg.Action {
	case tea.MouseActionPress:
		if msg.Button == tea.MouseButtonLeft {
			m.isDragging = true
			// Move focus to editor
			m.treeFocused = false
			if m.treeView != nil {
				m.treeView.Focused = false
			}
			// Move cursor on click, selection starts on drag
			ed.SetCursorFromScreen(adjustedX, adjustedY, gutterWidth, false, false)
		}

	case tea.MouseActionRelease:
		m.isDragging = false

	case tea.MouseActionMotion:
		if m.isDragging {
			// Extend selection while dragging
			ed.SetCursorFromScreen(adjustedX, adjustedY, gutterWidth, false, true)
		}
	}

	return m, nil
}

// handleTreeMouse handles mouse input in the tree view.
func (m Model) handleTreeMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.treeView == nil {
		return m, nil
	}

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if m.treeView.Scroll > 0 {
			m.treeView.Scroll--
		}
		return m, nil
	case tea.MouseButtonWheelDown:
		entries := m.treeView.Entries()
		maxScroll := len(entries) - (m.height - 1)
		if maxScroll < 0 {
			maxScroll = 0
		}
		if m.treeView.Scroll < maxScroll {
			m.treeView.Scroll++
		}
		return m, nil
	}

	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
		// Focus tree
		m.treeFocused = true
		m.treeView.Focused = true

		// Calculate which entry was clicked (Y=0 is header, skip it)
		if msg.Y == 0 {
			return m, nil
		}
		clickedIdx := m.treeView.Scroll + msg.Y - 1
		entries := m.treeView.Entries()
		if clickedIdx >= 0 && clickedIdx < len(entries) {
			m.treeView.Selected = clickedIdx
			// Open file or toggle directory (like Enter)
			return m.handleTreeEnter()
		}
	}

	return m, nil
}

// toggleTreeView toggles the tree view sidebar visibility.
func (m Model) toggleTreeView() (tea.Model, tea.Cmd) {
	m.treeOpen = !m.treeOpen

	// If opening and no tree exists, try to create one from current directory
	if m.treeOpen && m.treeView == nil {
		cwd, err := os.Getwd()
		if err == nil {
			tv, err := NewTreeView(cwd)
			if err == nil {
				m.treeView = tv
			}
		}
	}

	// Auto-focus tree when opening, unfocus when closing
	if m.treeOpen && m.treeView != nil {
		m.treeFocused = true
		m.treeView.Focused = true
	} else {
		m.treeFocused = false
		if m.treeView != nil {
			m.treeView.Focused = false
		}
	}

	// Resize editor to account for tree
	editorHeight := m.height - m.statusHeight - 1
	editorWidth := m.editorWidth()
	for _, ed := range m.buffers {
		ed.SetSize(editorWidth, editorHeight)
	}

	// Update tree size
	if m.treeView != nil {
		m.treeView.SetSize(m.treeWidth(), m.height)
	}

	return m, nil
}

// handleTreeKey handles keyboard input when tree view is focused.
func (m Model) handleTreeKey(msg tea.KeyMsg, action input.Action) (tea.Model, tea.Cmd) {
	switch action {
	case input.ActionMoveUp:
		m.treeView.MoveUp()
	case input.ActionMoveDown:
		m.treeView.MoveDown()
	case input.ActionMoveRight:
		m.treeView.Expand()
	case input.ActionMoveLeft:
		m.treeView.Collapse()
	case input.ActionEscape:
		// Move focus back to editor
		m.treeFocused = false
		m.treeView.Focused = false
	case input.ActionInsertNewline:
		// Enter: open file or toggle directory
		return m.handleTreeEnter()
	default:
		// Pass other actions to normal dispatch
		return m.dispatchAction(action)
	}
	return m, nil
}

// handleTreeEnter handles Enter key in tree view.
func (m Model) handleTreeEnter() (tea.Model, tea.Cmd) {
	if m.treeView == nil {
		return m, nil
	}

	if m.treeView.IsSelectedDir() {
		m.treeView.Toggle()
	} else {
		// Open the file
		path := m.treeView.SelectedPath()
		if path != "" {
			return m.openFileFromPath(path)
		}
	}
	return m, nil
}

// openFileFromPath opens a file by path.
func (m Model) openFileFromPath(path string) (tea.Model, tea.Cmd) {
	// Check if file is already open
	for i, ed := range m.buffers {
		if ed.Filepath == path {
			m.activeBuffer = i
			m.treeFocused = false
			if m.treeView != nil {
				m.treeView.Focused = false
			}
			return m, nil
		}
	}

	// Open new buffer
	ed := editor.New()
	err := ed.OpenFile(path)
	if err != nil {
		m.message = "Error: " + err.Error()
		return m, nil
	}

	editorHeight := m.height - m.statusHeight - 1
	ed.SetSize(m.editorWidth(), editorHeight)

	m.buffers = append(m.buffers, ed)
	m.activeBuffer = len(m.buffers) - 1
	m.message = "Opened: " + filepath.Base(path)

	// Move focus to editor
	m.treeFocused = false
	if m.treeView != nil {
		m.treeView.Focused = false
	}

	return m, nil
}

// handleTabBarClick handles clicks on the tab bar to switch buffers.
func (m Model) handleTabBarClick(x int) (tea.Model, tea.Cmd) {
	// Calculate which tab was clicked based on x position
	// This is approximate - we measure tab widths
	currentX := 0
	for i, ed := range m.buffers {
		name := ed.Filepath
		if name == "" {
			name = "untitled"
		} else {
			name = filepath.Base(name)
		}

		// Account for dirty indicator and padding
		tabWidth := len(name) + 2 // +2 for padding
		if ed.Dirty {
			tabWidth += 2 // "● " prefix
		}
		tabWidth += 1 // separator

		if x >= currentX && x < currentX+tabWidth {
			m.activeBuffer = i
			return m, nil
		}
		currentX += tabWidth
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
	ed := m.Editor()
	if ed == nil {
		m.fileDialog = nil
		return m, nil
	}

	err := ed.SaveAs(path)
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
	// Create a new buffer for the opened file
	ed := editor.New()
	err := ed.OpenFile(path)
	if err != nil {
		m.message = "Error: " + err.Error()
		m.fileDialog = nil
		return m, nil
	}

	// Set size for the new editor (account for tab bar)
	editorHeight := m.height - m.statusHeight - 1 // -1 for tab bar
	ed.SetSize(m.width, editorHeight)

	// Add to buffers and switch to it
	m.buffers = append(m.buffers, ed)
	m.activeBuffer = len(m.buffers) - 1
	m.message = "Opened: " + filepath.Base(path)
	m.fileDialog = nil
	return m, nil
}

// handleFolderSelected handles selection of a folder.
func (m Model) handleFolderSelected(path string) (tea.Model, tea.Cmd) {
	err := os.Chdir(path)
	if err != nil {
		m.message = "Error: " + err.Error()
		m.mode = ModeEdit
		m.fileDialog = nil
		return m, nil
	}

	// Initialize or update tree view
	tv, err := NewTreeView(path)
	if err != nil {
		m.message = "Folder opened, tree error: " + err.Error()
	} else {
		m.treeView = tv
		m.treeOpen = true
		m.treeView.SetSize(m.treeWidth(), m.height)
		m.message = "Opened: " + filepath.Base(path)

		// Resize editors for tree
		editorHeight := m.height - m.statusHeight - 1
		editorWidth := m.editorWidth()
		for _, ed := range m.buffers {
			ed.SetSize(editorWidth, editorHeight)
		}
	}

	m.mode = ModeEdit
	m.fileDialog = nil
	return m, nil
}

// save attempts to save the file, prompting for filename if needed.
func (m Model) save() (tea.Model, tea.Cmd) {
	ed := m.Editor()
	if ed == nil {
		return m, nil
	}

	err := ed.Save()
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

// newBuffer creates a new empty buffer.
func (m Model) newBuffer() (tea.Model, tea.Cmd) {
	ed := editor.New()
	editorHeight := m.height - m.statusHeight - 1 // -1 for tab bar
	ed.SetSize(m.width, editorHeight)
	m.buffers = append(m.buffers, ed)
	m.activeBuffer = len(m.buffers) - 1
	m.message = "New buffer"
	return m, nil
}

// closeBuffer closes the current buffer.
func (m Model) closeBuffer() (tea.Model, tea.Cmd) {
	if !m.HasBuffers() {
		return m, tea.Quit
	}

	// Remove current buffer
	m.buffers = append(m.buffers[:m.activeBuffer], m.buffers[m.activeBuffer+1:]...)

	// Adjust active buffer index
	if len(m.buffers) == 0 {
		m.activeBuffer = -1
		m.message = ""
	} else if m.activeBuffer >= len(m.buffers) {
		m.activeBuffer = len(m.buffers) - 1
	}

	return m, nil
}

// nextBuffer switches to the next buffer.
func (m Model) nextBuffer() (tea.Model, tea.Cmd) {
	if len(m.buffers) <= 1 {
		return m, nil
	}
	m.activeBuffer = (m.activeBuffer + 1) % len(m.buffers)
	return m, nil
}

// prevBuffer switches to the previous buffer.
func (m Model) prevBuffer() (tea.Model, tea.Cmd) {
	if len(m.buffers) <= 1 {
		return m, nil
	}
	m.activeBuffer = (m.activeBuffer - 1 + len(m.buffers)) % len(m.buffers)
	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	var background string

	if !m.HasBuffers() {
		// Show welcome screen (with tree if open)
		if m.treeOpen && m.treeView != nil {
			treeW := m.treeWidth()
			welcomeW := m.width - treeW - 1
			treeContent := renderTreeView(m.treeView, treeW, m.height)
			welcomeContent := renderWelcome(welcomeW, m.height)
			background = combineHorizontal(treeContent, renderTreeBorder(m.height), welcomeContent, m.height)
		} else {
			background = renderWelcome(m.width, m.height)
		}
	} else {
		ed := m.Editor()
		// Tab bar takes 1 line, status bar takes 1 line
		editorHeight := m.height - m.statusHeight - 1 // -1 for tab bar

		if m.treeOpen && m.treeView != nil {
			treeW := m.treeWidth()
			editorW := m.editorWidth()

			// Render tree (full height, no tab bar)
			treeContent := renderTreeView(m.treeView, treeW, m.height)

			// Render editor side (tab bar + editor + status)
			tabBar := renderTabBar(m.buffers, m.activeBuffer, editorW)
			editorView := renderEditor(ed, editorW, editorHeight)
			statusBar := renderStatusBar(ed, editorW, m.message, m.activeBuffer+1, len(m.buffers))
			editorSide := tabBar + "\n" + editorView + "\n" + statusBar

			// Combine tree | border | editor
			background = combineHorizontal(treeContent, renderTreeBorder(m.height), editorSide, m.height)
		} else {
			tabBar := renderTabBar(m.buffers, m.activeBuffer, m.width)
			editorView := renderEditor(ed, m.width, editorHeight)
			statusBar := renderStatusBar(ed, m.width, m.message, m.activeBuffer+1, len(m.buffers))
			background = tabBar + "\n" + editorView + "\n" + statusBar
		}
	}

	if m.mode == ModeFileDialog && m.fileDialog != nil {
		return m.fileDialog.RenderOverlay(background, m.width, m.height)
	}

	return background
}

// combineHorizontal combines multiple vertical sections side by side.
func combineHorizontal(sections ...interface{}) string {
	// Filter out strings and get height from last int argument
	var parts []string
	var height int
	for _, s := range sections {
		switch v := s.(type) {
		case string:
			parts = append(parts, v)
		case int:
			height = v
		}
	}

	if len(parts) == 0 {
		return ""
	}

	// Split each part into lines
	allLines := make([][]string, len(parts))
	for i, part := range parts {
		allLines[i] = strings.Split(part, "\n")
	}

	// Combine line by line
	var result []string
	for row := 0; row < height; row++ {
		var line strings.Builder
		for _, lines := range allLines {
			if row < len(lines) {
				line.WriteString(lines[row])
			}
		}
		result = append(result, line.String())
	}

	return strings.Join(result, "\n")
}
