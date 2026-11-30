package workbench

func rotate(line *[6]int) { first := line[0]; copy(line[:], line[1:]); line[5] = first }
func (m *match) sideout(winner string) {
	if winner == m.server {
		return
	}
	if winner == "home" {
		rotate(&m.line)
	} else {
		rotate(&m.awayLine)
	}
	m.server = winner
}
