package game

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type InputRow struct {
	textinput.Model
	handleSubmitCallback func(self *InputRow, input string) renderableError
	setErrorCallback     func(err renderableError) renderableError
}

func NewInputRow(handleSubmitCallback func(self *InputRow, input string) renderableError, setErrorCallback func(err renderableError) renderableError) *InputRow {
	ir := &InputRow{
		Model:                textinput.New(),
		handleSubmitCallback: handleSubmitCallback,
		setErrorCallback:     setErrorCallback,
	}

	ir.CharLimit = 5
	ir.Focus()
	return ir
}

func (i InputRow) Update(msg tea.Msg) (InputRow, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			// handle submit
			err := i.handleSubmitCallback(&i, i.Value())
			if err == nil {
				i.Reset()
				return i, nil
			} // else show error in the error box
		default:
			i.setErrorCallback(nil)
			ti, cmd := i.Model.Update(msg)
			return i.wrap(ti), cmd
		}
	default:
		ti, cmd := i.Model.Update(msg)
		return i.wrap(ti), cmd
	}

	return i, nil
}

func (i InputRow) wrap(model textinput.Model) InputRow {
	i.Model = model
	return i
}
