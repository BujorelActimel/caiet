package editor

import (
	"bytes"
	"unicode/utf8"

	"github.com/zyedidia/rope"
)

// Buffer wraps a rope for efficient text editing with line-based operations.
type Buffer struct {
	rope *rope.Node
}

// NewBuffer creates an empty buffer.
func NewBuffer() *Buffer {
	return &Buffer{
		rope: rope.New([]byte{}),
	}
}

// NewBufferFromBytes creates a buffer with initial content.
func NewBufferFromBytes(data []byte) *Buffer {
	return &Buffer{
		rope: rope.New(data),
	}
}

// NewBufferFromString creates a buffer with initial string content.
func NewBufferFromString(s string) *Buffer {
	return NewBufferFromBytes([]byte(s))
}

// Len returns the number of bytes in the buffer.
func (b *Buffer) Len() int {
	return b.rope.Len()
}

// Bytes returns the entire buffer content as bytes.
func (b *Buffer) Bytes() []byte {
	return b.rope.Value()
}

// String returns the entire buffer content as a string.
func (b *Buffer) String() string {
	return string(b.rope.Value())
}

// Insert inserts data at the given byte position.
func (b *Buffer) Insert(pos int, data []byte) {
	b.rope.Insert(pos, data)
}

// InsertString inserts a string at the given byte position.
func (b *Buffer) InsertString(pos int, s string) {
	b.Insert(pos, []byte(s))
}

// Delete removes bytes in range [start, end).
func (b *Buffer) Delete(start, end int) {
	if start >= end || start < 0 {
		return
	}
	if end > b.Len() {
		end = b.Len()
	}
	b.rope.Remove(start, end)
}

// ByteAt returns the byte at the given position.
func (b *Buffer) ByteAt(pos int) byte {
	if pos < 0 || pos >= b.Len() {
		return 0
	}
	return b.rope.At(pos)
}

// Slice returns bytes in range [start, end).
func (b *Buffer) Slice(start, end int) []byte {
	if start < 0 {
		start = 0
	}
	if end > b.Len() {
		end = b.Len()
	}
	if start >= end {
		return []byte{}
	}
	return b.rope.Slice(start, end)
}

// LineCount returns the number of lines in the buffer.
func (b *Buffer) LineCount() int {
	if b.Len() == 0 {
		return 1
	}
	count := b.rope.Count(0, b.Len(), []byte{'\n'}) + 1
	return count
}

// Line returns the content of the given line (0-indexed), without the newline.
func (b *Buffer) Line(lineNum int) []byte {
	start, end := b.LineRange(lineNum)
	if start < 0 {
		return nil
	}
	return b.Slice(start, end)
}

// LineString returns the line as a string.
func (b *Buffer) LineString(lineNum int) string {
	return string(b.Line(lineNum))
}

// LineRange returns the byte range [start, end) of a line (excluding newline).
// Returns (-1, -1) if line doesn't exist.
func (b *Buffer) LineRange(lineNum int) (start, end int) {
	if lineNum < 0 {
		return -1, -1
	}

	data := b.rope.Value()
	currentLine := 0
	lineStart := 0

	for i := 0; i <= len(data); i++ {
		if currentLine == lineNum {
			lineStart = i
			// Find end of line
			for j := i; j <= len(data); j++ {
				if j == len(data) || data[j] == '\n' {
					return lineStart, j
				}
			}
		}
		if i < len(data) && data[i] == '\n' {
			currentLine++
		}
	}

	return -1, -1
}

// LineStartPos returns the byte position where a line starts.
func (b *Buffer) LineStartPos(lineNum int) int {
	start, _ := b.LineRange(lineNum)
	return start
}

// LineEndPos returns the byte position where a line ends (before newline).
func (b *Buffer) LineEndPos(lineNum int) int {
	_, end := b.LineRange(lineNum)
	return end
}

// PosToLineCol converts a byte position to line and column (both 0-indexed).
// Column is in bytes, not runes.
func (b *Buffer) PosToLineCol(pos int) (line, col int) {
	if pos < 0 {
		return 0, 0
	}
	if pos > b.Len() {
		pos = b.Len()
	}

	data := b.Slice(0, pos)
	line = bytes.Count(data, []byte{'\n'})

	lastNewline := bytes.LastIndexByte(data, '\n')
	if lastNewline < 0 {
		col = pos
	} else {
		col = pos - lastNewline - 1
	}

	return line, col
}

// LineColToPos converts line and column to byte position.
// Column is in bytes.
func (b *Buffer) LineColToPos(line, col int) int {
	start, end := b.LineRange(line)
	if start < 0 {
		return b.Len()
	}

	pos := start + col
	if pos > end {
		pos = end
	}
	return pos
}

// RuneCount returns the number of runes in the buffer.
func (b *Buffer) RuneCount() int {
	return utf8.RuneCount(b.rope.Value())
}

// LineRuneCount returns the number of runes in a line.
func (b *Buffer) LineRuneCount(lineNum int) int {
	line := b.Line(lineNum)
	if line == nil {
		return 0
	}
	return utf8.RuneCount(line)
}

// ColToRuneCol converts a byte column to a rune column for a given line.
func (b *Buffer) ColToRuneCol(lineNum, byteCol int) int {
	line := b.Line(lineNum)
	if line == nil || byteCol <= 0 {
		return 0
	}
	if byteCol > len(line) {
		byteCol = len(line)
	}
	return utf8.RuneCount(line[:byteCol])
}

// RuneColToCol converts a rune column to a byte column for a given line.
func (b *Buffer) RuneColToCol(lineNum, runeCol int) int {
	line := b.Line(lineNum)
	if line == nil || runeCol <= 0 {
		return 0
	}

	bytePos := 0
	for i := 0; i < runeCol && bytePos < len(line); i++ {
		_, size := utf8.DecodeRune(line[bytePos:])
		bytePos += size
	}
	return bytePos
}
