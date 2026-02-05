package editor

// Viewport tracks the visible region of the buffer.
type Viewport struct {
	// TopLine is the first visible line (0-indexed).
	TopLine int

	// LeftCol is the first visible column for horizontal scrolling.
	LeftCol int

	// Width and Height are the viewport dimensions in characters.
	Width  int
	Height int

	// ScrollOff is the number of lines to keep visible above/below cursor.
	ScrollOff int
}

// NewViewport creates a viewport with the given dimensions.
func NewViewport(width, height int) *Viewport {
	return &Viewport{
		TopLine:   0,
		LeftCol:   0,
		Width:     width,
		Height:    height,
		ScrollOff: 5,
	}
}

// SetSize updates the viewport dimensions.
func (v *Viewport) SetSize(width, height int) {
	v.Width = width
	v.Height = height
}

// BottomLine returns the last visible line.
func (v *Viewport) BottomLine() int {
	return v.TopLine + v.Height - 1
}

// VisibleLines returns the range of visible lines [start, end).
func (v *Viewport) VisibleLines() (start, end int) {
	return v.TopLine, v.TopLine + v.Height
}

// ScrollToCursor adjusts the viewport to keep the cursor visible.
func (v *Viewport) ScrollToCursor(cursor *Cursor, buf *Buffer) {
	lineCount := buf.LineCount()

	// Vertical scrolling
	// Keep cursor within scrolloff from top
	if cursor.Line < v.TopLine+v.ScrollOff {
		v.TopLine = cursor.Line - v.ScrollOff
	}
	// Keep cursor within scrolloff from bottom
	if cursor.Line > v.BottomLine()-v.ScrollOff {
		v.TopLine = cursor.Line - v.Height + v.ScrollOff + 1
	}

	// Clamp to valid range
	if v.TopLine < 0 {
		v.TopLine = 0
	}
	maxTop := lineCount - v.Height
	if maxTop < 0 {
		maxTop = 0
	}
	if v.TopLine > maxTop {
		v.TopLine = maxTop
	}

	// Horizontal scrolling
	// Keep cursor visible with some margin
	margin := 5
	if cursor.Col < v.LeftCol+margin {
		v.LeftCol = cursor.Col - margin
	}
	if cursor.Col > v.LeftCol+v.Width-margin {
		v.LeftCol = cursor.Col - v.Width + margin
	}
	if v.LeftCol < 0 {
		v.LeftCol = 0
	}
}

// ScrollUp scrolls the viewport up by n lines.
func (v *Viewport) ScrollUp(n int) {
	v.TopLine -= n
	if v.TopLine < 0 {
		v.TopLine = 0
	}
}

// ScrollDown scrolls the viewport down by n lines.
func (v *Viewport) ScrollDown(n int, lineCount int) {
	v.TopLine += n
	maxTop := lineCount - v.Height
	if maxTop < 0 {
		maxTop = 0
	}
	if v.TopLine > maxTop {
		v.TopLine = maxTop
	}
}

// PageUp scrolls up by a page.
func (v *Viewport) PageUp() {
	v.ScrollUp(v.Height - v.ScrollOff)
}

// PageDown scrolls down by a page.
func (v *Viewport) PageDown(lineCount int) {
	v.ScrollDown(v.Height-v.ScrollOff, lineCount)
}

// IsLineVisible returns true if the line is within the viewport.
func (v *Viewport) IsLineVisible(line int) bool {
	return line >= v.TopLine && line <= v.BottomLine()
}

// CursorScreenPosition returns the screen position of the cursor.
// Returns (x, y) relative to the viewport origin.
func (v *Viewport) CursorScreenPosition(cursor *Cursor) (x, y int) {
	return cursor.Col - v.LeftCol, cursor.Line - v.TopLine
}
