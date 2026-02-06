package input

// Action represents an editor action triggered by a key binding.
type Action int

const (
	ActionNone Action = iota

	// File operations
	ActionSave
	ActionOpen
	ActionOpenFolder
	ActionQuit
	ActionClose

	// Undo/Redo
	ActionUndo
	ActionRedo

	// Clipboard
	ActionCut
	ActionCopy
	ActionPaste

	// Line operations
	ActionDeleteLine
	ActionMoveLineUp
	ActionMoveLineDown
	ActionToggleComment

	// Selection
	ActionSelectAll

	// Movement (without selection)
	ActionMoveLeft
	ActionMoveRight
	ActionMoveUp
	ActionMoveDown
	ActionMoveWordLeft
	ActionMoveWordRight
	ActionMoveLineStart
	ActionMoveLineEnd
	ActionPageUp
	ActionPageDown

	// Movement (with selection)
	ActionSelectLeft
	ActionSelectRight
	ActionSelectUp
	ActionSelectDown
	ActionSelectWordLeft
	ActionSelectWordRight
	ActionSelectLineStart
	ActionSelectLineEnd

	// Text input
	ActionInsertNewline
	ActionInsertTab
	ActionBackspace
	ActionDelete

	// UI
	ActionEscape
	ActionToggleTreeView

	// Buffer management
	ActionNewBuffer
	ActionNextBuffer
	ActionPrevBuffer
	ActionCloseBuffer

	// Chord starters
	ActionChordCtrlK
)

// String returns the action name for debugging.
func (a Action) String() string {
	names := map[Action]string{
		ActionNone:           "None",
		ActionSave:           "Save",
		ActionOpen:           "Open",
		ActionOpenFolder:     "OpenFolder",
		ActionQuit:           "Quit",
		ActionClose:          "Close",
		ActionUndo:           "Undo",
		ActionRedo:           "Redo",
		ActionCut:            "Cut",
		ActionCopy:           "Copy",
		ActionPaste:          "Paste",
		ActionDeleteLine:     "DeleteLine",
		ActionMoveLineUp:     "MoveLineUp",
		ActionMoveLineDown:   "MoveLineDown",
		ActionToggleComment:  "ToggleComment",
		ActionSelectAll:      "SelectAll",
		ActionMoveLeft:       "MoveLeft",
		ActionMoveRight:      "MoveRight",
		ActionMoveUp:         "MoveUp",
		ActionMoveDown:       "MoveDown",
		ActionMoveWordLeft:   "MoveWordLeft",
		ActionMoveWordRight:  "MoveWordRight",
		ActionMoveLineStart:  "MoveLineStart",
		ActionMoveLineEnd:    "MoveLineEnd",
		ActionPageUp:         "PageUp",
		ActionPageDown:       "PageDown",
		ActionSelectLeft:     "SelectLeft",
		ActionSelectRight:    "SelectRight",
		ActionSelectUp:       "SelectUp",
		ActionSelectDown:     "SelectDown",
		ActionSelectWordLeft: "SelectWordLeft",
		ActionSelectWordRight: "SelectWordRight",
		ActionSelectLineStart: "SelectLineStart",
		ActionSelectLineEnd:  "SelectLineEnd",
		ActionInsertNewline:  "InsertNewline",
		ActionInsertTab:      "InsertTab",
		ActionBackspace:      "Backspace",
		ActionDelete:         "Delete",
		ActionEscape:          "Escape",
		ActionToggleTreeView:  "ToggleTreeView",
		ActionNewBuffer:       "NewBuffer",
		ActionNextBuffer:     "NextBuffer",
		ActionPrevBuffer:     "PrevBuffer",
		ActionCloseBuffer:    "CloseBuffer",
		ActionChordCtrlK:     "ChordCtrlK",
	}
	if name, ok := names[a]; ok {
		return name
	}
	return "Unknown"
}
