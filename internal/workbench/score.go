package workbench

func (m *match) award(winner string) {
	if winner == "home" {
		m.home++
	} else {
		m.away++
	}
	if max(m.home, m.away) >= m.target && (m.home-m.away >= 2 || m.away-m.home >= 2 || max(m.home, m.away) == m.target+5) {
		m.winner = winner
		m.endReason = EndReasonScore
	}
	m.sideout(winner)
}
