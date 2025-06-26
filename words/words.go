package words

import (
	_ "embed"
	"strings"
)

type words map[string]any

//go:embed resources/words.txt
var wordsRaw string

func New() words {
	out := make(map[string]any)
	for _, line := range strings.Split(wordsRaw, "\n") {
		lineStripped := strings.TrimSpace(line)
		if len(lineStripped) == 0 {
			continue
		}

		out[lineStripped] = true
	}

	return words(out)
}

func (w words) GetRandom() string {
	for word := range w {
		return word
	}

	return ""
}

func (w words) Validate(word string) bool {
	_, ok := w[word]
	return ok
}
