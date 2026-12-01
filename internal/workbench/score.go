package workbench

// matchDecided 与 award 中的原判胜条件完全一致：先到目标分且领先两分，
// 或打到目标分加五的封顶分即结束。恢复推理与接管校验共用此判定。
func matchDecided(target, home, away int) bool {
	high := max(home, away)
	return high >= target && (home-away >= 2 || away-home >= 2 || high == target+5)
}

func (m *match) award(winner string) {
	if winner == "home" {
		m.home++
	} else {
		m.away++
	}
	if matchDecided(m.target, m.home, m.away) {
		m.winner = winner
	}
	m.sideout(winner)
}
