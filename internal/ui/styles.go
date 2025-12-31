package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Color palette
var (
	ColorPrimary   = lipgloss.Color("#FF6B9D") // Pink
	ColorSecondary = lipgloss.Color("#C792EA") // Purple
	ColorSuccess   = lipgloss.Color("#C3E88D") // Green
	ColorInfo      = lipgloss.Color("#82AAFF") // Blue
	ColorWarning   = lipgloss.Color("#FFCB6B") // Yellow
	ColorDanger    = lipgloss.Color("#F07178") // Red
	ColorMuted     = lipgloss.Color("#697098") // Gray
	ColorBright    = lipgloss.Color("#FFFFFF") // White

	// Type colors
	ColorAnime  = lipgloss.Color("#FF6B9D") // Pink
	ColorBook   = lipgloss.Color("#C3E88D") // Green
	ColorGame   = lipgloss.Color("#82AAFF") // Blue
	ColorMovie  = lipgloss.Color("#FFCB6B") // Yellow
	ColorSeries = lipgloss.Color("#C792EA") // Purple
	ColorManga  = lipgloss.Color("#F07178") // Red
)

// Title styles
var (
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			MarginTop(1).
			MarginBottom(1)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Italic(true)

	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorBright).
			Background(ColorPrimary).
			Padding(0, 2)
)

// Box styles
var (
	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary).
			Padding(1, 2).
			MarginTop(1).
			MarginBottom(1)

	ItemBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(ColorMuted).
			Padding(0, 1)

	ProgressBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.DoubleBorder()).
				BorderForeground(ColorInfo).
				Padding(1, 2).
				MarginTop(1)
)

// Text styles
var (
	BoldStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorBright)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorSuccess).
			Bold(true)

	InfoStyle = lipgloss.NewStyle().
			Foreground(ColorInfo)

	WarningStyle = lipgloss.NewStyle().
			Foreground(ColorWarning)

	DangerStyle = lipgloss.NewStyle().
			Foreground(ColorDanger)

	MutedStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			Italic(true)

	IDStyle = lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true)
)

// Status styles
var (
	StatusPlayingStyle = lipgloss.NewStyle().
				Foreground(ColorSuccess).
				Bold(true)

	StatusWatchingStyle = lipgloss.NewStyle().
				Foreground(ColorInfo).
				Bold(true)

	StatusReadingStyle = lipgloss.NewStyle().
				Foreground(ColorAnime).
				Bold(true)

	StatusBacklogStyle = lipgloss.NewStyle().
				Foreground(ColorMuted)

	StatusCompletedStyle = lipgloss.NewStyle().
				Foreground(ColorSuccess).
				Bold(true)

	StatusAbandonedStyle = lipgloss.NewStyle().
				Foreground(ColorDanger)
)

// List item style
var (
	ListItemStyle = lipgloss.NewStyle().
			PaddingLeft(1).
			MarginBottom(0)

	ListItemActiveStyle = lipgloss.NewStyle().
				PaddingLeft(1).
				Background(ColorPrimary).
				Foreground(ColorBright).
				Bold(true)
)

// Separator
var (
	SeparatorStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	SeparatorHeavyStyle = lipgloss.NewStyle().
				Foreground(ColorPrimary).
				Bold(true)
)

// Helper functions
func Separator(char string, length int) string {
	s := ""
	for i := 0; i < length; i++ {
		s += char
	}
	return SeparatorStyle.Render(s)
}

func SeparatorHeavy(char string, length int) string {
	s := ""
	for i := 0; i < length; i++ {
		s += char
	}
	return SeparatorHeavyStyle.Render(s)
}

func GetTypeColor(itemType string) lipgloss.Color {
	switch itemType {
	case "anime":
		return ColorAnime
	case "book":
		return ColorBook
	case "game":
		return ColorGame
	case "movie":
		return ColorMovie
	case "series":
		return ColorSeries
	case "manga":
		return ColorManga
	default:
		return ColorMuted
	}
}

func GetTypeStyle(itemType string) lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(GetTypeColor(itemType)).
		Bold(true)
}

// WrapText wraps text to fit within a maximum line width
func WrapText(text string, maxWidth int, indent string) string {
	if text == "" {
		return ""
	}

	words := strings.Fields(text)
	if len(words) == 0 {
		return ""
	}

	var lines []string
	var currentLine string

	for _, word := range words {
		// Check if adding this word would exceed the max width
		testLine := currentLine
		if testLine != "" {
			testLine += " " + word
		} else {
			testLine = word
		}

		// Account for indent in width calculation
		effectiveWidth := len(testLine) + len(indent)

		if effectiveWidth <= maxWidth {
			currentLine = testLine
		} else {
			// Line would be too long, save current line and start new one
			if currentLine != "" {
				lines = append(lines, currentLine)
			}
			currentLine = word
		}
	}

	// Don't forget the last line
	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	// Join lines with indent
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n" + indent
		}
		result += line
	}

	return result
}
