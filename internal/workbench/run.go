package workbench

import "fmt"

func run(r request) (result, error) {
	if err := validate(r); err != nil {
		return result{}, err
	}
	m := newMatch(r)
	actionIndex := 0
	intermissionIndex := 0

	for {
		// 局间：等待教练确认理疗安排，确认前不扣疲劳也不开下一局。
		if m.winner != "" && !m.finished() {
			if intermissionIndex >= len(r.Intermissions) {
				break
			}
			in := r.Intermissions[intermissionIndex]
			if !in.Confirmed {
				break
			}
			if err := m.applyIntermission(in); err != nil {
				return result{}, fmt.Errorf("第 %d 次局间：%w", intermissionIndex+1, err)
			}
			intermissionIndex++
			continue
		}

		if actionIndex >= len(r.Actions) || m.finished() {
			break
		}
		a := r.Actions[actionIndex]
		actionIndex++
		if err := a.valid(); err != nil {
			return result{}, fmt.Errorf("第 %d 球：%w", actionIndex, err)
		}
		if err := m.substitute(a.Swap); err != nil {
			return result{}, fmt.Errorf("第 %d 球：%w", actionIndex, err)
		}
		m.rallies = append(m.rallies, m.play(a))
	}

	if actionIndex < len(r.Actions) {
		return result{}, fmt.Errorf("第 %d 球多余：比赛已结束或局间尚未确认", actionIndex+1)
	}
	return m.buildResult(r, intermissionIndex), nil
}

// buildResult 汇总整场状态；停在局间时附上工作台的理疗规划。
func (m *match) buildResult(r request, intermissionIndex int) result {
	state := "playing"
	var view *IntermissionView
	switch {
	case m.finished():
		state = "finished"
	case m.winner != "":
		state = "intermission"
		if intermissionIndex < len(r.Intermissions) {
			view = m.planView(r.Intermissions[intermissionIndex])
		} else {
			view = m.planView(Intermission{})
		}
	}
	return result{
		State:        state,
		HomeWins:     m.homeWins,
		AwayWins:     m.awayWins,
		Home:         m.home,
		Away:         m.away,
		Server:       m.server,
		Swaps:        m.swaps,
		Sets:         m.sets,
		Lineup:       spots(m.line[:], m.players, m.fatigue),
		Bench:        m.bench(),
		Rallies:      m.rallies,
		Intermission: view,
	}
}

func (m *match) planView(in Intermission) *IntermissionView {
	view := planIntermission(m.fatigue, in, m.players)
	view.Between = m.number
	view.NextSet = m.number + 1
	view.NextTarget = setTargets[m.number]
	view.NextServer = setServers[m.number]
	return &view
}
