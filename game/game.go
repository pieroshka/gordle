package game

import (
	"fmt"
	"os"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/pieroshka/gordle/words"
)

type Solution string

var _ tea.Model = (*Game)(nil)

type Game struct {
	guessed  []string
	input    inputRow
	solution Solution

	err renderableError
}

func NewGame() *Game {
	g := &Game{
		guessed: []string{
			"guess",
			"hells",
		},
		solution: Solution("hello"),
	}

	g.input = NewInputRow(g.handleSumbit, g.setError)
	g.input.Focus()
	g.input.CharLimit = 5
	return g
}

func (g *Game) Init() tea.Cmd {
	return nil
}

func (g *Game) View() string {
	doc := strings.Builder{}

	doc.WriteString(lipgloss.JoinHorizontal(
		lipgloss.Bottom,
		_table{}.getLipglossTable(g.guessed, g.solution, g.input.Value()).Render(),
		lipgloss.NewStyle().
			Align(lipgloss.Center).
			Foreground(errorColor).
			Width(3).
			Render(errorbox{}.RenderRaw(g.err)),
		lipgloss.NewStyle().
			Align(lipgloss.Center).
			Padding(0, 1).
			Render(keyboard{}.RenderRaw(g.guessed, g.solution)),
	))

	return doc.String()
}

func (g *Game) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			os.Exit(0)
		}
	case tea.WindowSizeMsg:
		// if less than minimum, show error
		// fmt.Println(msg)
	}

	var cmd tea.Cmd
	g.input, cmd = g.input.Update(msg)
	return g, cmd
}

func (g *Game) InitLoop() error {
	_, err := tea.NewProgram(g).Run()
	return err
}

func (g *Game) handleSumbit(input string) renderableError {
	idx := slices.IndexFunc(g.guessed, func(s string) bool {
		return strings.EqualFold(s, input)
	})

	if idx >= 0 {
		return g.setError(renderableErrorImpl{
			err: fmt.Errorf("input %q already submitted", input),
			meta: errorMetadata{
				line:           len(g.guessed),
				referencedLine: idx,
			},
		})
	}

	if len(input) != 5 {
		return g.setError(renderableErrorImpl{
			err: fmt.Errorf("input %q is too short", input),
			meta: errorMetadata{
				line:           len(g.guessed),
				referencedLine: -1,
			},
		})
	}

	if !words.New().Validate(input) {
		return g.setError(renderableErrorImpl{
			err: fmt.Errorf("input %q is not a valid word", input),
			meta: errorMetadata{
				line:           len(g.guessed),
				referencedLine: -1,
			},
		})
	}

	g.guessed = append(g.guessed, input)

	// start submit highlight animation
	if strings.EqualFold(input, string(g.solution)) {
		// handle victory
	}

	return g.setError(nil)
}

func (g *Game) setError(err renderableError) renderableError {
	g.err = err
	return err
}
