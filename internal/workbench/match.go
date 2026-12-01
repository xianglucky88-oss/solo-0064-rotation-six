package workbench

import "math/rand"

type match struct {
	target, home, away, swaps int
	server, winner            string
	players                   []Player
	fatigue                   []int
	line, awayLine            [6]int
	rallies                   []Rally
	rallyBase                 int
	random                    *rand.Rand
}

func newMatch(r request) *match {
	order := [6]int{0, 1, 2, 3, 4, 5}
	m := &match{target: r.Target, server: "home", players: r.Players, fatigue: make([]int, len(r.Players)), line: order, awayLine: order, rallies: []Rally{}, random: rand.New(rand.NewSource(r.Seed))}
	if r.Resume != nil {
		m.applyResume(r.Resume)
	}
	return m
}

// applyResume 用纸质记分卡核实后的盘点状态初始化比赛：比分、球权、
// 双方轮位与教练录入的体力。此前打过的球不重建，rallyBase 让接管后的
// 回合编号接在已打球场数之后。
func (m *match) applyResume(rs *Resume) {
	m.home = rs.Home
	m.away = rs.Away
	m.server = rs.Server
	m.line = rs.HomeLine
	m.awayLine = rs.AwayLine
	m.rallyBase = rs.RallyBase
	if len(rs.Fatigue) == len(m.fatigue) {
		copy(m.fatigue, rs.Fatigue)
	}
}
