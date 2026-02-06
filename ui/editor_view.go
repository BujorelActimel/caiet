package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/BujorelActimel/caiet/editor"
	"github.com/charmbracelet/lipgloss"
)

var (
	lineNumStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			PaddingRight(1)

	cursorLineNumStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252")).
				PaddingRight(1)

	statusBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("252")).
			Padding(0, 1)

	statusBarDirtyStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("214"))

	selectionStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("24")).
			Foreground(lipgloss.Color("255"))

	cursorStyle = lipgloss.NewStyle().Reverse(true)
)

// GutterWidth calculates the width of the line number gutter.
func GutterWidth(lineCount int) int {
	return len(fmt.Sprintf("%d", lineCount)) + 1
}

// renderEditor renders the editor buffer with line numbers and syntax highlighting.
func renderEditor(e *editor.Editor, width, height int) string {
	var lines []string

	lineCount := e.Buffer.LineCount()
	gutterWidth := GutterWidth(lineCount)
	textWidth := width - gutterWidth - 1

	startLine, endLine := e.Viewport.VisibleLines()
	if endLine > lineCount {
		endLine = lineCount
	}

	cursorX, cursorY := e.Viewport.CursorScreenPosition(e.Cursor)

	// Get selection range if any
	hasSelection := e.Cursor.HasSelection()
	var selStart, selEnd editor.Position
	if hasSelection {
		selStart, selEnd = e.Cursor.SelectionRange()
	}

	for i := startLine; i < endLine; i++ {
		screenY := i - startLine

		// Line number
		lineNum := fmt.Sprintf("%*d", gutterWidth-1, i+1)
		if i == e.Cursor.Line {
			lineNum = cursorLineNumStyle.Render(lineNum)
		} else {
			lineNum = lineNumStyle.Render(lineNum)
		}

		// Line content
		lineContent := e.Buffer.LineString(i)
		lineRunes := []rune(lineContent)
		lineLen := len(lineRunes)

		// Get syntax highlight spans for this line
		var spans []editor.Span
		if e.Highlighter.HasLanguage() {
			spans = e.Highlighter.GetLineSpans(i, lineContent)
		}

		// Calculate selection range for this line
		var lineSelStart, lineSelEnd int = -1, -1
		if hasSelection {
			if i >= selStart.Line && i <= selEnd.Line {
				if i == selStart.Line {
					lineSelStart = selStart.Col
				} else {
					lineSelStart = 0
				}

				if i == selEnd.Line {
					lineSelEnd = selEnd.Col
				} else {
					lineSelEnd = lineLen + 1 // Include newline visually
				}
			}
		}

		// Apply horizontal scroll
		scrollOffset := e.Viewport.LeftCol
		if scrollOffset > 0 {
			if lineSelStart >= 0 {
				lineSelStart -= scrollOffset
				lineSelEnd -= scrollOffset
			}
		}

		// Build token map for syntax highlighting (before scroll/truncate)
		tokenMap := make([]editor.TokenType, lineLen)
		for _, span := range spans {
			for col := span.StartCol; col < span.EndCol && col < lineLen; col++ {
				tokenMap[col] = span.Token
			}
		}

		// Apply scroll to lineRunes
		visibleRunes := lineRunes
		visibleTokens := tokenMap
		if scrollOffset > 0 {
			if scrollOffset < lineLen {
				visibleRunes = lineRunes[scrollOffset:]
				visibleTokens = tokenMap[scrollOffset:]
			} else {
				visibleRunes = []rune{}
				visibleTokens = []editor.TokenType{}
			}
		}

		// Truncate to fit width
		if len(visibleRunes) > textWidth {
			visibleRunes = visibleRunes[:textWidth]
			visibleTokens = visibleTokens[:textWidth]
		}

		// Handle tabs - expand to spaces (and track selection + tokens)
		// Also track cursor display position (cursor.Col is in runes, we need display col)
		type displayChar struct {
			r        rune
			selected bool
			token    editor.TokenType
		}
		var displayChars []displayChar
		displayCol := 0
		cursorDisplayCol := -1

		// Calculate cursor's rune position relative to visible area
		cursorRuneCol := -1
		if screenY == cursorY && cursorX >= 0 {
			// cursorX is cursor.Col - LeftCol (rune-based, scroll-adjusted)
			cursorRuneCol = cursorX
		}

		for srcIdx, r := range visibleRunes {
			actualCol := srcIdx + scrollOffset
			isSelected := lineSelStart >= 0 && actualCol >= lineSelStart && actualCol < lineSelEnd
			token := editor.TokenNone
			if srcIdx < len(visibleTokens) {
				token = visibleTokens[srcIdx]
			}

			// Check if cursor is at this rune position
			if srcIdx == cursorRuneCol {
				cursorDisplayCol = displayCol
			}

			if r == '\t' {
				spaces := 4 - (displayCol % 4)
				for j := 0; j < spaces; j++ {
					displayChars = append(displayChars, displayChar{' ', isSelected, token})
					displayCol++
				}
			} else {
				displayChars = append(displayChars, displayChar{r, isSelected, token})
				displayCol++
			}
		}

		// Handle cursor at end of line
		if cursorRuneCol >= len(visibleRunes) {
			cursorDisplayCol = displayCol
		}

		// Build the display line with syntax highlighting, selection, and cursor
		var displayLine strings.Builder

		for idx, dc := range displayChars {
			isCursor := idx == cursorDisplayCol
			charStr := string(dc.r)

			if isCursor {
				// Cursor takes priority - render with reverse video
				displayLine.WriteString(cursorStyle.Render(charStr))
			} else if dc.selected {
				displayLine.WriteString(selectionStyle.Render(charStr))
			} else if dc.token != editor.TokenNone {
				style := editor.GetTokenStyle(dc.token)
				displayLine.WriteString(style.Render(charStr))
			} else {
				displayLine.WriteString(charStr)
			}
		}

		// Handle cursor at end of line
		if cursorDisplayCol >= len(displayChars) {
			displayLine.WriteString(cursorStyle.Render(" "))
		}

		displayStr := displayLine.String()

		// Pad line to full width
		displayLen := utf8.RuneCountInString(stripAnsi(displayStr))
		if displayLen < textWidth {
			// Check if we need to extend selection to end of line
			if hasSelection && i >= selStart.Line && i < selEnd.Line {
				// Selection extends past end of line
				padding := textWidth - displayLen
				displayStr += selectionStyle.Render(strings.Repeat(" ", padding))
			} else {
				displayStr += strings.Repeat(" ", textWidth-displayLen)
			}
		}

		lines = append(lines, lineNum+" "+displayStr)
	}

	// Pad with empty lines if buffer is shorter than viewport
	for i := len(lines); i < height; i++ {
		lineNum := lineNumStyle.Render(strings.Repeat(" ", gutterWidth-1))
		lines = append(lines, lineNum+" "+strings.Repeat(" ", textWidth))
	}

	return strings.Join(lines, "\n")
}

// insertCursorWithSelection inserts a cursor marker, handling selection.
func insertCursorWithSelection(line string, col int, hasSelection bool) string {
	// Strip ANSI codes for position calculation
	plainRunes := []rune(stripAnsi(line))

	// Handle cursor at end of line or beyond
	if col >= len(plainRunes) {
		// Cursor at end - show block cursor on space
		return line + cursorStyle.Render(" ")
	}

	// We need to insert cursor at the right position in the styled string
	// This is tricky because of ANSI codes. Let's do a character-by-character rebuild.
	var result strings.Builder
	plainIdx := 0
	inEscape := false
	cursorInserted := false

	for _, r := range line {
		if r == '\x1b' {
			inEscape = true
			result.WriteRune(r)
			continue
		}
		if inEscape {
			result.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}

		if plainIdx == col && !cursorInserted {
			result.WriteString(cursorStyle.Render(string(r)))
			cursorInserted = true
		} else {
			result.WriteRune(r)
		}
		plainIdx++
	}

	return result.String()
}

// insertCursor inserts a cursor marker at the given column position (legacy).
func insertCursor(line string, col int) string {
	runes := []rune(line)

	if col >= len(runes) {
		for len(runes) < col {
			runes = append(runes, ' ')
		}
		return string(runes) + cursorStyle.Render(" ")
	}

	before := string(runes[:col])
	cursorChar := string(runes[col])
	after := string(runes[col+1:])

	return before + cursorStyle.Render(cursorChar) + after
}

// renderStatusBar renders the bottom status bar.
func renderStatusBar(e *editor.Editor, width int, message string, bufferNum, totalBuffers int) string {
	// Right side: buffer indicator and cursor position
	bufferIndicator := ""
	if totalBuffers > 1 {
		bufferIndicator = fmt.Sprintf("[%d/%d]  ", bufferNum, totalBuffers)
	}
	position := fmt.Sprintf("Ln %d, Col %d", e.Cursor.Line+1, e.Cursor.Col+1)
	rightPart := bufferIndicator + position
	rightLen := len(rightPart)

	// Left side: filename and dirty indicator
	filename := e.Filepath
	if filename == "" {
		filename = "[untitled]"
	} else {
		filename = filepath.Base(filename)
	}

	dirty := ""
	if e.Dirty {
		dirty = " [+]"
	}

	// Calculate available space for filename
	// width - 2 (padding) - rightLen - dirty - message - spacing
	msgPart := ""
	if message != "" {
		msgPart = "  " + message
	}

	available := width - rightLen - len(dirty) - len(msgPart) - 4
	if available < 3 {
		available = 3
	}

	// Truncate filename if needed
	if len(filename) > available {
		filename = filename[:available-3] + "..."
	}

	left := filename + statusBarDirtyStyle.Render(dirty) + msgPart
	leftLen := utf8.RuneCountInString(stripAnsi(left))

	// Calculate padding
	padding := width - leftLen - rightLen - 2
	if padding < 1 {
		padding = 1
	}

	// Build content ensuring it fits
	content := left + strings.Repeat(" ", padding) + rightPart

	// Final safety: truncate to width
	contentRunes := []rune(stripAnsi(content))
	if len(contentRunes) > width-2 {
		content = string(contentRunes[:width-2])
	}

	return statusBarStyle.Width(width).MaxWidth(width).Render(content)
}

// stripAnsi removes ANSI escape codes for length calculation.
func stripAnsi(s string) string {
	var result strings.Builder
	inEscape := false

	for _, r := range s {
		if r == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		result.WriteRune(r)
	}

	return result.String()
}
