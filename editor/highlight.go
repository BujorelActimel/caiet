package editor

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// TokenType represents semantic token categories for syntax highlighting.
type TokenType int

const (
	TokenNone TokenType = iota
	TokenKeyword
	TokenString
	TokenNumber
	TokenComment
	TokenFunction
	TokenVariable
	TokenTypeName
	TokenOperator
	TokenPunctuation
	TokenConstant
	TokenProperty
	TokenNamespace
	TokenBuiltin
	TokenError
)

// Span represents a highlighted region on a single line.
type Span struct {
	StartCol int       // Start column (rune index)
	EndCol   int       // End column (exclusive, rune index)
	Token    TokenType // Semantic token type
}

// Highlighter manages syntax tree and produces highlight spans.
type Highlighter struct {
	parser   *sitter.Parser
	tree     *sitter.Tree
	query    *sitter.Query
	lang     *sitter.Language
	langName string

	// Cached spans per line, invalidated on reparse
	lineSpans map[int][]Span

	// Source bytes for position calculations
	source []byte
}

// NewHighlighter creates a highlighter (no language set initially).
func NewHighlighter() *Highlighter {
	return &Highlighter{
		parser:    sitter.NewParser(),
		lineSpans: make(map[int][]Span),
	}
}

// SetLanguage configures the highlighter for a file extension.
// Returns false if language not supported.
func (h *Highlighter) SetLanguage(extension string) bool {
	info := GetLanguageForExtension(extension)
	if info == nil {
		h.lang = nil
		h.langName = ""
		h.query = nil
		return false
	}

	h.lang = info.Language()
	h.langName = info.Name
	h.parser.SetLanguage(h.lang)

	// Compile the highlight query
	query, err := sitter.NewQuery([]byte(info.Query), h.lang)
	if err != nil {
		h.query = nil
		return false
	}
	h.query = query

	return true
}

// HasLanguage returns true if a language is configured.
func (h *Highlighter) HasLanguage() bool {
	return h.lang != nil && h.query != nil
}

// LanguageName returns current language name or empty string.
func (h *Highlighter) LanguageName() string {
	return h.langName
}

// Parse performs initial full parse of the source.
func (h *Highlighter) Parse(source []byte) {
	if h.lang == nil {
		return
	}
	h.source = source
	h.tree = h.parser.Parse(nil, source)
	h.lineSpans = make(map[int][]Span)
}

// Reparse re-parses after edits (uses incremental parsing if tree exists).
func (h *Highlighter) Reparse(source []byte) {
	if h.lang == nil {
		return
	}
	h.source = source
	h.tree = h.parser.Parse(h.tree, source)
	h.lineSpans = make(map[int][]Span)
}

// ApplyEdit notifies the highlighter of a buffer edit for incremental parsing.
func (h *Highlighter) ApplyEdit(startByte, oldEndByte, newEndByte int, startRow, startCol, oldEndRow, oldEndCol, newEndRow, newEndCol int) {
	if h.tree == nil {
		return
	}

	h.tree.Edit(sitter.EditInput{
		StartIndex:  uint32(startByte),
		OldEndIndex: uint32(oldEndByte),
		NewEndIndex: uint32(newEndByte),
		StartPoint: sitter.Point{
			Row:    uint32(startRow),
			Column: uint32(startCol),
		},
		OldEndPoint: sitter.Point{
			Row:    uint32(oldEndRow),
			Column: uint32(oldEndCol),
		},
		NewEndPoint: sitter.Point{
			Row:    uint32(newEndRow),
			Column: uint32(newEndCol),
		},
	})
}

// GetLineSpans returns highlight spans for a specific line.
// Lazily computes and caches results.
func (h *Highlighter) GetLineSpans(line int, lineContent string) []Span {
	if !h.HasLanguage() || h.tree == nil {
		return nil
	}

	if cached, ok := h.lineSpans[line]; ok {
		return cached
	}

	spans := h.computeSpansForLine(line, lineContent)
	h.lineSpans[line] = spans
	return spans
}

// computeSpansForLine computes highlight spans for a line using tree-sitter queries.
func (h *Highlighter) computeSpansForLine(line int, lineContent string) []Span {
	if h.query == nil || h.tree == nil {
		return nil
	}

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()

	// Execute query on the tree
	cursor.Exec(h.query, h.tree.RootNode())

	var spans []Span
	lineRunes := []rune(lineContent)

	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}

		for _, capture := range match.Captures {
			node := capture.Node
			startPoint := node.StartPoint()
			endPoint := node.EndPoint()

			// Check if this capture is on our line
			if int(startPoint.Row) > line || int(endPoint.Row) < line {
				continue
			}

			// Determine the capture name and map to token type
			captureName := h.query.CaptureNameForId(capture.Index)
			tokenType := captureToTokenType(captureName)
			if tokenType == TokenNone {
				continue
			}

			// Calculate column range for this line
			var startCol, endCol int

			if int(startPoint.Row) == line {
				startCol = byteColToRuneCol(lineContent, int(startPoint.Column))
			} else {
				startCol = 0
			}

			if int(endPoint.Row) == line {
				endCol = byteColToRuneCol(lineContent, int(endPoint.Column))
			} else {
				endCol = len(lineRunes)
			}

			if startCol < endCol {
				spans = append(spans, Span{
					StartCol: startCol,
					EndCol:   endCol,
					Token:    tokenType,
				})
			}
		}
	}

	// Sort spans by start position and merge/prioritize
	spans = sortAndMergeSpans(spans)

	return spans
}

// byteColToRuneCol converts a byte column to a rune column.
func byteColToRuneCol(line string, byteCol int) int {
	if byteCol >= len(line) {
		return len([]rune(line))
	}
	return len([]rune(line[:byteCol]))
}

// captureToTokenType maps tree-sitter capture names to token types.
func captureToTokenType(name string) TokenType {
	// Handle dotted names by checking prefix
	switch {
	case name == "keyword" || hasPrefix(name, "keyword."):
		return TokenKeyword
	case name == "string" || hasPrefix(name, "string."):
		return TokenString
	case name == "number" || name == "float" || hasPrefix(name, "number."):
		return TokenNumber
	case name == "comment" || hasPrefix(name, "comment."):
		return TokenComment
	case name == "function" || name == "method" || hasPrefix(name, "function.") || hasPrefix(name, "method."):
		return TokenFunction
	case name == "variable" || hasPrefix(name, "variable."):
		return TokenVariable
	case name == "type" || hasPrefix(name, "type."):
		return TokenTypeName
	case name == "operator":
		return TokenOperator
	case name == "punctuation" || name == "delimiter" || hasPrefix(name, "punctuation."):
		return TokenPunctuation
	case name == "constant" || name == "boolean" || hasPrefix(name, "constant."):
		return TokenConstant
	case name == "property" || name == "field":
		return TokenProperty
	case name == "namespace" || name == "module":
		return TokenNamespace
	case name == "builtin":
		return TokenBuiltin
	case name == "constructor":
		return TokenTypeName
	case name == "label":
		return TokenVariable
	case name == "attribute":
		return TokenFunction
	case name == "error":
		return TokenError
	case name == "escape":
		return TokenConstant
	case name == "embedded":
		return TokenString
	default:
		return TokenNone
	}
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// tokenPriority returns the priority of a token type (higher = more important)
func tokenPriority(t TokenType) int {
	switch t {
	case TokenKeyword:
		return 100
	case TokenComment:
		return 90
	case TokenString:
		return 85
	case TokenNumber:
		return 80
	case TokenConstant:
		return 75
	case TokenFunction:
		return 70
	case TokenTypeName:
		return 65
	case TokenProperty:
		return 60
	case TokenBuiltin:
		return 55
	case TokenNamespace:
		return 50
	case TokenOperator:
		return 45
	case TokenPunctuation:
		return 40
	case TokenVariable:
		return 10 // Lowest priority - most generic
	default:
		return 0
	}
}

// sortAndMergeSpans sorts spans by position and handles overlaps.
// Higher priority tokens win over lower priority ones.
func sortAndMergeSpans(spans []Span) []Span {
	if len(spans) == 0 {
		return spans
	}

	// Simple approach: build a token array and convert back to spans
	maxCol := 0
	for _, s := range spans {
		if s.EndCol > maxCol {
			maxCol = s.EndCol
		}
	}

	if maxCol == 0 {
		return nil
	}

	// Array of token types per column
	tokens := make([]TokenType, maxCol)
	priorities := make([]int, maxCol)

	// Apply spans (higher priority tokens win)
	for _, s := range spans {
		p := tokenPriority(s.Token)
		for col := s.StartCol; col < s.EndCol && col < maxCol; col++ {
			if p > priorities[col] {
				tokens[col] = s.Token
				priorities[col] = p
			}
		}
	}

	// Convert back to spans
	var result []Span
	var current *Span

	for col := 0; col < maxCol; col++ {
		token := tokens[col]
		if token == TokenNone {
			if current != nil {
				current.EndCol = col
				result = append(result, *current)
				current = nil
			}
			continue
		}

		if current == nil {
			current = &Span{StartCol: col, Token: token}
		} else if current.Token != token {
			current.EndCol = col
			result = append(result, *current)
			current = &Span{StartCol: col, Token: token}
		}
	}

	if current != nil {
		current.EndCol = maxCol
		result = append(result, *current)
	}

	return result
}
