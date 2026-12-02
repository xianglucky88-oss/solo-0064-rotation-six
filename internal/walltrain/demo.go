package walltrain

// Demo 返回与题面示例一致的初始训练台：
// 左右墙 0/4 米、网口 0.1–3.9 米、出手点 (2,-3)，
// 左墙有效段覆盖距网三分之一米处，拦网人覆盖网口 1–1.5 米。
func Demo() Session {
	return Session{
		Server: Away,
		Scenario: Scenario{
			LeftWall:     0,
			RightWall:    4,
			NetMouth:     [2]float64{0.1, 3.9},
			Release:      Point{X: 2, Y: -3},
			WallEnabled:  map[string]bool{"left": true, "right": true},
			LeftSegment:  [2]float64{0, 4},
			RightSegment: [2]float64{0, 4},
			Blockers: []Blocker{
				{Name: "拦网甲", Low: 1, High: 1.5},
			},
			Targets: []Target{
				{Kind: zonePoint, Points: []Point{{X: 1, Y: 1}}},
			},
		},
	}
}

// DemoSlanted 对应题面的斜线落区例子：落点只能在 (1,1)–(2.8,2) 的斜线上，
// 拦网人分别覆盖 1–1.5 米和 2.25–3 米，斜线两端被封但中间能打中。
func DemoSlanted() Session {
	s := Demo()
	s.Scenario.WallEnabled = map[string]bool{"left": false, "right": false}
	s.Scenario.Blockers = []Blocker{
		{Name: "拦网甲", Low: 1, High: 1.5},
		{Name: "拦网乙", Low: 2.25, High: 3},
	}
	s.Scenario.Targets = []Target{
		{Kind: zoneSegment, Points: []Point{{X: 1, Y: 1}, {X: 2.8, Y: 2}}},
	}
	return s
}
