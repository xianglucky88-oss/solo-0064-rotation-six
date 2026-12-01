package workbench

import "fmt"

func run(r request) (result, error) {
	if err := validate(r); err != nil {
		return result{}, err
	}
	r.normalize()
	m, err := replay(r)
	if err != nil {
		return result{}, err
	}
	return m.snapshot(), nil
}

// replay 按请求中的指令序列重算整场比赛。每个 Action 对应下一球的战术；
// 其中携带的死球伤退批次在该球之前处理，整组确认后才实际换人扣名额。
func replay(r request) (*match, error) {
	m := newMatch(r)
	for i, a := range r.Actions {
		if m.winner != "" {
			return nil, fmt.Errorf("比赛已结束，第 %d 球多余", i+1)
		}
		a.normalize()

		// 死球伤退批次先处理；若触发缺员判负，比赛在不打这一球的情况下结束。
		if a.hasInjuryBatch() {
			if err := m.handleInjuryAction(a); err != nil {
				return nil, fmt.Errorf("第 %d 球：%w", i+1, err)
			}
			if m.winner != "" {
				return m, nil
			}
		}

		if err := a.valid(); err != nil {
			return nil, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		if err := m.substitute(a.Swap); err != nil {
			return nil, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		m.rallies = append(m.rallies, m.play(a))
	}
	return m, nil
}
