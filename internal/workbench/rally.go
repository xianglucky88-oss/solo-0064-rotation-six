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

// play runs one ball for the single-player simulator. The home side's action
// supplies all of its tactics; the away side keeps its automatic choices.
func (m *match) play(a Action) Rally {
	home := Tactics{Receive: a.Receive, Attack: a.Attack, Block: a.Block}
	return m.playBall(home, m.autoTactics())
}

// playBall runs one ball from the frozen tactics of both sides. Only the
// serving side's Block and the receiving side's Receive/Attack are used; the
// engine reads the current server to decide which is which.
func (m *match) playBall(home, away Tactics) Rally {
	server := m.server
	homeReceives := server == "away"
	receiveTeam := "home"
	if !homeReceives {
		receiveTeam = "away"
	}
	pressure := m.servingPressure()
	var pass float64
	if homeReceives {
		pass = m.homeReceive(home, pressure)
	} else {
		pass = m.awayReceive(away, pressure)
	}
	style, blockTactic, attackHome := away.Attack, home.Block, false
	if homeReceives {
		style, blockTactic, attackHome = home.Attack, away.Block, true
	}
	winner, reason := server, "拦防转得分"
	roll := m.random.Float64()
	switch {
	case pass < .145:
		reason = "发球直接得分"
	case roll < limit(m.attackChance(style, m.set(pass, attackHome), attackHome)-m.block(blockTactic, style, !homeReceives)):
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
	return Rally{len(m.rallies) + 1, m.home, m.away, server, pass, style, reason, winner}
}
