package workbench

import "fmt"

const therapySegments = 4
const therapyRecovery = 4

type TherapyRow struct {
	Player    int    `json:"player"`
	Name      string `json:"name"`
	Starter   bool   `json:"starter"`
	Fatigue   int    `json:"fatigue"`
	Goal      int    `json:"goal"`
	Available []int  `json:"available"`
	Therapy   []int  `json:"therapy"`
	Recovered int    `json:"recovered"`
	Achieved  bool   `json:"achieved"`
	RelaxedTo int    `json:"relaxedTo,omitempty"`
}

type RelaxInfo struct {
	Player      int    `json:"player"`
	Name        string `json:"name"`
	FromGoal    int    `json:"fromGoal"`
	RelaxedTo   int    `json:"relaxedTo"`
	RelaxedGoal int    `json:"relaxedGoal"`
	Therapy     []int  `json:"therapy"`
	Recovered   int    `json:"recovered"`
}

type IntermissionView struct {
	Between    int          `json:"between"`
	NextSet    int          `json:"nextSet"`
	NextTarget int          `json:"nextTarget"`
	NextServer string       `json:"nextServer"`
	Lineup     [6]int       `json:"lineup"`
	Rows       []TherapyRow `json:"rows"`
	Feasible   bool         `json:"feasible"`
	Relax      *RelaxInfo   `json:"relax,omitempty"`
	Therapy    []Therapy    `json:"therapy"`
	Confirmed  bool         `json:"confirmed"`
}

// planIntermission 依据当前疲劳和教练登记的时段、目标，给出一份能同时达标的安排。
// 排不出来时，若教练点名一名愿意放宽目标的队员，只放宽他一人，求最少放宽量。
func planIntermission(fatigue []int, in Intermission, players []Player) IntermissionView {
	n := len(players)
	available := normalizeAvailable(in.Available, n)
	goals := normalizeGoals(in.Goals, n)
	lineup := normalizeLineup(in.Lineup, n)
	starter := starterMask(lineup, n)

	view := IntermissionView{
		Between:   0,
		Lineup:    lineup,
		Confirmed: in.Confirmed,
		Therapy:   []Therapy{},
	}

	assignment, feasible := solveTherapy(fatigue, goals, available, starter)
	if feasible {
		view.Feasible = true
		view.Therapy = toTherapies(assignment)
		view.Rows = buildRows(fatigue, goals, available, starter, players, assignment, goals, nil)
		return view
	}
	view.Feasible = false
	if in.Relax != nil && *in.Relax >= 0 && *in.Relax < n {
		p := *in.Relax
		relaxedGoals := append([]int(nil), goals...)
		original := goals[p]
		for target := original; target <= fatigue[p]; target++ {
			relaxedGoals[p] = target
			assignment, ok := solveTherapy(fatigue, relaxedGoals, available, starter)
			if !ok {
				continue
			}
			view.Relax = &RelaxInfo{
				Player:      p,
				Name:        players[p].Name,
				FromGoal:    original,
				RelaxedTo:   target,
				RelaxedGoal: target,
				Therapy:     append([]int(nil), assignment[p]...),
				Recovered:   recoveredFatigue(fatigue[p], len(assignment[p])),
			}
			view.Therapy = toTherapies(assignment)
			view.Rows = buildRows(fatigue, goals, available, starter, players, assignment, relaxedGoals, view.Relax)
			return view
		}
	}
	view.Rows = buildRows(fatigue, goals, available, starter, players, make([][]int, n), goals, nil)
	return view
}

// solveTherapy 回溯搜索：四段理疗，每段最多一人，首发只能用前三段。
// 按球员、时段编号从小到大尝试，保证输出确定。返回每名球员分到的时段列表。
func solveTherapy(fatigue, goals []int, available [][]int, starter []bool) ([][]int, bool) {
	n := len(fatigue)
	need := make([]int, n)
	assigned := make([][]int, n)
	used := make([]bool, therapySegments+1)
	for i := range need {
		need[i] = sessionsNeeded(fatigue[i], goals[i])
	}

	var search func(segment int) bool
	search = func(segment int) bool {
		if segment > therapySegments {
			for i := range need {
				if len(assigned[i]) < need[i] {
					return false
				}
			}
			return true
		}
		// 先尝试跳过本段（没人用），再按球员编号尝试安排。
		if search(segment + 1) {
			return true
		}
		for p := 0; p < n; p++ {
			if len(assigned[p]) >= need[p] || used[segment] {
				continue
			}
			if starter[p] && segment == therapySegments {
				continue
			}
			if !contains(available[p], segment) {
				continue
			}
			used[segment] = true
			assigned[p] = append(assigned[p], segment)
			if search(segment + 1) {
				return true
			}
			assigned[p] = assigned[p][:len(assigned[p])-1]
			used[segment] = false
		}
		return false
	}

	if search(1) {
		return assigned, true
	}
	return nil, false
}

func sessionsNeeded(fatigue, goal int) int {
	if fatigue <= goal {
		return 0
	}
	needed := (fatigue - goal + therapyRecovery - 1) / therapyRecovery
	return needed
}

func recoveredFatigue(fatigue, sessions int) int {
	return max(0, fatigue-sessions*therapyRecovery)
}

func buildRows(fatigue, goals []int, available [][]int, starter []bool, players []Player, assignment [][]int, effectiveGoals []int, relax *RelaxInfo) []TherapyRow {
	rows := make([]TherapyRow, len(players))
	for i := range players {
		sessions := 0
		if assignment != nil {
			sessions = len(assignment[i])
		}
		rec := recoveredFatigue(fatigue[i], sessions)
		row := TherapyRow{
			Player:    i,
			Name:      players[i].Name,
			Starter:   starter[i],
			Fatigue:   fatigue[i],
			Goal:      goals[i],
			Available: append([]int{}, available[i]...),
			Therapy:   []int{},
			Recovered: rec,
			Achieved:  rec <= effectiveGoals[i],
		}
		if assignment != nil {
			row.Therapy = append([]int{}, assignment[i]...)
		}
		if relax != nil && relax.Player == i {
			row.RelaxedTo = relax.RelaxedTo
		}
		rows[i] = row
	}
	return rows
}

func toTherapies(assignment [][]int) []Therapy {
	out := []Therapy{}
	for player, segments := range assignment {
		for _, segment := range segments {
			out = append(out, Therapy{Segment: segment, Player: player})
		}
	}
	return out
}

func starterMask(lineup [6]int, n int) []bool {
	mask := make([]bool, n)
	for _, p := range lineup {
		if p >= 0 && p < n {
			mask[p] = true
		}
	}
	return mask
}

func normalizeAvailable(available [][]int, n int) [][]int {
	out := make([][]int, n)
	for i := range out {
		out[i] = []int{}
		if i < len(available) {
			seen := map[int]bool{}
			for _, s := range available[i] {
				if s >= 1 && s <= therapySegments && !seen[s] {
					seen[s] = true
					out[i] = append(out[i], s)
				}
			}
		}
	}
	return out
}

func normalizeGoals(goals []int, n int) []int {
	out := make([]int, n)
	for i := range out {
		if i < len(goals) && goals[i] >= 0 && goals[i] <= 40 {
			out[i] = goals[i]
		}
	}
	return out
}

func normalizeLineup(lineup [6]int, n int) [6]int {
	for i, p := range lineup {
		if p < 0 || p >= n {
			lineup[i] = i
		}
	}
	return lineup
}

func contains(list []int, value int) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

// applyIntermission 按已确认的理疗安排扣减疲劳，并用教练重排的六个位置开启下一局。
func (m *match) applyIntermission(in Intermission) error {
	n := len(m.players)
	if err := validateIntermission(in, n); err != nil {
		return err
	}
	if err := verifyConfirmedPlan(m.fatigue, in, n); err != nil {
		return err
	}
	for _, t := range in.Therapy {
		m.fatigue[t.Player] = max(0, m.fatigue[t.Player]-therapyRecovery)
	}
	m.line = in.Lineup
	m.awayLine = [6]int{0, 1, 2, 3, 4, 5}
	m.number++
	m.target = setTargets[m.number-1]
	m.server = setServers[m.number-1]
	m.home, m.away, m.swaps, m.winner = 0, 0, 0, ""
	return nil
}

// verifyConfirmedPlan 核对确认的安排没有越界时段、没有一段给两人，且每名登记球员达标。
func verifyConfirmedPlan(fatigue []int, in Intermission, n int) error {
	used := map[int]bool{}
	starter := starterMask(in.Lineup, n)
	for _, t := range in.Therapy {
		if t.Segment < 1 || t.Segment > therapySegments || t.Player < 0 || t.Player >= n {
			return fmt.Errorf("理疗安排越界")
		}
		if used[t.Segment] {
			return fmt.Errorf("第 %d 段理疗安排了两人", t.Segment)
		}
		used[t.Segment] = true
		if starter[t.Player] && t.Segment == therapySegments {
			return fmt.Errorf("首发球员第 %d 段要集合热身，不能理疗", t.Segment)
		}
		if !contains(in.Available[t.Player], t.Segment) {
			return fmt.Errorf("球员第 %d 段无法到场", t.Player+1)
		}
	}
	count := make([]int, n)
	for _, t := range in.Therapy {
		count[t.Player]++
	}
	goals := normalizeGoals(in.Goals, n)
	if in.Relax != nil && in.RelaxedGoal != nil && *in.Relax >= 0 && *in.Relax < n {
		goals[*in.Relax] = *in.RelaxedGoal
	}
	for p := range fatigue {
		if recoveredFatigue(fatigue[p], count[p]) > goals[p] {
			return fmt.Errorf("确认的理疗无法让第 %d 名球员达到疲劳目标", p+1)
		}
	}
	return nil
}
