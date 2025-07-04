package words

import (
	_ "embed"
	"strings"
)

type words struct {
	validSolutions map[string]any
	validWords     map[string]any
}

//go:embed resources/valid_solutions.txt
var validSolutionsRaw string

//go:embed resources/valid_words.txt
var validWordsRaw string

func New() words {
	out := words{
		validSolutions: make(map[string]any),
		validWords:     make(map[string]any),
	}

	for _, line := range strings.Split(validSolutionsRaw, "\n") {
		lineStripped := strings.TrimSpace(line)
		if len(lineStripped) == 0 {
			continue
		}

		out.validSolutions[lineStripped] = true
	}

	for _, line := range strings.Split(validWordsRaw, "\n") {
		lineStripped := strings.TrimSpace(line)
		if len(lineStripped) == 0 {
			continue
		}

		out.validWords[lineStripped] = true
	}

	return words(out)
}

func (w words) GetRandom() string {
	for word := range w.validSolutions {
		return word
	}

	return ""
}

func (w words) Validate(word string) bool {
	_, ok := w.validWords[word]
	return ok
}
