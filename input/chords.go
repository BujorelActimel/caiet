package input

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const ChordTimeout = 1500 * time.Millisecond

// ChordTimeoutMsg is sent when a chord sequence times out.
type ChordTimeoutMsg struct {
	ChordID int
}

// ChordHandler manages chord sequences with timeout.
type ChordHandler struct {
	prefix    string
	chordID   int
	startTime time.Time
}

// NewChordHandler creates a new chord handler.
func NewChordHandler() *ChordHandler {
	return &ChordHandler{}
}

// StartChord begins a new chord sequence and returns a timeout command.
func (ch *ChordHandler) StartChord(prefix string) tea.Cmd {
	ch.chordID++
	ch.prefix = prefix
	ch.startTime = time.Now()

	id := ch.chordID
	return tea.Tick(ChordTimeout, func(t time.Time) tea.Msg {
		return ChordTimeoutMsg{ChordID: id}
	})
}

// IsActive returns true if a chord sequence is in progress.
func (ch *ChordHandler) IsActive() bool {
	return ch.prefix != ""
}

// Prefix returns the current chord prefix.
func (ch *ChordHandler) Prefix() string {
	return ch.prefix
}

// Clear cancels the current chord sequence.
func (ch *ChordHandler) Clear() {
	ch.prefix = ""
}

// HandleTimeout processes a chord timeout message.
// Returns true if the timeout was valid and the chord was cleared.
func (ch *ChordHandler) HandleTimeout(msg ChordTimeoutMsg) bool {
	if msg.ChordID == ch.chordID && ch.prefix != "" {
		ch.Clear()
		return true
	}
	return false
}
