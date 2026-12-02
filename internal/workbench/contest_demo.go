package workbench

// /api/contest/demo 的内置样例。默认样例是一个可手算核对的网前争球情景；
// case=zero 给出所有组合计数为 0、应提示“没有推荐”的时段错位样例。

func contestDemo(caseID string) ContestInput {
	if caseID == "zero" {
		return contestDemoZero()
	}
	z := 3.3
	zMin := 1.6
	awayZ := 3.3
	return ContestInput{
		Label: "网前争球 · 毫秒时机演练（默认样例）",
		Court: ContestCourt{Length: 18, Width: 9, NetHeight: 2.43},
		Ball: ContestBallTrack{
			Radius: 0.105,
			Points: []ContestBallPoint{
				{T: 120, X: -1.80, Y: -0.30, Z: 2.55},
				{T: 220, X: -0.90, Y: -0.15, Z: 2.85},
				{T: 300, X: 0.00, Y: 0.00, Z: 3.05}, // 到达球网正上方
				{T: 380, X: 0.90, Y: 0.15, Z: 2.90},
				{T: 480, X: 1.90, Y: 0.35, Z: 2.50},
			},
		},
		Home: ContestSide{
			Window:   ContestTimeWindow{Start: 200, End: 300},
			Touches:  0,
			Rotation: []string{"程越", "方蕾", "徐然", "鹿宁", "檀墨", "尹舟"},
			Players: []ReachPlayer{
				{ID: "h1", Name: "程越", X: -0.35, Y: -0.05, Mode: "box", ReachRadius: 0.70, ReachZMin: &zMin, ReachZMax: &z, AirMs: 900},
				{ID: "h2", Name: "方蕾", X: -0.15, Y: 0.25, Mode: "box", ReachRadius: 0.65, ReachZMin: &zMin, ReachZMax: &z, AirMs: 900},
				{ID: "h3", Name: "徐然", X: -0.55, Y: 0.35, Mode: "box", ReachRadius: 0.80, ReachZMin: &zMin, ReachZMax: &z, AirMs: 900},
			},
		},
		Away: ContestSide{
			Window:       ContestTimeWindow{Start: 220, End: 340},
			ContestantID: "a1",
			Rotation:     []string{"陆木", "元锦", "贺鸣", "沈括", "苏岚", "石磊"},
			Players: []ReachPlayer{
				{ID: "a1", Name: "檀墨", X: 0.30, Y: 0.05, Mode: "box", ReachRadius: 0.70, ReachZMin: &zMin, ReachZMax: &awayZ, AirMs: 900},
				{ID: "a2", Name: "鹿宁", X: 0.55, Y: -0.35, Mode: "box", ReachRadius: 0.60, ReachZMin: &zMin, ReachZMax: &awayZ, AirMs: 900},
			},
		},
		Redirect: ContestRedirectPolicy{
			FlightMs: 800, HorizontalSpeed: 0.005, SameToward: "home", SoloToward: "opponent",
		},
		Match: ContestMatchContext{
			Target: 11, HomeScore: 6, AwayScore: 5, Server: "home",
			HomeRotation: []string{"程越", "方蕾", "徐然", "鹿宁", "檀墨", "尹舟"},
			AwayRotation: []string{"陆木", "元锦", "贺鸣", "沈括", "苏岚", "石磊"},
		},
	}
}

func contestDemoZero() ContestInput {
	zMax := 3.2
	zMin := 0.0
	return ContestInput{
		Label: "时段错位 · 全部为零样例",
		Court: ContestCourt{Length: 18, Width: 9, NetHeight: 2.43},
		Ball: ContestBallTrack{
			Points: []ContestBallPoint{
				{T: 100, X: 0, Y: 0, Z: 2.9},
				{T: 600, X: 0, Y: 0, Z: 2.9},
			},
		},
		Home: ContestSide{
			Window:   ContestTimeWindow{Start: 100, End: 150},
			Rotation: []string{"程越", "方蕾", "徐然", "鹿宁", "檀墨", "尹舟"},
			Players: []ReachPlayer{
				{ID: "h1", Name: "程越", X: 0, Y: 0, Mode: "box", ReachRadius: 1.0, ReachZMin: &zMin, ReachZMax: &zMax, AirMs: 600},
			},
		},
		Away: ContestSide{
			Window:       ContestTimeWindow{Start: 500, End: 550},
			ContestantID: "a1",
			Rotation:     []string{"陆木", "元锦", "贺鸣", "沈括", "苏岚", "石磊"},
			Players: []ReachPlayer{
				{ID: "a1", Name: "檀墨", X: 0, Y: 0, Mode: "box", ReachRadius: 1.0, ReachZMin: &zMin, ReachZMax: &zMax, AirMs: 600},
			},
		},
		Redirect: ContestRedirectPolicy{SameToward: "home"},
		Match:    ContestMatchContext{Target: 11, HomeScore: 3, AwayScore: 4, Server: "away"},
	}
}
