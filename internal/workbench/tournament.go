package workbench

import (
	"sort"
	"strconv"
)

// ScorePair 是按固定顺序记录的一个比分（A 队得分在前）。
type ScorePair struct {
	A int `json:"a"`
	B int `json:"b"`
}

// TournamentTeam 是循环赛中一支登记队伍。
type TournamentTeam struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// FixtureState 是一场对阵在分析时的比分状态。
// Finished 为 true 时 ScoreA/ScoreB 是合法终场比分；
// 否则它是逐球工作台重算出的当前（未结束）比分，分析会枚举从该比分
// 出发的全部合法终场比分。
type FixtureState struct {
	ID       string `json:"id"`
	A        string `json:"a"`
	B        string `json:"b"`
	ScoreA   int    `json:"scoreA"`
	ScoreB   int    `json:"scoreB"`
	Finished bool   `json:"finished"`
}

// Standing 是正式积分榜的一行。正式排名只汇总已经完赛的对阵。
type Standing struct {
	Rank          int    `json:"rank"`
	TeamID        string `json:"teamId"`
	Name          string `json:"name"`
	Played        int    `json:"played"`
	Wins          int    `json:"wins"`
	Losses        int    `json:"losses"`
	PointsFor     int    `json:"pointsFor"`
	PointsAgainst int    `json:"pointsAgainst"`
	Net           int    `json:"net"`
	HeadNet       int    `json:"headNet"`
	Tied          bool   `json:"tied"`
}

// FinalScore 是一场对阵的一个合法终场比分，按队伍 ID 记录。
type FinalScore struct {
	FixtureID string `json:"fixtureId"`
	AID       string `json:"aId"`
	BID       string `json:"bId"`
	ScoreA    int    `json:"scoreA"`
	ScoreB    int    `json:"scoreB"`
	WinnerID  string `json:"winnerId"`
}

// Scenario 是一种把所有未赛场次补成合法终场后的完整赛果，
// 附带按正式规则算出的排名，是争位判断的比分依据。
type Scenario struct {
	Key       string       `json:"key"`
	Finals    []FinalScore `json:"finals"`
	Standings []Standing   `json:"standings"`
	FirstIDs  []string     `json:"firstIds"`
}

// ContentionStatus 取值：
//
//	clinched   已确定排第一（所有合法终场可能下都位列第一）
//	possible   仍有可能拿第一（存在合法终场比分使其第一）
//	eliminated 已无缘第一（没有任何合法终场比分能使其第一）
type Contention struct {
	TeamID         string     `json:"teamId"`
	Name           string     `json:"name"`
	Status         string     `json:"status"`
	FirstScenarios int        `json:"firstScenarios"`
	TotalScenarios int        `json:"totalScenarios"`
	Evidence       []Scenario `json:"evidence"`
	BestScenario   *Scenario  `json:"bestScenario,omitempty"`
}

// Analysis 是循环赛排名与争位分析的完整结果。
type Analysis struct {
	Target         int          `json:"target"`
	Standings      []Standing   `json:"standings"`
	Contention     []Contention `json:"contention"`
	ScenarioCount  int          `json:"scenarioCount"`
	CompletedCount int          `json:"completedCount"`
	AllComplete    bool         `json:"allComplete"`
}

// legalFinal 判断比分是否符合现有单场结算规则：
// 先到目标分且领先两分，或到达目标分加五的封顶分立即结算。
func legalFinal(a, b, target int) bool {
	high := max(a, b)
	return high >= target && (absInt(a-b) >= 2 || high == target+5)
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// EnumerateFinals 枚举从当前比分 (a,b) 出发、逐球累加所能到达的全部
// 互不相同的合法终场比分。使用状态闭包，状态空间不超过 (target+6)^2。
func EnumerateFinals(a, b, target int) []ScorePair {
	start := ScorePair{A: a, B: b}
	visited := map[ScorePair]bool{start: true}
	finals := map[ScorePair]bool{}
	queue := []ScorePair{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if legalFinal(cur.A, cur.B, target) {
			finals[cur] = true
			continue
		}
		for _, next := range []ScorePair{{A: cur.A + 1, B: cur.B}, {A: cur.A, B: cur.B + 1}} {
			if next.A > target+5 || next.B > target+5 {
				continue
			}
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	out := make([]ScorePair, 0, len(finals))
	for p := range finals {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].A != out[j].A {
			return out[i].A < out[j].A
		}
		return out[i].B < out[j].B
	})
	return out
}

// fixtureResult 是排名聚合用的一场比分。
type fixtureResult struct {
	ID     string
	A, B   string
	ScoreA int
	ScoreB int
}

// rankStandings 按题目规定的顺序排名：
// 胜场 → 胜场并列队伍之间的相互净胜分 → 全赛净胜分；
// 三项全部相同则并列（同名次）。
func rankStandings(teams []TournamentTeam, results []fixtureResult) []Standing {
	rows := make(map[string]*Standing, len(teams))
	for _, t := range teams {
		rows[t.ID] = &Standing{TeamID: t.ID, Name: t.Name}
	}
	add := func(id string, pf, pa int, win bool) {
		row := rows[id]
		row.Played++
		row.PointsFor += pf
		row.PointsAgainst += pa
		if win {
			row.Wins++
		} else {
			row.Losses++
		}
	}
	for _, f := range results {
		add(f.A, f.ScoreA, f.ScoreB, f.ScoreA > f.ScoreB)
		add(f.B, f.ScoreB, f.ScoreA, f.ScoreB > f.ScoreA)
	}
	for _, row := range rows {
		row.Net = row.PointsFor - row.PointsAgainst
	}

	// 按胜场分组，组内再算“并列队之间的净胜分”。
	groups := map[int][]string{}
	winOrder := []int{}
	for id, row := range rows {
		if _, ok := groups[row.Wins]; !ok {
			winOrder = append(winOrder, row.Wins)
		}
		groups[row.Wins] = append(groups[row.Wins], id)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(winOrder)))

	ordered := []*Standing{}
	for _, wins := range winOrder {
		ids := groups[wins]
		for _, id := range ids {
			row := rows[id]
			head := 0
			for _, f := range results {
				if f.A != id && f.B != id {
					continue
				}
				other := f.A
				if f.A == id {
					other = f.B
				}
				if rows[other].Wins != wins {
					continue // 只计与同胜场并列队之间的比赛
				}
				if f.A == id {
					head += f.ScoreA - f.ScoreB
				} else {
					head += f.ScoreB - f.ScoreA
				}
			}
			row.HeadNet = head
		}
		sort.Slice(ids, func(i, j int) bool {
			ri, rj := rows[ids[i]], rows[ids[j]]
			if ri.HeadNet != rj.HeadNet {
				return ri.HeadNet > rj.HeadNet
			}
			if ri.Net != rj.Net {
				return ri.Net > rj.Net
			}
			if ri.Name != rj.Name {
				return ri.Name < rj.Name
			}
			return ri.TeamID < rj.TeamID
		})
		for _, id := range ids {
			ordered = append(ordered, rows[id])
		}
	}

	for i, row := range ordered {
		if i > 0 && sameTieKey(ordered[i-1], row) {
			row.Rank = ordered[i-1].Rank // 并列同名次
			row.Tied = true
			ordered[i-1].Tied = true // 并列组首位也要标记
		} else {
			row.Rank = i + 1 // 标准竞争排名：并列后名次按人数顺延
		}
	}
	out := make([]Standing, 0, len(ordered))
	for _, row := range ordered {
		out = append(out, *row)
	}
	return out
}

func sameTieKey(a, b *Standing) bool {
	return a.Wins == b.Wins && a.HeadNet == b.HeadNet && a.Net == b.Net
}

// AnalyzeTournament 汇总正式积分榜，并枚举所有未赛场次的合法终场组合，
// 给出每支队伍“已确定第一 / 仍有可能 / 已无缘”的判断及比分依据。
func AnalyzeTournament(target int, teams []TournamentTeam, fixtures []FixtureState) Analysis {
	officialResults := make([]fixtureResult, 0, len(fixtures))
	completed := 0
	options := make([][]FinalScore, len(fixtures))
	for i, f := range fixtures {
		if f.Finished {
			completed++
			officialResults = append(officialResults, fixtureResult{f.ID, f.A, f.B, f.ScoreA, f.ScoreB})
			winner := ""
			if f.ScoreA > f.ScoreB {
				winner = f.A
			} else if f.ScoreB > f.ScoreA {
				winner = f.B
			}
			options[i] = []FinalScore{{FixtureID: f.ID, AID: f.A, BID: f.B, ScoreA: f.ScoreA, ScoreB: f.ScoreB, WinnerID: winner}}
			continue
		}
		pairs := EnumerateFinals(f.ScoreA, f.ScoreB, target)
		opts := make([]FinalScore, 0, len(pairs))
		for _, p := range pairs {
			winner := ""
			switch {
			case p.A > p.B:
				winner = f.A
			case p.B > p.A:
				winner = f.B
			}
			opts = append(opts, FinalScore{FixtureID: f.ID, AID: f.A, BID: f.B, ScoreA: p.A, ScoreB: p.B, WinnerID: winner})
		}
		options[i] = opts
	}

	official := rankStandings(teams, officialResults)

	analysis := Analysis{Target: target, Standings: official, CompletedCount: completed, AllComplete: completed == len(fixtures)}

	// 笛卡尔积枚举全部完整赛果。
	scenarios := []Scenario{}
	var combine func(idx int, finals []FinalScore)
	combine = func(idx int, finals []FinalScore) {
		if idx == len(fixtures) {
			results := make([]fixtureResult, len(finals))
			key := ""
			for i, fs := range finals {
				results[i] = fixtureResult{fs.FixtureID, fs.AID, fs.BID, fs.ScoreA, fs.ScoreB}
				key += fs.FixtureID + ":" + strconv.Itoa(fs.ScoreA) + "-" + strconv.Itoa(fs.ScoreB) + ";"
			}
			standings := rankStandings(teams, results)
			first := []string{}
			for _, row := range standings {
				if row.Rank == 1 {
					first = append(first, row.TeamID)
				}
			}
			scenarios = append(scenarios, Scenario{Key: key, Finals: append([]FinalScore(nil), finals...), Standings: standings, FirstIDs: first})
			return
		}
		for _, opt := range options[idx] {
			combine(idx+1, append(finals, opt))
		}
	}
	combine(0, nil)
	analysis.ScenarioCount = len(scenarios)

	contention := make([]Contention, 0, len(teams))
	for _, t := range teams {
		c := Contention{TeamID: t.ID, Name: t.Name, TotalScenarios: len(scenarios), Evidence: []Scenario{}}
		bestRank := len(teams) + 1
		for _, sc := range scenarios {
			rankOf := map[string]int{}
			for _, row := range sc.Standings {
				rankOf[row.TeamID] = row.Rank
			}
			r := rankOf[t.ID]
			if r < bestRank {
				bestRank = r
				scCopy := sc
				c.BestScenario = &scCopy
			}
			if r == 1 {
				c.FirstScenarios++
				if len(c.Evidence) < 4 {
					c.Evidence = append(c.Evidence, sc)
				}
			}
		}
		switch {
		case c.FirstScenarios == c.TotalScenarios:
			c.Status = "clinched"
		case c.FirstScenarios > 0:
			c.Status = "possible"
		default:
			c.Status = "eliminated"
			c.Evidence = []Scenario{} // 无第一依据；用 BestScenario 给出最有利终场
		}
		contention = append(contention, c)
	}
	// 保持队伍登记顺序稳定。
	sort.SliceStable(contention, func(i, j int) bool {
		return teamIndex(teams, contention[i].TeamID) < teamIndex(teams, contention[j].TeamID)
	})
	analysis.Contention = contention
	return analysis
}

func teamIndex(teams []TournamentTeam, id string) int {
	for i, t := range teams {
		if t.ID == id {
			return i
		}
	}
	return len(teams)
}
