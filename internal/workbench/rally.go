package workbench

type Rally struct {
	Number int           `json:"number"`
	Home   int           `json:"home"`
	Away   int           `json:"away"`
	Server string        `json:"server"`
	Pass   float64       `json:"pass"`
	Attack string        `json:"attack"`
	Reason string        `json:"reason"`
	Winner string        `json:"winner"`
	Screen *ScreenReport `json:"screen,omitempty"`
}

// ScreenReport 记录一次发球掩护的判定细节，供逐球记录和回放核对。
type ScreenReport struct {
	Receiver string   `json:"receiver"` // 指定的接球人
	Eye      float64  `json:"eye"`      // 锁定的眼位
	EyeLo    float64  `json:"eyeLo"`
	EyeHi    float64  `json:"eyeHi"`
	HitBlock []string `json:"hitBlock"` // 击球刻由谁遮挡
	NetBlock []string `json:"netBlock"` // 过网刻由谁遮挡
	Start    float64  `json:"start"`    // 实际起跑时刻
	Foul     bool     `json:"foul"`     // 掩护犯规
	Late     bool     `json:"late"`     // 接球迟到
}

func (m *match) play(a Action) Rally {
	if a.Screen != nil {
		return m.playScreen(a)
	}
	return m.finish(a, m.receive(a, m.servingPressure()), nil)
}

// playScreen 处理带发球掩护的一球：先判掩护犯规与接球是否及时，判罚后不打一传和一攻。
func (m *match) playScreen(a Action) Rally {
	server := m.server
	receiveTeam := "home"
	if server == "home" {
		receiveTeam = "away"
	}
	pressure := m.servingPressure()
	setup, recvGrade, recvName := m.buildScreen(a.Screen)
	var manual *float64
	if server == "away" {
		manual = a.Screen.Eye // 只有主队接发时才用主队手选的眼位
	}
	eye := setup.lockEye(manual)
	hitBlock, netBlock := setup.foul(eye)
	start := setup.start(eye)
	report := &ScreenReport{recvName, eye, setup.lo, setup.hi, hitBlock, netBlock, start, false, false}
	number := len(m.rallies) + 1
	if len(hitBlock) > 0 && len(netBlock) > 0 {
		report.Foul = true
		m.award(receiveTeam)
		return Rally{number, m.home, m.away, server, 0, "", "掩护犯规", receiveTeam, report}
	}
	if start > setup.deadline+1e-9 {
		report.Late = true
		m.award(server)
		return Rally{number, m.home, m.away, server, 0, "", "接球迟到", server, report}
	}
	pass := limit(.5 + recvGrade*.55 - pressure*.55 + (m.random.Float64()-.5)*.46)
	return m.finish(a, pass, report)
}

// finish 是一传之后的公共流程：二传、进攻、拦网与记分。
func (m *match) finish(a Action, pass float64, report *ScreenReport) Rally {
	server := m.server
	homeReceives := server == "away"
	receiveTeam := "home"
	if !homeReceives {
		receiveTeam = "away"
	}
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
	return Rally{len(m.rallies) + 1, m.home, m.away, server, pass, style, reason, winner, report}
}
