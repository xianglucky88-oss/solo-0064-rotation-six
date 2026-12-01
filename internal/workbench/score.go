package workbench

// decided reports whether a score already satisfies the original win rule:
// target reached with a two-point lead, or the absolute cap of target + 5.
func decided(home, away, target int) bool {
	if max(home, away) < target {
		return false
	}
	return home-away >= 2 || away-home >= 2 || max(home, away) == target+5
}

func (m *match) award(winner string) {
	if winner == "home" {
		m.home++
	} else {
		m.away++
	}
	if decided(m.home, m.away, m.target) {
		m.winner = winner
	}
	m.sideout(winner)
}
