package game

import "strings"

type feedback struct{}

func (f feedback) RenderRaw() string {
	// ☑ -- ✓
	// ☒ -- ✗
	// ↰
	// |

	lastEqual := 0
	currentTurn := 3
	verticalLines := 1 + 2*(currentTurn-lastEqual-1)

	sb := strings.Builder{}
	sb.WriteString(" ←╮\n")

	for range verticalLines {
		sb.WriteString("  │\n")
	}

	sb.WriteString("  ✗\n")

	for range 2 * (6 - currentTurn - 1) {
		sb.WriteString("\n")
	}

	return sb.String()

}
