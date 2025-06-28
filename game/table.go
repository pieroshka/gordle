package game

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

type _table struct{}

func (t _table) renderRawBoard(guesses []string, input string) [][]string {
	board := make([][]string, 0, 6)
	for _, guess := range guesses {
		board = append(board, func() []string {
			chars := []rune(guess)
			var result []string
			for _, r := range chars {
				result = append(result, string(r))
			}
			for len(result) < 5 {
				result = append(result, "")
			}
			return result
		}())
	}

	board = append(board, func() []string {
		chars := []rune(input)
		var result []string
		for _, r := range chars {
			result = append(result, string(r))
		}
		for len(result) < 5 {
			result = append(result, " ")
		}
		return result
	}())

	for range 5 - len(guesses) {
		board = append(board, []string{" ", " ", " ", " ", " "})
	}

	return board
}

func (t _table) getLipglossTable(guesses []string, solution Solution, input string) *table.Table {
	rows := t.renderRawBoard(guesses, input)

	return table.New().
		Border(lipgloss.RoundedBorder()).
		BorderRow(true).
		BorderColumn(true).
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			s := lipgloss.NewStyle().Padding(0, 1)
			solutionLower := strings.ToLower(string(solution))
			keyLower := strings.ToLower(rows[row][col])

			if row < len(guesses) {
				if solutionLower[col] == keyLower[0] {
					s = s.Background(tableCellGreen)
				} else if strings.Contains(solutionLower, keyLower) {
					s = s.Background(tableCellYellow)
				}
			}

			return s
		})
}
