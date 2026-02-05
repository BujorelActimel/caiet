package editor

import (
	"encoding/base64"
	"fmt"
	"os"
)

// Clipboard provides clipboard functionality with OSC 52 support.
// OSC 52 allows terminal applications to access the system clipboard.
type Clipboard struct {
	// internal stores clipboard content as fallback
	internal string
}

// NewClipboard creates a new clipboard instance.
func NewClipboard() *Clipboard {
	return &Clipboard{}
}

// Set copies text to the clipboard.
// Uses OSC 52 escape sequence for terminal clipboard access,
// and also stores internally as fallback.
func (c *Clipboard) Set(text string) {
	c.internal = text

	// OSC 52 escape sequence: \033]52;c;<base64-encoded-text>\a
	// c = clipboard selection (could also use p for primary on X11)
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	fmt.Fprintf(os.Stdout, "\033]52;c;%s\a", encoded)
}

// Get returns the clipboard content.
// Returns the internal clipboard since OSC 52 read is unreliable.
func (c *Clipboard) Get() string {
	return c.internal
}

// Clear empties the clipboard.
func (c *Clipboard) Clear() {
	c.internal = ""
}

// HasContent returns true if clipboard has content.
func (c *Clipboard) HasContent() bool {
	return c.internal != ""
}
