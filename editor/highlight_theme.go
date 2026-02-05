package editor

import "github.com/charmbracelet/lipgloss"

// Gruvbox Dark color palette (true color hex values)
const (
	gruvboxFg     = "#ebdbb2"
	gruvboxRed    = "#fb4934"
	gruvboxGreen  = "#b8bb26"
	gruvboxYellow = "#fabd2f"
	gruvboxBlue   = "#83a598"
	gruvboxPurple = "#d3869b"
	gruvboxAqua   = "#8ec07c"
	gruvboxOrange = "#fe8019"
	gruvboxGray   = "#928374"
)

// TokenStyles maps token types to lipgloss styles using Gruvbox colors.
var TokenStyles = map[TokenType]lipgloss.Style{
	TokenKeyword:     lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxOrange)),
	TokenString:      lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxGreen)),
	TokenNumber:      lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxPurple)),
	TokenComment:     lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxGray)),
	TokenFunction:    lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxAqua)),
	TokenVariable:    lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxFg)),
	TokenTypeName:    lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxYellow)),
	TokenOperator:    lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxFg)),
	TokenPunctuation: lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxFg)),
	TokenConstant:    lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxPurple)),
	TokenProperty:    lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxBlue)),
	TokenNamespace:   lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxYellow)),
	TokenBuiltin:     lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxBlue)),
	TokenError:       lipgloss.NewStyle().Foreground(lipgloss.Color(gruvboxRed)),
}

// GetTokenStyle returns the style for a token type.
func GetTokenStyle(token TokenType) lipgloss.Style {
	if style, ok := TokenStyles[token]; ok {
		return style
	}
	return lipgloss.NewStyle()
}
