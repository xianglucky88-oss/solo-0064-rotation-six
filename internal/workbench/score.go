package workbench

func (m *match) award(winner string) {
	m.awardPoint(winner)
	m.sideout(winner)
}

// awardPoint only updates the score and the match-ending flag. The ordinary
// format immediately follows it with a side-out rotation; the youth three-ball
// format defers rotation to the end of a whole three-ball group.
func (m *match) awardPoint(winner string) {
	if winner == "home" {
		m.home++
	} else {
		m.away++
	}
	if max(m.home, m.away) >= m.target && (m.home-m.away >= 2 || m.away-m.home >= 2 || max(m.home, m.away) == m.target+5) {
		m.winner = winner
	}
}
