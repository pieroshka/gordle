package game

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/pieroshka/gordle/words"
)

type Solution string

var _ tea.Model = (*Game)(nil)

type Game struct {
	guessed        []string
	solution       Solution
	gameOver       bool
	quitting       bool
	windowTooSmall bool

	table    Table
	input    *InputRow
	errorbox Errorbox
	infobox  Infobox
	keyboard Keyboard

	err renderableError
}

func NewGame() *Game {
	g := &Game{
		guessed:  []string{},
		solution: Solution(words.New().GetRandom()),
	}
	g.input = NewInputRow(g.handleSumbit, g.setError)
	return g
}

func (g *Game) Init() tea.Cmd {
	return nil
}

func (g *Game) View() string {

	if g.windowTooSmall {
		return "window too small"
	}

	var sb strings.Builder

	sb.WriteString(lipgloss.JoinHorizontal(
		lipgloss.Bottom,
		g.table.
			getLipglossTable(g.guessed, g.solution, g.input.Value()).
			Render(),
		lipgloss.NewStyle().
			Align(lipgloss.Left).
			Foreground(errorColor).
			Width(5).
			Render(g.errorbox.RenderRaw(g.err)),
		lipgloss.JoinVertical(
			lipgloss.Center,
			lipgloss.NewStyle().
				Align(lipgloss.Center).
				Height(6).
				Width(40).
				// Border(lipgloss.RoundedBorder()).
				Render(g.infobox.Render()),
			lipgloss.NewStyle().
				Align(lipgloss.Center).
				Border(lipgloss.RoundedBorder()).
				Render(g.keyboard.RenderRaw(g.guessed, g.solution)),
		),
	))

	if g.quitting {
		sb.WriteString("\n")
	}

	return sb.String()
}

func (g *Game) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if (g.gameOver && msg.String() == "q") || msg.String() == "ctrl+c" {
			g.quitting = true
			return g, tea.Quit
		}
	case tea.WindowSizeMsg:
		g.windowTooSmall = msg.Height < 13 || msg.Width < 69
	}
	var cmd tea.Cmd
	*g.input, cmd = g.input.Update(msg)
	return g, cmd
}

func (g *Game) InitLoop() error {
	_, err := tea.NewProgram(g).Run()
	return err
}

func (g *Game) handleSumbit(ir *InputRow, input string) renderableError {
	if g.gameOver {
		return nil
	}

	idx := slices.IndexFunc(g.guessed, func(s string) bool {
		return strings.EqualFold(s, input)
	})

	if idx >= 0 {
		return g.setError(renderableErrorImpl{
			err: fmt.Errorf("input %q already submitted", input),
			meta: errorMetadata{
				line:           len(g.guessed),
				referencedLine: idx,
				info:           fmt.Sprintf("input %q already submitted", input),
			},
		})
	}

	if len(input) != 5 {
		return g.setError(renderableErrorImpl{
			err: fmt.Errorf("input %q is too short", input),
			meta: errorMetadata{
				line:           len(g.guessed),
				referencedLine: -1,
				info:           fmt.Sprintf("input %q is too short", input),
			},
		})
	}

	if !words.New().Validate(input) {
		return g.setError(renderableErrorImpl{
			err: fmt.Errorf("input %q is not a valid word", input),
			meta: errorMetadata{
				line:           len(g.guessed),
				referencedLine: -1,
				info:           fmt.Sprintf("input %q is not a valid word", input),
			},
		})
	}

	g.guessed = append(g.guessed, input)

	if strings.EqualFold(input, string(g.solution)) {
		g.handleVictory(ir)
		return g.setError(nil)
	}

	if len(g.guessed) == 6 {
		g.handleLoss(ir)
	}

	return g.setError(nil)
}

func (g *Game) setError(err renderableError) renderableError {
	if !g.gameOver {
		if err == nil {
			g.infobox.SetDisplayMsg("")
		} else {
			g.infobox.SetDisplayMsg(err.GetMeta().info)
		}
	}

	g.err = err
	return err
}

func (g *Game) handleVictory(ir *InputRow) {
	g.gameOver = true
	ir.Blur()
	g.infobox.SetVictoryMsg()
}

func (g *Game) handleLoss(ir *InputRow) {
	g.gameOver = true
	ir.Blur()
	g.infobox.SetLossMsg()
}
