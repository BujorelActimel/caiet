package editor

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ErrNoFilepath is returned when trying to save without a filepath.
var ErrNoFilepath = errors.New("no filepath set")

// Editor coordinates the buffer, cursor, and viewport.
type Editor struct {
	Buffer      *Buffer
	Cursor      *Cursor
	Viewport    *Viewport
	UndoStack   *UndoStack
	Clipboard   *Clipboard
	Highlighter *Highlighter

	// File info
	Filepath string
	Dirty    bool
}

// New creates a new editor instance.
func New() *Editor {
	return &Editor{
		Buffer:      NewBuffer(),
		Cursor:      NewCursor(),
		Viewport:    NewViewport(80, 24),
		UndoStack:   NewUndoStack(),
		Clipboard:   NewClipboard(),
		Highlighter: NewHighlighter(),
		Dirty:       false,
	}
}

// OpenFile loads a file into the editor. If the file doesn't exist,
// creates an empty buffer with the filepath set (file created on save).
func (e *Editor) OpenFile(fpath string) error {
	data, err := os.ReadFile(fpath)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist - create empty buffer with path set
			e.Buffer = NewBuffer()
			e.Cursor = NewCursor()
			e.UndoStack = NewUndoStack()
			e.Filepath = fpath
			e.Dirty = true
			e.setupHighlighting()
			return nil
		}
		return err
	}

	e.Buffer = NewBufferFromBytes(data)
	e.Cursor = NewCursor()
	e.UndoStack = NewUndoStack()
	e.Filepath = fpath
	e.Dirty = false
	e.setupHighlighting()

	return nil
}

// setupHighlighting initializes syntax highlighting based on file extension.
func (e *Editor) setupHighlighting() {
	if e.Filepath == "" {
		return
	}
	ext := strings.ToLower(filepath.Ext(e.Filepath))
	if e.Highlighter.SetLanguage(ext) {
		e.Highlighter.Parse(e.Buffer.Bytes())
	}
}

// Save writes the buffer to the current file.
func (e *Editor) Save() error {
	if e.Filepath == "" {
		return ErrNoFilepath
	}

	err := os.WriteFile(e.Filepath, e.Buffer.Bytes(), 0644)
	if err != nil {
		return err
	}

	e.Dirty = false
	return nil
}

// SaveAs writes the buffer to a new file.
func (e *Editor) SaveAs(filepath string) error {
	e.Filepath = filepath
	return e.Save()
}

// SetSize updates the viewport size.
func (e *Editor) SetSize(width, height int) {
	e.Viewport.SetSize(width, height)
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// DeleteSelection deletes the selected text and returns true if there was a selection.
func (e *Editor) DeleteSelection() bool {
	if !e.Cursor.HasSelection() {
		return false
	}

	start, end := e.Cursor.SelectionRange()
	startOffset := positionToByteOffset(e.Buffer, start)
	endOffset := positionToByteOffset(e.Buffer, end)

	// Record for undo
	deletedText := string(e.Buffer.Slice(startOffset, endOffset))
	e.UndoStack.Push(&Operation{
		Type:         OpDelete,
		Offset:       startOffset,
		Text:         deletedText,
		CursorBefore: e.Cursor.Pos(),
		CursorAfter:  start,
	})

	e.Buffer.Delete(startOffset, endOffset)
	e.Cursor.Line = start.Line
	e.Cursor.Col = start.Col
	e.Cursor.TargetCol = start.Col
	e.Cursor.ClearSelection()
	e.Dirty = true
	e.notifyHighlighter(startOffset, endOffset, startOffset)

	return true
}

// InsertText inserts text at the cursor, replacing any selection.
func (e *Editor) InsertText(text string) {
	cursorBefore := e.Cursor.Pos()

	// Delete selection first if any
	e.DeleteSelection()

	offset := e.Cursor.ByteOffset(e.Buffer)

	// Record for undo
	e.UndoStack.Push(&Operation{
		Type:         OpInsert,
		Offset:       offset,
		Text:         text,
		CursorBefore: cursorBefore,
		CursorAfter:  e.Cursor.Pos(), // Will be updated after insert
	})

	e.Buffer.InsertString(offset, text)

	// Move cursor past inserted text
	for _, r := range text {
		if r == '\n' {
			e.Cursor.Line++
			e.Cursor.Col = 0
		} else {
			e.Cursor.Col++
		}
	}
	e.Cursor.TargetCol = e.Cursor.Col

	// Update the operation with final cursor position
	if len(e.UndoStack.undoStack) > 0 {
		e.UndoStack.undoStack[len(e.UndoStack.undoStack)-1].CursorAfter = e.Cursor.Pos()
	}

	e.Dirty = true
	e.notifyHighlighter(offset, offset, offset+len(text))
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// InsertRune inserts a character at the cursor position.
func (e *Editor) InsertRune(r rune) {
	e.InsertText(string(r))
}

// InsertNewline inserts a newline at the cursor position.
func (e *Editor) InsertNewline() {
	e.InsertText("\n")
}

// InsertTab inserts a tab at the cursor position.
func (e *Editor) InsertTab() {
	e.InsertText("\t")
}

// Backspace deletes the character before the cursor or the selection.
func (e *Editor) Backspace() {
	if e.DeleteSelection() {
		e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
		return
	}

	if e.Cursor.Col == 0 && e.Cursor.Line == 0 {
		return
	}

	cursorBefore := e.Cursor.Pos()
	var deletedText string
	var offset int

	if e.Cursor.Col == 0 {
		// Join with previous line
		prevLineLen := e.Buffer.LineRuneCount(e.Cursor.Line - 1)
		offset = e.Cursor.ByteOffset(e.Buffer) - 1
		deletedText = "\n"
		e.Buffer.Delete(offset, offset+1)
		e.Cursor.Line--
		e.Cursor.Col = prevLineLen
		e.Cursor.TargetCol = e.Cursor.Col
	} else {
		// Delete character before cursor
		byteCol := e.Buffer.RuneColToCol(e.Cursor.Line, e.Cursor.Col)
		prevByteCol := e.Buffer.RuneColToCol(e.Cursor.Line, e.Cursor.Col-1)
		runeSize := byteCol - prevByteCol
		offset = e.Cursor.ByteOffset(e.Buffer) - runeSize

		deletedText = string(e.Buffer.Slice(offset, offset+runeSize))
		e.Buffer.Delete(offset, offset+runeSize)
		e.Cursor.Col--
		e.Cursor.TargetCol = e.Cursor.Col
	}

	e.UndoStack.Push(&Operation{
		Type:         OpDelete,
		Offset:       offset,
		Text:         deletedText,
		CursorBefore: cursorBefore,
		CursorAfter:  e.Cursor.Pos(),
	})

	e.Dirty = true
	e.notifyHighlighter(offset, offset+len(deletedText), offset)
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// Delete deletes the character at the cursor position or the selection.
func (e *Editor) Delete() {
	if e.DeleteSelection() {
		return
	}

	lineLen := e.Buffer.LineRuneCount(e.Cursor.Line)
	cursorBefore := e.Cursor.Pos()
	var deletedText string
	var offset int

	if e.Cursor.Col >= lineLen {
		// At end of line - join with next line
		if e.Cursor.Line >= e.Buffer.LineCount()-1 {
			return
		}
		offset = e.Cursor.ByteOffset(e.Buffer)
		deletedText = "\n"
		e.Buffer.Delete(offset, offset+1)
	} else {
		// Delete character at cursor
		offset = e.Cursor.ByteOffset(e.Buffer)
		byteCol := e.Buffer.RuneColToCol(e.Cursor.Line, e.Cursor.Col)
		nextByteCol := e.Buffer.RuneColToCol(e.Cursor.Line, e.Cursor.Col+1)
		runeSize := nextByteCol - byteCol

		deletedText = string(e.Buffer.Slice(offset, offset+runeSize))
		e.Buffer.Delete(offset, offset+runeSize)
	}

	e.UndoStack.Push(&Operation{
		Type:         OpDelete,
		Offset:       offset,
		Text:         deletedText,
		CursorBefore: cursorBefore,
		CursorAfter:  e.Cursor.Pos(),
	})

	e.Dirty = true
	e.notifyHighlighter(offset, offset+len(deletedText), offset)
}

// Undo reverts the last operation.
func (e *Editor) Undo() {
	op := e.UndoStack.Undo()
	if op == nil {
		return
	}

	switch op.Type {
	case OpInsert:
		// Undo insert = delete
		e.Buffer.Delete(op.Offset, op.Offset+len(op.Text))
		e.notifyHighlighter(op.Offset, op.Offset+len(op.Text), op.Offset)
	case OpDelete:
		// Undo delete = insert
		e.Buffer.InsertString(op.Offset, op.Text)
		e.notifyHighlighter(op.Offset, op.Offset, op.Offset+len(op.Text))
	}

	e.Cursor.Line = op.CursorBefore.Line
	e.Cursor.Col = op.CursorBefore.Col
	e.Cursor.TargetCol = op.CursorBefore.Col
	e.Cursor.ClearSelection()
	e.Dirty = true
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// Redo reapplies the last undone operation.
func (e *Editor) Redo() {
	op := e.UndoStack.Redo()
	if op == nil {
		return
	}

	switch op.Type {
	case OpInsert:
		// Redo insert = insert
		e.Buffer.InsertString(op.Offset, op.Text)
		e.notifyHighlighter(op.Offset, op.Offset, op.Offset+len(op.Text))
	case OpDelete:
		// Redo delete = delete
		e.Buffer.Delete(op.Offset, op.Offset+len(op.Text))
		e.notifyHighlighter(op.Offset, op.Offset+len(op.Text), op.Offset)
	}

	e.Cursor.Line = op.CursorAfter.Line
	e.Cursor.Col = op.CursorAfter.Col
	e.Cursor.TargetCol = op.CursorAfter.Col
	e.Cursor.ClearSelection()
	e.Dirty = true
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// Movement with optional selection extension

// MoveCursorLeft moves the cursor left, optionally extending selection.
func (e *Editor) MoveCursorLeft(extend bool) {
	if extend && !e.Cursor.HasSelection() {
		e.Cursor.StartSelection()
	} else if !extend {
		e.Cursor.ClearSelection()
	}
	e.Cursor.MoveLeft(e.Buffer)
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// MoveCursorRight moves the cursor right, optionally extending selection.
func (e *Editor) MoveCursorRight(extend bool) {
	if extend && !e.Cursor.HasSelection() {
		e.Cursor.StartSelection()
	} else if !extend {
		e.Cursor.ClearSelection()
	}
	e.Cursor.MoveRight(e.Buffer)
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// MoveCursorUp moves the cursor up, optionally extending selection.
func (e *Editor) MoveCursorUp(extend bool) {
	if extend && !e.Cursor.HasSelection() {
		e.Cursor.StartSelection()
	} else if !extend {
		e.Cursor.ClearSelection()
	}
	e.Cursor.MoveUp(e.Buffer)
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// MoveCursorDown moves the cursor down, optionally extending selection.
func (e *Editor) MoveCursorDown(extend bool) {
	if extend && !e.Cursor.HasSelection() {
		e.Cursor.StartSelection()
	} else if !extend {
		e.Cursor.ClearSelection()
	}
	e.Cursor.MoveDown(e.Buffer)
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// MoveCursorToLineStart moves the cursor to line start.
func (e *Editor) MoveCursorToLineStart(extend bool) {
	if extend && !e.Cursor.HasSelection() {
		e.Cursor.StartSelection()
	} else if !extend {
		e.Cursor.ClearSelection()
	}
	e.Cursor.MoveToLineStart()
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// MoveCursorToLineEnd moves the cursor to line end.
func (e *Editor) MoveCursorToLineEnd(extend bool) {
	if extend && !e.Cursor.HasSelection() {
		e.Cursor.StartSelection()
	} else if !extend {
		e.Cursor.ClearSelection()
	}
	e.Cursor.MoveToLineEnd(e.Buffer)
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// MoveCursorWordLeft moves the cursor one word left.
func (e *Editor) MoveCursorWordLeft(extend bool) {
	if extend && !e.Cursor.HasSelection() {
		e.Cursor.StartSelection()
	} else if !extend {
		e.Cursor.ClearSelection()
	}
	e.Cursor.MoveWordLeft(e.Buffer)
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// MoveCursorWordRight moves the cursor one word right.
func (e *Editor) MoveCursorWordRight(extend bool) {
	if extend && !e.Cursor.HasSelection() {
		e.Cursor.StartSelection()
	} else if !extend {
		e.Cursor.ClearSelection()
	}
	e.Cursor.MoveWordRight(e.Buffer)
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// PageUp moves the cursor and viewport up by a page.
func (e *Editor) PageUp() {
	e.Cursor.ClearSelection()
	e.Viewport.PageUp()
	if e.Cursor.Line > e.Viewport.BottomLine() {
		e.Cursor.Line = e.Viewport.BottomLine()
		e.Cursor.Clamp(e.Buffer)
	}
}

// PageDown moves the cursor and viewport down by a page.
func (e *Editor) PageDown() {
	e.Cursor.ClearSelection()
	e.Viewport.PageDown(e.Buffer.LineCount())
	if e.Cursor.Line < e.Viewport.TopLine {
		e.Cursor.Line = e.Viewport.TopLine
		e.Cursor.Clamp(e.Buffer)
	}
}

// GoToLine moves the cursor to a specific line (1-indexed for user).
func (e *Editor) GoToLine(line int) {
	e.Cursor.ClearSelection()
	line-- // Convert to 0-indexed
	if line < 0 {
		line = 0
	}
	if line >= e.Buffer.LineCount() {
		line = e.Buffer.LineCount() - 1
	}
	e.Cursor.Line = line
	e.Cursor.Col = 0
	e.Cursor.TargetCol = 0
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// SetCursorFromScreen sets cursor position from screen coordinates.
// If startSelection is true, starts a new selection. If extend is true, extends existing selection.
func (e *Editor) SetCursorFromScreen(screenX, screenY, gutterWidth int, startSel, extendSel bool) {
	if startSel {
		e.Cursor.ClearSelection()
		e.Cursor.StartSelection()
	} else if extendSel {
		if !e.Cursor.Selection.Active {
			e.Cursor.StartSelection()
		}
	} else {
		e.Cursor.ClearSelection()
	}

	// Convert screen Y to buffer line
	line := e.Viewport.TopLine + screenY
	if line < 0 {
		line = 0
	}
	if line >= e.Buffer.LineCount() {
		line = e.Buffer.LineCount() - 1
	}

	// Convert screen X to display column (accounting for gutter and scroll)
	displayCol := screenX - gutterWidth - 1 + e.Viewport.LeftCol
	if displayCol < 0 {
		displayCol = 0
	}

	// Convert display column to rune column (accounting for tab expansion)
	lineContent := e.Buffer.LineString(line)
	lineRunes := []rune(lineContent)

	runeCol := 0
	currentDisplayCol := 0

	for _, r := range lineRunes {
		if currentDisplayCol >= displayCol {
			break
		}
		if r == '\t' {
			// Tab expands to next multiple of 4
			tabWidth := 4 - (currentDisplayCol % 4)
			currentDisplayCol += tabWidth
		} else {
			currentDisplayCol++
		}
		runeCol++
	}

	e.Cursor.Line = line
	e.Cursor.Col = runeCol
	e.Cursor.TargetCol = runeCol
}

// SelectAll selects all text in the buffer.
func (e *Editor) SelectAll() {
	e.Cursor.Selection.Active = true
	e.Cursor.Selection.Anchor = Position{Line: 0, Col: 0}
	e.Cursor.Line = e.Buffer.LineCount() - 1
	e.Cursor.Col = e.Buffer.LineRuneCount(e.Cursor.Line)
	e.Cursor.TargetCol = e.Cursor.Col
}

// GetSelectedText returns the currently selected text.
func (e *Editor) GetSelectedText() string {
	return e.Cursor.GetSelectedText(e.Buffer)
}

// Copy copies the selection (or current line if no selection) to clipboard.
func (e *Editor) Copy() {
	var text string
	if e.Cursor.HasSelection() {
		text = e.GetSelectedText()
	} else {
		// Copy entire line including newline
		text = e.Buffer.LineString(e.Cursor.Line)
		if e.Cursor.Line < e.Buffer.LineCount()-1 {
			text += "\n"
		}
	}
	e.Clipboard.Set(text)
}

// Cut copies the selection (or current line) to clipboard and deletes it.
func (e *Editor) Cut() {
	if e.Cursor.HasSelection() {
		e.Copy()
		e.DeleteSelection()
	} else {
		// Cut entire line
		e.Copy()
		e.DeleteLine()
	}
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// Paste inserts clipboard content at cursor position.
func (e *Editor) Paste() {
	text := e.Clipboard.Get()
	if text == "" {
		return
	}
	e.InsertText(text)
}

// DeleteLine deletes the current line (Ctrl+Shift+K).
func (e *Editor) DeleteLine() {
	lineCount := e.Buffer.LineCount()
	if lineCount == 0 {
		return
	}

	cursorBefore := e.Cursor.Pos()
	lineStart, lineEnd := e.Buffer.LineRange(e.Cursor.Line)
	if lineStart < 0 {
		return
	}

	var deleteStart, deleteEnd int
	var deletedText string

	if e.Cursor.Line < lineCount-1 {
		// Not last line: delete line including newline
		deleteStart = lineStart
		deleteEnd = lineEnd + 1
		deletedText = string(e.Buffer.Slice(deleteStart, deleteEnd))
	} else if e.Cursor.Line > 0 {
		// Last line with previous lines: delete including previous newline
		deleteStart = lineStart - 1
		deleteEnd = lineEnd
		deletedText = string(e.Buffer.Slice(deleteStart, deleteEnd))
		e.Cursor.Line--
	} else {
		// Only line: clear it
		deleteStart = lineStart
		deleteEnd = lineEnd
		deletedText = string(e.Buffer.Slice(deleteStart, deleteEnd))
	}

	e.UndoStack.Push(&Operation{
		Type:         OpDelete,
		Offset:       deleteStart,
		Text:         deletedText,
		CursorBefore: cursorBefore,
		CursorAfter:  e.Cursor.Pos(),
	})

	e.Buffer.Delete(deleteStart, deleteEnd)
	e.Cursor.Col = 0
	e.Cursor.TargetCol = 0
	e.Cursor.Clamp(e.Buffer)
	e.Dirty = true
	e.notifyHighlighter(deleteStart, deleteEnd, deleteStart)
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// MoveLineUp swaps the current line with the line above (Alt+Up).
func (e *Editor) MoveLineUp() {
	if e.Cursor.Line == 0 {
		return
	}

	cursorBefore := e.Cursor.Pos()
	currentLine := e.Buffer.LineString(e.Cursor.Line)
	prevLine := e.Buffer.LineString(e.Cursor.Line - 1)

	// Get byte positions
	prevStart, _ := e.Buffer.LineRange(e.Cursor.Line - 1)
	_, currentEnd := e.Buffer.LineRange(e.Cursor.Line)

	// Include newline after current line if not last line
	endPos := currentEnd
	if e.Cursor.Line < e.Buffer.LineCount()-1 {
		endPos++
	}

	// Build new content: currentLine\nprevLine
	var newContent string
	if e.Cursor.Line < e.Buffer.LineCount()-1 {
		newContent = currentLine + "\n" + prevLine + "\n"
	} else {
		newContent = currentLine + "\n" + prevLine
	}

	oldContent := string(e.Buffer.Slice(prevStart, endPos))

	e.UndoStack.Push(&Operation{
		Type:         OpDelete,
		Offset:       prevStart,
		Text:         oldContent,
		CursorBefore: cursorBefore,
		CursorAfter:  Position{Line: e.Cursor.Line - 1, Col: e.Cursor.Col},
	})

	e.Buffer.Delete(prevStart, endPos)
	e.Buffer.InsertString(prevStart, newContent)

	e.Cursor.Line--
	e.Cursor.Clamp(e.Buffer)
	e.Dirty = true
	e.notifyHighlighter(prevStart, endPos, prevStart+len(newContent))
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// MoveLineDown swaps the current line with the line below (Alt+Down).
func (e *Editor) MoveLineDown() {
	if e.Cursor.Line >= e.Buffer.LineCount()-1 {
		return
	}

	cursorBefore := e.Cursor.Pos()
	currentLine := e.Buffer.LineString(e.Cursor.Line)
	nextLine := e.Buffer.LineString(e.Cursor.Line + 1)

	// Get byte positions
	currentStart, _ := e.Buffer.LineRange(e.Cursor.Line)
	_, nextEnd := e.Buffer.LineRange(e.Cursor.Line + 1)

	// Include newline after next line if not last line
	endPos := nextEnd
	if e.Cursor.Line+1 < e.Buffer.LineCount()-1 {
		endPos++
	}

	// Build new content: nextLine\ncurrentLine
	var newContent string
	if e.Cursor.Line+1 < e.Buffer.LineCount()-1 {
		newContent = nextLine + "\n" + currentLine + "\n"
	} else {
		newContent = nextLine + "\n" + currentLine
	}

	oldContent := string(e.Buffer.Slice(currentStart, endPos))

	e.UndoStack.Push(&Operation{
		Type:         OpDelete,
		Offset:       currentStart,
		Text:         oldContent,
		CursorBefore: cursorBefore,
		CursorAfter:  Position{Line: e.Cursor.Line + 1, Col: e.Cursor.Col},
	})

	e.Buffer.Delete(currentStart, endPos)
	e.Buffer.InsertString(currentStart, newContent)

	e.Cursor.Line++
	e.Cursor.Clamp(e.Buffer)
	e.Dirty = true
	e.notifyHighlighter(currentStart, endPos, currentStart+len(newContent))
	e.Viewport.ScrollToCursor(e.Cursor, e.Buffer)
}

// ToggleComment toggles line comment for the current line (Ctrl+/).
func (e *Editor) ToggleComment() {
	prefix := e.getCommentPrefix()
	if prefix == "" {
		return
	}

	cursorBefore := e.Cursor.Pos()
	line := e.Buffer.LineString(e.Cursor.Line)
	lineStart, lineEnd := e.Buffer.LineRange(e.Cursor.Line)

	trimmed := strings.TrimLeft(line, " \t")
	indent := line[:len(line)-len(trimmed)]

	if strings.HasPrefix(trimmed, prefix) {
		// Remove comment
		uncommented := strings.TrimPrefix(trimmed, prefix)
		// Remove single space after comment prefix if present
		if strings.HasPrefix(uncommented, " ") {
			uncommented = uncommented[1:]
		}
		newLine := indent + uncommented

		e.UndoStack.Push(&Operation{
			Type:         OpDelete,
			Offset:       lineStart,
			Text:         line,
			CursorBefore: cursorBefore,
			CursorAfter:  e.Cursor.Pos(),
		})

		e.Buffer.Delete(lineStart, lineEnd)
		e.Buffer.InsertString(lineStart, newLine)
		e.notifyHighlighter(lineStart, lineEnd, lineStart+len(newLine))
	} else {
		// Add comment
		newLine := indent + prefix + " " + trimmed

		e.UndoStack.Push(&Operation{
			Type:         OpDelete,
			Offset:       lineStart,
			Text:         line,
			CursorBefore: cursorBefore,
			CursorAfter:  e.Cursor.Pos(),
		})

		e.Buffer.Delete(lineStart, lineEnd)
		e.Buffer.InsertString(lineStart, newLine)
		e.notifyHighlighter(lineStart, lineEnd, lineStart+len(newLine))
	}

	e.Dirty = true
}

// notifyHighlighter updates the highlighter after buffer changes.
func (e *Editor) notifyHighlighter(startByte, oldEndByte, newEndByte int) {
	if !e.Highlighter.HasLanguage() {
		return
	}

	startLine, startCol := e.Buffer.PosToLineCol(startByte)
	oldEndLine, oldEndCol := e.Buffer.PosToLineCol(oldEndByte)
	newEndLine, newEndCol := e.Buffer.PosToLineCol(newEndByte)

	e.Highlighter.ApplyEdit(
		startByte, oldEndByte, newEndByte,
		startLine, startCol,
		oldEndLine, oldEndCol,
		newEndLine, newEndCol,
	)
	e.Highlighter.Reparse(e.Buffer.Bytes())
}

// getCommentPrefix returns the line comment prefix for the current file type.
func (e *Editor) getCommentPrefix() string {
	if e.Filepath == "" {
		return "//"
	}

	ext := strings.ToLower(filepath.Ext(e.Filepath))
	switch ext {
	case ".go", ".c", ".cpp", ".cc", ".h", ".hpp", ".java", ".js", ".ts", ".tsx", ".jsx", ".rs", ".swift", ".kt", ".scala", ".cs":
		return "//"
	case ".py", ".rb", ".sh", ".bash", ".zsh", ".yaml", ".yml", ".toml", ".pl", ".r":
		return "#"
	case ".lua", ".hs":
		return "--"
	case ".vim":
		return "\""
	case ".lisp", ".clj", ".scm":
		return ";"
	case ".sql":
		return "--"
	case ".html", ".xml":
		return "" // Block comments only
	case ".css":
		return "" // Block comments only
	default:
		return "//"
	}
}
