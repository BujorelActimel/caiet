package editor

// Position represents a position in the buffer.
type Position struct {
	Line int
	Col  int
}

// Before returns true if p is before other in the buffer.
func (p Position) Before(other Position) bool {
	if p.Line < other.Line {
		return true
	}
	if p.Line > other.Line {
		return false
	}
	return p.Col < other.Col
}

// Equal returns true if positions are the same.
func (p Position) Equal(other Position) bool {
	return p.Line == other.Line && p.Col == other.Col
}

// Selection represents a text selection with anchor and cursor.
type Selection struct {
	Active bool     // Whether there's an active selection
	Anchor Position // Where selection started
}

// Cursor represents a cursor position in the editor.
// Line and Col are 0-indexed. Col is in runes, not bytes.
type Cursor struct {
	Line int
	Col  int

	// TargetCol remembers the desired column when moving vertically.
	// This allows moving down through a short line and back to the original column.
	TargetCol int

	// Selection tracking
	Selection Selection
}

// NewCursor creates a cursor at position (0, 0).
func NewCursor() *Cursor {
	return &Cursor{
		Line:      0,
		Col:       0,
		TargetCol: 0,
	}
}

// SetPosition sets the cursor to a specific line and column.
func (c *Cursor) SetPosition(line, col int) {
	c.Line = line
	c.Col = col
	c.TargetCol = col
}

// MoveLeft moves the cursor one character left.
func (c *Cursor) MoveLeft(buf *Buffer) {
	if c.Col > 0 {
		c.Col--
	} else if c.Line > 0 {
		c.Line--
		c.Col = buf.LineRuneCount(c.Line)
	}
	c.TargetCol = c.Col
}

// MoveRight moves the cursor one character right.
func (c *Cursor) MoveRight(buf *Buffer) {
	lineLen := buf.LineRuneCount(c.Line)
	if c.Col < lineLen {
		c.Col++
	} else if c.Line < buf.LineCount()-1 {
		c.Line++
		c.Col = 0
	}
	c.TargetCol = c.Col
}

// MoveUp moves the cursor one line up.
func (c *Cursor) MoveUp(buf *Buffer) {
	if c.Line > 0 {
		c.Line--
		c.Col = c.clampCol(buf, c.TargetCol)
	}
}

// MoveDown moves the cursor one line down.
func (c *Cursor) MoveDown(buf *Buffer) {
	if c.Line < buf.LineCount()-1 {
		c.Line++
		c.Col = c.clampCol(buf, c.TargetCol)
	}
}

// MoveToLineStart moves the cursor to the beginning of the current line.
func (c *Cursor) MoveToLineStart() {
	c.Col = 0
	c.TargetCol = 0
}

// MoveToLineEnd moves the cursor to the end of the current line.
func (c *Cursor) MoveToLineEnd(buf *Buffer) {
	c.Col = buf.LineRuneCount(c.Line)
	c.TargetCol = c.Col
}

// MoveToBufferStart moves the cursor to the beginning of the buffer.
func (c *Cursor) MoveToBufferStart() {
	c.Line = 0
	c.Col = 0
	c.TargetCol = 0
}

// MoveToBufferEnd moves the cursor to the end of the buffer.
func (c *Cursor) MoveToBufferEnd(buf *Buffer) {
	c.Line = buf.LineCount() - 1
	c.Col = buf.LineRuneCount(c.Line)
	c.TargetCol = c.Col
}

// MoveWordLeft moves the cursor one word to the left.
func (c *Cursor) MoveWordLeft(buf *Buffer) {
	// If at start of line, move to end of previous line
	if c.Col == 0 {
		if c.Line > 0 {
			c.Line--
			c.Col = buf.LineRuneCount(c.Line)
		}
		c.TargetCol = c.Col
		return
	}

	line := []rune(buf.LineString(c.Line))
	pos := c.Col

	// Skip whitespace
	for pos > 0 && isWhitespace(line[pos-1]) {
		pos--
	}
	// Skip word characters
	for pos > 0 && isWordChar(line[pos-1]) {
		pos--
	}

	c.Col = pos
	c.TargetCol = c.Col
}

// MoveWordRight moves the cursor one word to the right.
func (c *Cursor) MoveWordRight(buf *Buffer) {
	line := []rune(buf.LineString(c.Line))
	lineLen := len(line)

	// If at end of line, move to start of next line
	if c.Col >= lineLen {
		if c.Line < buf.LineCount()-1 {
			c.Line++
			c.Col = 0
		}
		c.TargetCol = c.Col
		return
	}

	pos := c.Col

	// Skip word characters
	for pos < lineLen && isWordChar(line[pos]) {
		pos++
	}
	// Skip whitespace
	for pos < lineLen && isWhitespace(line[pos]) {
		pos++
	}

	c.Col = pos
	c.TargetCol = c.Col
}

// ByteOffset returns the byte offset in the buffer for this cursor position.
func (c *Cursor) ByteOffset(buf *Buffer) int {
	lineStart := buf.LineStartPos(c.Line)
	if lineStart < 0 {
		return buf.Len()
	}
	byteCol := buf.RuneColToCol(c.Line, c.Col)
	return lineStart + byteCol
}

// Clamp ensures the cursor is within valid bounds.
func (c *Cursor) Clamp(buf *Buffer) {
	lineCount := buf.LineCount()

	if c.Line < 0 {
		c.Line = 0
	}
	if c.Line >= lineCount {
		c.Line = lineCount - 1
	}

	c.Col = c.clampCol(buf, c.Col)
}

// clampCol clamps a column to valid range for current line.
func (c *Cursor) clampCol(buf *Buffer, col int) int {
	lineLen := buf.LineRuneCount(c.Line)
	if col < 0 {
		return 0
	}
	if col > lineLen {
		return lineLen
	}
	return col
}

func isWhitespace(r rune) bool {
	return r == ' ' || r == '\t'
}

func isWordChar(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '_'
}

// Pos returns the current cursor position.
func (c *Cursor) Pos() Position {
	return Position{Line: c.Line, Col: c.Col}
}

// StartSelection begins a new selection at the current cursor position.
func (c *Cursor) StartSelection() {
	c.Selection.Active = true
	c.Selection.Anchor = c.Pos()
}

// ClearSelection removes the current selection.
func (c *Cursor) ClearSelection() {
	c.Selection.Active = false
}

// HasSelection returns true if there's an active selection.
func (c *Cursor) HasSelection() bool {
	return c.Selection.Active && !c.Selection.Anchor.Equal(c.Pos())
}

// SelectionRange returns the start and end positions of the selection.
// Start is always before end.
func (c *Cursor) SelectionRange() (start, end Position) {
	if !c.Selection.Active {
		pos := c.Pos()
		return pos, pos
	}

	anchor := c.Selection.Anchor
	cursor := c.Pos()

	if anchor.Before(cursor) {
		return anchor, cursor
	}
	return cursor, anchor
}

// GetSelectedText returns the selected text from the buffer.
func (c *Cursor) GetSelectedText(buf *Buffer) string {
	if !c.HasSelection() {
		return ""
	}

	start, end := c.SelectionRange()
	startOffset := positionToByteOffset(buf, start)
	endOffset := positionToByteOffset(buf, end)

	return string(buf.Slice(startOffset, endOffset))
}

// positionToByteOffset converts a Position to a byte offset.
func positionToByteOffset(buf *Buffer, pos Position) int {
	lineStart := buf.LineStartPos(pos.Line)
	if lineStart < 0 {
		return buf.Len()
	}
	byteCol := buf.RuneColToCol(pos.Line, pos.Col)
	return lineStart + byteCol
}
