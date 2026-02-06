package input

import (
	tea "github.com/charmbracelet/bubbletea"
)

// KeyBinding maps a key combination to an action.
type KeyBinding struct {
	KeyType   tea.KeyType
	KeyString string // For string-based matching (e.g., "ctrl+shift+k")
	Runes     string // For KeyRunes type
	Alt       bool
	Action    Action
}

// Keymap holds all key bindings and chord mappings.
type Keymap struct {
	bindings       []KeyBinding
	stringBindings map[string]Action                // string-based bindings (e.g., "ctrl+shift+k")
	chords         map[string]map[tea.KeyType]Action // chord prefix -> second key -> action
}

// NewDefaultKeymap creates a keymap with VS Code-style bindings.
func NewDefaultKeymap() *Keymap {
	km := &Keymap{
		bindings: []KeyBinding{
			// File operations
			{KeyType: tea.KeyCtrlS, Action: ActionSave},
			{KeyType: tea.KeyCtrlO, Action: ActionOpen},
			{KeyType: tea.KeyCtrlQ, Action: ActionQuit},
			{KeyType: tea.KeyCtrlN, Action: ActionNewBuffer},
			{KeyType: tea.KeyCtrlW, Action: ActionCloseBuffer},

			// Undo/Redo
			{KeyType: tea.KeyCtrlZ, Action: ActionUndo},
			{KeyType: tea.KeyCtrlY, Action: ActionRedo},

			// Clipboard
			{KeyType: tea.KeyCtrlX, Action: ActionCut},
			{KeyType: tea.KeyCtrlC, Action: ActionCopy},
			{KeyType: tea.KeyCtrlV, Action: ActionPaste},

			// Buffer switching (Alt+Left/Right)
			{KeyType: tea.KeyLeft, Alt: true, Action: ActionPrevBuffer},
			{KeyType: tea.KeyRight, Alt: true, Action: ActionNextBuffer},

			// Line operations
			{KeyType: tea.KeyUp, Alt: true, Action: ActionMoveLineUp},
			{KeyType: tea.KeyDown, Alt: true, Action: ActionMoveLineDown},
			// Ctrl+/ sends Ctrl+_ in terminals
			{KeyType: tea.KeyCtrlUnderscore, Action: ActionToggleComment},

			// Selection
			{KeyType: tea.KeyCtrlA, Action: ActionSelectAll},

			// Movement (without selection)
			{KeyType: tea.KeyLeft, Action: ActionMoveLeft},
			{KeyType: tea.KeyRight, Action: ActionMoveRight},
			{KeyType: tea.KeyUp, Action: ActionMoveUp},
			{KeyType: tea.KeyDown, Action: ActionMoveDown},
			{KeyType: tea.KeyCtrlLeft, Action: ActionMoveWordLeft},
			{KeyType: tea.KeyCtrlRight, Action: ActionMoveWordRight},
			{KeyType: tea.KeyHome, Action: ActionMoveLineStart},
			{KeyType: tea.KeyEnd, Action: ActionMoveLineEnd},
			{KeyType: tea.KeyPgUp, Action: ActionPageUp},
			{KeyType: tea.KeyPgDown, Action: ActionPageDown},

			// Movement (with selection)
			{KeyType: tea.KeyShiftLeft, Action: ActionSelectLeft},
			{KeyType: tea.KeyShiftRight, Action: ActionSelectRight},
			{KeyType: tea.KeyShiftUp, Action: ActionSelectUp},
			{KeyType: tea.KeyShiftDown, Action: ActionSelectDown},
			{KeyType: tea.KeyCtrlShiftLeft, Action: ActionSelectWordLeft},
			{KeyType: tea.KeyCtrlShiftRight, Action: ActionSelectWordRight},
			{KeyType: tea.KeyShiftHome, Action: ActionSelectLineStart},
			{KeyType: tea.KeyShiftEnd, Action: ActionSelectLineEnd},

			// Text input
			{KeyType: tea.KeyEnter, Action: ActionInsertNewline},
			{KeyType: tea.KeyTab, Action: ActionInsertTab},
			{KeyType: tea.KeyBackspace, Action: ActionBackspace},
			{KeyType: tea.KeyDelete, Action: ActionDelete},

			// UI
			{KeyType: tea.KeyEsc, Action: ActionEscape},
			{KeyType: tea.KeyCtrlB, Action: ActionToggleTreeView},

			// Chord starters
			{KeyType: tea.KeyCtrlK, Action: ActionChordCtrlK},
		},
		stringBindings: map[string]Action{
			// Redo alternatives (some terminals send these)
			"ctrl+shift+z": ActionRedo,
			"ctrl+Z":       ActionRedo,
			// Buffer switching (multiple options for terminal compatibility)
			"ctrl+tab":       ActionNextBuffer,
			"ctrl+shift+tab": ActionPrevBuffer,
		},
		chords: make(map[string]map[tea.KeyType]Action),
	}

	// Ctrl+K chords
	km.chords["ctrl+k"] = map[tea.KeyType]Action{
		tea.KeyCtrlO: ActionOpenFolder,
		tea.KeyCtrlK: ActionDeleteLine, // Ctrl+K, Ctrl+K to delete line
	}

	return km
}

// Lookup returns the action for a key message.
// Returns ActionNone if no binding matches.
func (km *Keymap) Lookup(msg tea.KeyMsg) Action {
	// First check string-based bindings for special key combos
	keyStr := msg.String()
	if action, ok := km.stringBindings[keyStr]; ok {
		return action
	}

	// Check for Alt modifier
	hasAlt := msg.Alt

	// Check exact KeyType matches
	for _, binding := range km.bindings {
		if binding.KeyType == msg.Type && binding.Alt == hasAlt {
			return binding.Action
		}
	}

	return ActionNone
}

// LookupChord returns the action for the second key in a chord sequence.
func (km *Keymap) LookupChord(chordPrefix string, msg tea.KeyMsg) Action {
	if chordMap, ok := km.chords[chordPrefix]; ok {
		if action, ok := chordMap[msg.Type]; ok {
			return action
		}
	}
	return ActionNone
}

// IsChordStarter returns true if the action starts a chord sequence.
func IsChordStarter(action Action) bool {
	return action == ActionChordCtrlK
}

// ChordPrefix returns the chord prefix string for a chord starter action.
func ChordPrefix(action Action) string {
	switch action {
	case ActionChordCtrlK:
		return "ctrl+k"
	default:
		return ""
	}
}
