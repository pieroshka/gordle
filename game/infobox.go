package game

import (
	"fmt"
	"strings"

	"github.com/common-nighthawk/go-figure"
)

type Infobox struct {
	displayMsg string
}

func (i *Infobox) SetVictoryMsg() {
	var sb strings.Builder
	sb.WriteString(padMessage(figure.NewFigure("You win!", "rectangles", true).String()))
	sb.WriteByte('\n')
	sb.WriteString("press q to quit")
	i.SetDisplayMsg(sb.String())
}

func (i *Infobox) SetLossMsg() {
	var sb strings.Builder
	sb.WriteString(padMessage(figure.NewFigure("You lose", "rectangles", true).String()))
	sb.WriteByte('\n')
	sb.WriteString("press q to quit")
	i.SetDisplayMsg(sb.String())
}

func (i *Infobox) SetDisplayMsg(m string) {
	i.displayMsg = m
}

func (i Infobox) Render() string {
	return i.displayMsg
}

func padMessage(msg string) string {
	var longest int
	msgSplit := strings.Split(msg, "\n")
	for _, line := range msgSplit {
		l := len(line)
		if longest < l {
			longest = l
		}
	}

	for idx, line := range msgSplit {
		l := len(line)
		if l < longest {
			msgSplit[idx] = fmt.Sprintf("%s%s", line, strings.Repeat(" ", longest-len(line)))
		}
	}

	return strings.Join(msgSplit, "\n")
}
