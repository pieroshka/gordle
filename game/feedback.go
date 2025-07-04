package game

import "strings"

type Errorbox struct{}

type errorMetadata struct {
	line           int
	referencedLine int
	info           string
}
type renderableError interface {
	error
	GetMeta() errorMetadata
}

type renderableErrorImpl struct {
	err  error
	meta errorMetadata
}

func (r renderableErrorImpl) Error() string {
	return r.err.Error()
}

func (r renderableErrorImpl) GetMeta() errorMetadata {
	return r.meta
}

func (f Errorbox) RenderRaw(err renderableError) string {
	if err == nil {
		return ""
	}

	meta := err.GetMeta()
	sb := strings.Builder{}
	if meta.referencedLine >= 0 {
		sb.WriteString(" ←╮\n")
		verticalLines := 1 + 2*(meta.line-meta.referencedLine-1)
		for range verticalLines {
			sb.WriteString("  │\n")
		}
	}

	sb.WriteString("  ✗\n")

	for range 2 * (6 - meta.line - 1) {
		sb.WriteString("\n")
	}

	return sb.String()
}
