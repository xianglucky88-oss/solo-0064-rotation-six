package workbench

type Rally struct {
	Number int     `json:"number"`
	Home   int     `json:"home"`
	Away   int     `json:"away"`
	Server string  `json:"server"`
	Pass   float64 `json:"pass"`
	Attack string  `json:"attack"`
	Reason string  `json:"reason"`
	Winner string  `json:"winner"`
}

func (m *match) play(a Action) Rally {
	server := m.server
	homeReceives := server == "away"
	receiveTeam := "home"
	if !homeReceives {
		receiveTeam = "away"
	}
	pressure := m.servingPressure()
	pass := m.receive(a, pressure)
	style := a.Attack
	if !homeReceives {
		style = m.visitingAttack()
	}
	winner, reason := server, "拦防转得分"
	roll := m.random.Float64()
	switch {
	case pass < .145:
		reason = "发球直接得分"
	case roll < limit(m.attackChance(style, m.set(pass, homeReceives), homeReceives)-m.block(a.Block, style, !homeReceives)):
		winner, reason = receiveTeam, "一攻得分"
	}
	switch {
	case pass < .145 && !homeReceives:
		m.work(m.line[0], 1)
	case pass < .145:
		m.work(m.line[4], 1)
	case homeReceives:
		m.work(m.line[attackSlot(style)], 2)
	default:
		m.work(m.line[2], 2)
	}
	m.award(winner)
	return Rally{Number: m.rallyBase + len(m.rallies) + 1, Home: m.home, Away: m.away, Server: server, Pass: pass, Attack: style, Reason: reason, Winner: winner}
}
