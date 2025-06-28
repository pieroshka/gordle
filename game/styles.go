package game

import "github.com/charmbracelet/lipgloss"

var (
	errorColor = lipgloss.Color("196")

	defaultKeyboardBackgroundColor          = lipgloss.Color("")
	keyInSolutionKeyboardBackgroundColor    = lipgloss.Color("4")   // 39
	keyGuessedMissedKeyboardBackgroundColor = lipgloss.Color("238") // dark grey: 236

	tableCellYellow = lipgloss.Color("220")
	tableCellGreen  = lipgloss.Color("10")
)
