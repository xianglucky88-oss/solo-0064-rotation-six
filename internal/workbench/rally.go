package workbench

type Rally struct {
	Number int         `json:"number"`
	Home   int         `json:"home"`
	Away   int         `json:"away"`
	Server string      `json:"server"`
	Pass   float64     `json:"pass"`
	Attack string      `json:"attack"`
	Reason string      `json:"reason"`
	Winner string      `json:"winner"`
	Scout  *ScoutTrace `json:"scout,omitempty"`
}

func (m *match) play(a Action) Rally {
	server := m.server
	homeReceives := server == "away"
	receiveTeam := "home"
	if !homeReceives {
		receiveTeam = "away"
	}

	// 观察打法：在本球任何随机抽样之前，仅凭已完成回合定下本球的客队决策。
	// 拦防重点与客队进攻选路都不读取本球 Action，因此不会看到本球实际攻路后再改。
	var scoutTrace *ScoutTrace
	awayBlockTactic := "read"
	scoutAwayAttack := ""
	if m.mode == awayModeScout {
		ball := len(m.rallies) + 1
		if homeReceives {
			// 客队发球、主队接发进攻：客队按观察到的主队实际攻路定拦网重点。
			scoutTrace = m.blockScoutTrace(ball)
			awayBlockTactic = scoutTrace.Tactic
		} else {
			// 主队发球、客队接发进攻：客队避开屡次被主队拦住的攻路。
			scoutTrace = m.attackScoutTrace(ball)
			scoutAwayAttack = scoutTrace.Choice
		}
	}

	pressure := m.servingPressure()
	pass := m.receive(a, pressure)
	style := a.Attack
	if !homeReceives {
		if m.mode == awayModeScout {
			style = scoutAwayAttack
		} else {
			style = m.visitingAttack()
		}
	}
	winner, reason := server, rallyReasonBlock
	roll := m.random.Float64()
	switch {
	case pass < .145:
		reason = rallyReasonAce
	case roll < limit(m.attackChance(style, m.set(pass, homeReceives), homeReceives)-m.block(a.Block, awayBlockTactic, style, !homeReceives)):
		winner, reason = receiveTeam, rallyReasonAttack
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
	return Rally{
		Number: len(m.rallies) + 1,
		Home:   m.home,
		Away:   m.away,
		Server: server,
		Pass:   pass,
		Attack: style,
		Reason: reason,
		Winner: winner,
		Scout:  scoutTrace,
	}
}
