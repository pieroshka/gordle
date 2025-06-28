package game

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type keyboard struct{}

func (k keyboard) RenderRaw(guessed []string, solution Solution) string {
	qwertyRows := [][]string{
		{"Q", "W", "E", "R", "T", "Y", "U", "I", "O", "P"},
		{"A", "S", "D", "F", "G", "H", "J", "K", "L"},
		{"Z", "X", "C", "V", "B", "N", "M"},
	}

	var b strings.Builder
	for i, row := range qwertyRows {
		b.WriteString(strings.Repeat(" ", i/2)) // if x2 here, the last row is offset to the right a lil

		for _, kk := range row {
			b.WriteString(k.getKeyStyle(kk, guessed, solution).Render(kk))
			b.WriteString(" ")
		}

		b.WriteString("\n")
	}

	return b.String()
}

func (k keyboard) getKeyStyle(key string, guessed []string, solution Solution) lipgloss.Style {
	backgroundColor := defaultKeyboardBackgroundColor

	// if was used and is not in solution
	guesses := strings.Builder{}
	for _, line := range guessed {
		guesses.WriteString(line)
	}

	keyInGuessed := strings.Contains(strings.ToLower(guesses.String()), strings.ToLower(key))
	keyInSolution := strings.Contains(strings.ToLower(string(solution)), strings.ToLower(key))

	if keyInGuessed {
		if keyInSolution {
			backgroundColor = keyInSolutionKeyboardBackgroundColor
		} else {
			backgroundColor = keyGuessedMissedKeyboardBackgroundColor
		}
	}

	return lipgloss.NewStyle().
		Padding(0, 1).
		Background(backgroundColor) // .
	// Bold(keyInGuessed && keyInSolution)
}
