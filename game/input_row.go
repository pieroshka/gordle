package game

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type inputRow struct {
	textinput.Model
	handleSubmitCallback func(input string) renderableError
	setErrorCallback     func(err renderableError) renderableError
}

func NewInputRow(handleSubmitCallback func(input string) renderableError, setErrorCallback func(err renderableError) renderableError) inputRow {
	return inputRow{
		Model:                textinput.New(),
		handleSubmitCallback: handleSubmitCallback,
		setErrorCallback:     setErrorCallback,
	}
}

func (i inputRow) Update(msg tea.Msg) (inputRow, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			// handle submit
			err := i.handleSubmitCallback(i.Value())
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

func (i inputRow) wrap(model textinput.Model) inputRow {
	i.Model = model
	return i
}
