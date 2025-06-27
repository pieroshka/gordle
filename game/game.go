package game

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Solution string

var _ tea.Model = (*Game)(nil)

type Game struct {
	guessed  []string
	input    textinput.Model
	solution Solution
}

func NewGame() Game {
	g := Game{
		guessed: []string{
			"guess",
			"helxo",
		},
		solution: Solution("hello"),
		input:    textinput.New(),
	}

	g.input.Focus()
	g.input.CharLimit = 5
	return g
}

func (g Game) Init() tea.Cmd {
	return nil
}

func (g Game) View() string {
	doc := strings.Builder{}

	doc.WriteString(lipgloss.JoinHorizontal(
		lipgloss.Bottom,
		_table.getLipglossTable(_table{}, g.guessed, g.solution, g.input.Value()).Render(),
		lipgloss.NewStyle().
			Align(lipgloss.Center).
			// Padding(0, 1).
			Height(1).
			Width(3).
			Render(feedback{}.RenderRaw()),
		lipgloss.NewStyle().
			Align(lipgloss.Center).
			Padding(0, 1).
			Height(1).
			Width(48).
			Render(keyboard{}.RenderRaw(g.guessed, g.solution)),
	))

	return doc.String()
}

func (g Game) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tea.WindowSizeMsg:
		// if less than minimum, show error
		// fmt.Println(msg)
	}

	var cmd tea.Cmd
	g.input, cmd = g.input.Update(msg)
	return g, cmd
}

func (g Game) InitLoop() error {
	_, err := tea.NewProgram(g).Run()
	return err
}
