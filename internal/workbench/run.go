package workbench

import "fmt"

// playTo 按指令序列重算比赛，返回赛末状态。掩护预览也用它复现到同一状态。
func playTo(r request) (*match, error) {
	if err := validate(r); err != nil {
		return nil, err
	}
	m := newMatch(r)
	for i, a := range r.Actions {
		if m.winner != "" {
			return nil, fmt.Errorf("比赛已结束，第 %d 球多余", i+1)
		}
		if err := a.valid(); err != nil {
			return nil, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		if err := m.checkScreen(a.Screen); err != nil {
			return nil, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		if err := m.substitute(a.Swap); err != nil {
			return nil, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		m.rallies = append(m.rallies, m.play(a))
	}
	return m, nil
}

func run(r request) (result, error) {
	m, err := playTo(r)
	if err != nil {
		return result{}, err
	}
	return result{m.home, m.away, m.server, m.winner, m.swaps, spots(m.line[:], m.players, m.fatigue), m.bench(), m.rallies}, nil
}
