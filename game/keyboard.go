package game

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Keyboard struct{}

func (k Keyboard) RenderRaw(guessed []string, solution Solution) string {
	keyboardRows := [][]string{
		{"Q", "W", "E", "R", "T", "Y", "U", "I", "O", "P"},
		{"A", "S", "D", "F", "G", "H", "J", "K", "L"},
		{"Z", "X", "C", "V", "B", "N", "M"},
	}

	var b strings.Builder
	for idx, row := range keyboardRows {
		b.WriteString(strings.Repeat(" ", idx/2)) // if x2 here, the last row is offset to the right a lil

		for _, letter := range row {
			b.WriteString(k.getKeyStyle(letter, guessed, solution).Render(letter))
			b.WriteString(" ")
		}

		if idx < len(keyboardRows)-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func (k Keyboard) getKeyStyle(key string, guessed []string, solution Solution) lipgloss.Style {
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
		Background(backgroundColor)
}
