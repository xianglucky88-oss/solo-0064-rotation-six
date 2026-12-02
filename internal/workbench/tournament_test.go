package workbench

import (
	"testing"
)

func demoTeams() []TournamentTeam {
	return []TournamentTeam{{ID: "jia", Name: "甲"}, {ID: "yi", Name: "乙"}, {ID: "bing", Name: "丙"}}
}

// 题目主例：目标 5，甲 5:3 胜乙，乙 5:0 胜丙，丙对甲进行中且丙 4:2 领先。
func TestExampleLeadFourTwo(t *testing.T) {
	teams := demoTeams()
	fixtures := []FixtureState{
		{ID: "f-jia-yi", A: "jia", B: "yi", ScoreA: 5, ScoreB: 3, Finished: true},
		{ID: "f-yi-bing", A: "yi", B: "bing", ScoreA: 5, ScoreB: 0, Finished: true},
		{ID: "f-bing-jia", A: "jia", B: "bing", ScoreA: 2, ScoreB: 4, Finished: false},
	}
	a := AnalyzeTournament(5, teams, fixtures)

	if len(a.Standings) != 3 {
		t.Fatalf("积分榜应有 3 行，got %d", len(a.Standings))
	}
	wantOrder := []string{"jia", "yi", "bing"}
	for i, id := range wantOrder {
		if a.Standings[i].TeamID != id || a.Standings[i].Rank != i+1 {
			t.Fatalf("正式排名第 %d 行应为 %s，got %+v", i+1, id, a.Standings[i])
		}
	}
	jia, yi, bing := a.Standings[0], a.Standings[1], a.Standings[2]
	if jia.Wins != 1 || jia.HeadNet != 2 || jia.Net != 2 {
		t.Fatalf("甲数据错误：%+v", jia)
	}
	if yi.Wins != 1 || yi.HeadNet != -2 || yi.Net != 3 {
		t.Fatalf("乙数据错误（相互净胜分应压过全赛净胜分）：%+v", yi)
	}
	if bing.Wins != 0 || bing.Net != -5 {
		t.Fatalf("丙数据错误：%+v", bing)
	}

	finals := EnumerateFinals(2, 4, 5)
	if len(finals) != a.ScenarioCount || len(finals) != 14 {
		t.Fatalf("场景数 %d 与合法终场数 %d 不一致（期望 14）", a.ScenarioCount, len(finals))
	}
	byStatus := map[string]string{}
	for _, c := range a.Contention {
		byStatus[c.TeamID] = c.Status
		if c.TotalScenarios != 14 {
			t.Fatalf("%s 场景总数应为 14，got %d", c.Name, c.TotalScenarios)
		}
	}
	if byStatus["jia"] != "possible" || byStatus["yi"] != "possible" || byStatus["bing"] != "eliminated" {
		t.Fatalf("争位状态错误：%v", byStatus)
	}
	counts := map[string]int{}
	for _, c := range a.Contention {
		counts[c.TeamID] = c.FirstScenarios
	}
	// 甲翻盘的 6 种终场（6:4…10:9）均使其两胜第一；
	// 丙获胜的 8 种终场（2:5…10:9）下均是乙凭相互净胜分居首。
	if counts["jia"] != 6 || counts["yi"] != 8 || counts["bing"] != 0 {
		t.Fatalf("第一场景计数错误：%v", counts)
	}

	// 丙最有利的合法终场是 5:2（净胜 3 分，已是从 4:2 出发的最大赢球 margin），
	// 此果下三队各一胜，乙全赛净胜 +3 仍第一，甲 -1 第二，丙 -2 第三。
	var bingBest *Scenario
	for _, c := range a.Contention {
		if c.TeamID == "bing" {
			bingBest = c.BestScenario
		}
	}
	if bingBest == nil {
		t.Fatal("缺少丙的最佳场景证据")
	}
	last := bingBest.Finals[2]
	if last.ScoreA != 2 || last.ScoreB != 5 || last.WinnerID != "bing" {
		t.Fatalf("丙最佳终场应为甲 2:5 丙，got %+v", last)
	}
	if bingBest.Standings[0].TeamID != "yi" || bingBest.Standings[1].TeamID != "jia" || bingBest.Standings[2].TeamID != "bing" {
		t.Fatalf("丙 5:2 获胜时排名应为乙>甲>丙，got %+v", bingBest.Standings)
	}
	if bingBest.Standings[0].Net != 3 || bingBest.Standings[1].Net != -1 || bingBest.Standings[2].Net != -2 {
		t.Fatalf("该场景净胜分错误：%+v", bingBest.Standings)
	}

	// 甲赢下最后一场的任意合法比分都使其两胜第一。
	var jiaEvidence *Scenario
	for _, c := range a.Contention {
		if c.TeamID == "jia" && len(c.Evidence) > 0 {
			jiaEvidence = &c.Evidence[0]
		}
	}
	if jiaEvidence == nil || jiaEvidence.Standings[0].TeamID != "jia" {
		t.Fatal("缺少甲拿第一的比分依据")
	}
}

// 题目第二例：最后一场 9:9，下一分即按封顶 10 结算，完赛后立刻收敛。
func TestExampleNineNineConvergence(t *testing.T) {
	teams := demoTeams()
	base := func(lastFinished bool, lastA, lastB int) []FixtureState {
		return []FixtureState{
			{ID: "f-jia-yi", A: "jia", B: "yi", ScoreA: 5, ScoreB: 3, Finished: true},
			{ID: "f-yi-bing", A: "yi", B: "bing", ScoreA: 5, ScoreB: 0, Finished: true},
			{ID: "f-bing-jia", A: "jia", B: "bing", ScoreA: lastA, ScoreB: lastB, Finished: lastFinished},
		}
	}

	pending := AnalyzeTournament(5, teams, base(false, 9, 9))
	if pending.ScenarioCount != 2 {
		t.Fatalf("9:9 后只剩 10:9 两种封顶终场，got %d", pending.ScenarioCount)
	}
	finals := EnumerateFinals(9, 9, 5)
	if len(finals) != 2 || finals[0] != (ScorePair{A: 9, B: 10}) || finals[1] != (ScorePair{A: 10, B: 9}) {
		t.Fatalf("9:9 合法终场枚举错误：%+v", finals)
	}
	status := map[string]string{}
	for _, c := range pending.Contention {
		status[c.TeamID] = c.Status
	}
	if status["jia"] != "possible" || status["yi"] != "possible" || status["bing"] != "eliminated" {
		t.Fatalf("9:9 争位状态错误：%v", status)
	}

	// 甲 10:9 拿下 → 甲两胜，立即确定第一。
	jiaWins := AnalyzeTournament(5, teams, base(true, 10, 9))
	if !jiaWins.AllComplete {
		t.Fatal("三场应全部完赛")
	}
	if jiaWins.Standings[0].TeamID != "jia" || jiaWins.Standings[0].Wins != 2 {
		t.Fatalf("甲 10:9 胜后应居首：%+v", jiaWins.Standings)
	}
	for _, c := range jiaWins.Contention {
		want := "eliminated"
		if c.TeamID == "jia" {
			want = "clinched"
		}
		if c.Status != want {
			t.Fatalf("甲胜后 %s 状态应为 %s，got %s", c.TeamID, want, c.Status)
		}
	}

	// 丙 10:9 拿下 → 三队各一胜，相互净胜分乙 +3、甲 +1、丙 -4，乙立即确定第一。
	bingWins := AnalyzeTournament(5, teams, base(true, 9, 10))
	got := bingWins.Standings
	if got[0].TeamID != "yi" || got[1].TeamID != "jia" || got[2].TeamID != "bing" {
		t.Fatalf("丙 10:9 胜后排名应为乙>甲>丙：%+v", got)
	}
	if got[0].Net != 3 || got[1].Net != 1 || got[2].Net != -4 {
		t.Fatalf("9:10 场景净胜分错误：%+v", got)
	}
	for _, c := range bingWins.Contention {
		want := "eliminated"
		if c.TeamID == "yi" {
			want = "clinched"
		}
		if c.Status != want {
			t.Fatalf("丙胜后 %s 状态应为 %s，got %s", c.TeamID, want, c.Status)
		}
	}
}

// 三项比较全部相同 → 并列第一。
func TestAllTieRanksShared(t *testing.T) {
	teams := demoTeams()
	results := []fixtureResult{
		{ID: "f1", A: "jia", B: "yi", ScoreA: 5, ScoreB: 3},
		{ID: "f2", A: "yi", B: "bing", ScoreA: 5, ScoreB: 3},
		{ID: "f3", A: "bing", B: "jia", ScoreA: 5, ScoreB: 3},
	}
	rows := rankStandings(teams, results)
	for _, r := range rows {
		if r.Rank != 1 || !r.Tied || r.Wins != 1 || r.HeadNet != 0 || r.Net != 0 {
			t.Fatalf("应三队并列第一，got %+v", r)
		}
	}
	a := AnalyzeTournament(5, teams, []FixtureState{
		{ID: "f1", A: "jia", B: "yi", ScoreA: 5, ScoreB: 3, Finished: true},
		{ID: "f2", A: "yi", B: "bing", ScoreA: 5, ScoreB: 3, Finished: true},
		{ID: "f3", A: "bing", B: "jia", ScoreA: 5, ScoreB: 3, Finished: true},
	})
	for _, c := range a.Contention {
		if c.Status != "clinched" {
			t.Fatalf("并列第一时 %s 应为 clinched，got %s", c.TeamID, c.Status)
		}
	}
}

// 同胜场但相互比赛未完成时，并列队间净胜分为 0，回退到全赛净胜分。
func TestHeadToHeadGroupScoping(t *testing.T) {
	teams := demoTeams()
	rows := rankStandings(teams, []fixtureResult{
		{ID: "f1", A: "jia", B: "yi", ScoreA: 5, ScoreB: 0},
	})
	want := []string{"jia", "bing", "yi"}
	for i, id := range want {
		if rows[i].TeamID != id {
			t.Fatalf("排名应为 %v，got %s（%+v）", want, rows[i].TeamID, rows)
		}
	}
	if rows[1].HeadNet != 0 || rows[2].HeadNet != 0 {
		t.Fatal("乙丙同 0 胜且未互赛，相互净胜分应均为 0")
	}
}

func TestEnumerateFinalsLegalAndComplete(t *testing.T) {
	for _, p := range EnumerateFinals(0, 0, 5) {
		if !legalFinal(p.A, p.B, 5) {
			t.Fatalf("枚举到非终场比分 %+v", p)
		}
	}
	all := EnumerateFinals(0, 0, 5)
	if len(all) != 20 {
		t.Fatalf("0:0 出发 T=5 应有 20 种终场，got %d: %+v", len(all), all)
	}
	has := func(a, b int) bool {
		for _, p := range all {
			if p.A == a && p.B == b {
				return true
			}
		}
		return false
	}
	for _, want := range [][2]int{{5, 0}, {5, 3}, {10, 8}, {10, 9}, {0, 5}, {3, 5}, {8, 10}, {9, 10}} {
		if !has(want[0], want[1]) {
			t.Fatalf("缺少合法终场 %d:%d", want[0], want[1])
		}
	}
	if has(5, 4) || has(9, 9) {
		t.Fatal("未终结比分不应出现在终场枚举中")
	}
	// 更大目标分下状态闭包仍然快速且有界。
	big := EnumerateFinals(0, 0, 25)
	if len(big) != 60 {
		t.Fatalf("T=25 终场数应为 60，got %d", len(big))
	}
}
