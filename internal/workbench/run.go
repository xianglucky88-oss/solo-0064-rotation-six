package workbench

import "fmt"

func run(r request) (result, error) {
	if err := validate(r); err != nil {
		return result{}, err
	}
	if r.Endgame != nil {
		if err := checkShare(r); err != nil {
			return result{}, err
		}
		p, err := newPlan(r)
		if err != nil {
			return result{}, err
		}
		p.replay(r.Actions)
		out := p.output()
		view := out.View
		return result{out.Home, out.Away, out.Server, out.Winner, p.swaps, out.Lineup, out.Bench, out.Rallies, &view}, nil
	}
	if r.Through != nil || r.Limits != nil || len(r.Route) > 0 {
		return result{}, fmt.Errorf("生成残局请使用 /api/endgame")
	}
	m := newMatch(r)
	for i, a := range r.Actions {
		if m.winner != "" {
			return result{}, fmt.Errorf("比赛已结束，第 %d 球多余", i+1)
		}
		if err := a.valid(); err != nil {
			return result{}, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		if err := m.substitute(a.Swap); err != nil {
			return result{}, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		m.rallies = append(m.rallies, m.play(a))
	}
	return result{Home: m.home, Away: m.away, Server: m.server, Winner: m.winner, Swaps: m.swaps, Lineup: spots(m.line[:], m.players, m.fatigue), Bench: m.bench(), Rallies: m.rallies}, nil
}
