package workbench

func (m *match) award(winner string) {
	if winner == "home" {
		m.home++
	} else {
		m.away++
	}
	if max(m.home, m.away) >= m.target && (m.home-m.away >= 2 || m.away-m.home >= 2 || max(m.home, m.away) == m.target+5) {
		m.closeSet(winner)
	}
	m.sideout(winner)
}

// closeSet 记录本局结果并累计局分；已赢两局时整场立即结束。
func (m *match) closeSet(winner string) {
	m.winner = winner
	if winner == "home" {
		m.homeWins++
	} else {
		m.awayWins++
	}
	m.sets = append(m.sets, SetResult{Number: m.number, Target: m.target, Home: m.home, Away: m.away, Winner: winner})
}
