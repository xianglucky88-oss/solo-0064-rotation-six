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
	// Youth three-ball metadata. These stay empty (and omitted from JSON)
	// for the ordinary format so old replays keep their exact shape.
	Group        int    `json:"group,omitempty"`
	Stage        string `json:"stage,omitempty"`
	FeedTo       string `json:"feedTo,omitempty"`
	SwapRejected bool   `json:"swapRejected,omitempty"`
}

func (m *match) play(a Action) Rally {
	return m.playBall(a, true)
}

// playOfficial is the youth-format official serve ball. It runs the exact
// same simulation and primary-RNG calls as the ordinary per-rally path, but
// scoring does not trigger the immediate side-out rotation: the youth format
// rotates once at the end of each completed three-ball group.
func (m *match) playOfficial(a Action) Rally {
	return m.playBall(a, false)
}

func (m *match) playBall(a Action, withSideout bool) Rally {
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
	if withSideout {
		m.award(winner)
	} else {
		m.awardPoint(winner)
	}
	return Rally{
		Number: len(m.rallies) + 1,
		Home:   m.home,
		Away:   m.away,
		Server: server,
		Pass:   pass,
		Attack: style,
		Reason: reason,
		Winner: winner,
	}
}
