package editor

import (
	_ "embed"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/c"
	"github.com/smacker/go-tree-sitter/cpp"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/python"
	"github.com/smacker/go-tree-sitter/rust"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

//go:embed queries/go.scm
var goHighlightsQuery string

//go:embed queries/python.scm
var pythonHighlightsQuery string

//go:embed queries/javascript.scm
var jsHighlightsQuery string

//go:embed queries/typescript.scm
var tsHighlightsQuery string

//go:embed queries/rust.scm
var rustHighlightsQuery string

//go:embed queries/c.scm
var cHighlightsQuery string

//go:embed queries/cpp.scm
var cppHighlightsQuery string

// LangInfo holds language configuration.
type LangInfo struct {
	Name     string
	Language func() *sitter.Language
	Query    string
}

// langRegistry maps file extensions to language info.
var langRegistry = map[string]*LangInfo{
	".go": {Name: "go", Language: golang.GetLanguage, Query: goHighlightsQuery},

	".py":  {Name: "python", Language: python.GetLanguage, Query: pythonHighlightsQuery},
	".pyw": {Name: "python", Language: python.GetLanguage, Query: pythonHighlightsQuery},

	".js":  {Name: "javascript", Language: javascript.GetLanguage, Query: jsHighlightsQuery},
	".jsx": {Name: "javascript", Language: javascript.GetLanguage, Query: jsHighlightsQuery},
	".mjs": {Name: "javascript", Language: javascript.GetLanguage, Query: jsHighlightsQuery},

	".ts":  {Name: "typescript", Language: typescript.GetLanguage, Query: tsHighlightsQuery},
	".tsx": {Name: "typescript", Language: typescript.GetLanguage, Query: tsHighlightsQuery},
	".mts": {Name: "typescript", Language: typescript.GetLanguage, Query: tsHighlightsQuery},

	".rs": {Name: "rust", Language: rust.GetLanguage, Query: rustHighlightsQuery},

	".c": {Name: "c", Language: c.GetLanguage, Query: cHighlightsQuery},
	".h": {Name: "c", Language: c.GetLanguage, Query: cHighlightsQuery},

	".cpp": {Name: "cpp", Language: cpp.GetLanguage, Query: cppHighlightsQuery},
	".cc":  {Name: "cpp", Language: cpp.GetLanguage, Query: cppHighlightsQuery},
	".cxx": {Name: "cpp", Language: cpp.GetLanguage, Query: cppHighlightsQuery},
	".hpp": {Name: "cpp", Language: cpp.GetLanguage, Query: cppHighlightsQuery},
	".hxx": {Name: "cpp", Language: cpp.GetLanguage, Query: cppHighlightsQuery},
}

// GetLanguageForExtension returns language info for a file extension, or nil if not supported.
func GetLanguageForExtension(ext string) *LangInfo {
	ext = strings.ToLower(ext)
	return langRegistry[ext]
}

// GetLanguageByName returns language info by name, or nil if not found.
func GetLanguageByName(name string) *LangInfo {
	name = strings.ToLower(name)
	for _, info := range langRegistry {
		if info.Name == name {
			return info
		}
	}
	return nil
}

// SupportedExtensions returns all supported file extensions.
func SupportedExtensions() []string {
	exts := make([]string, 0, len(langRegistry))
	for ext := range langRegistry {
		exts = append(exts, ext)
	}
	return exts
}
