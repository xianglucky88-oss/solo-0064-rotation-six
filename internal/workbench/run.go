package workbench

import "fmt"

func run(r request) (result, error) {
	if err := validate(r); err != nil {
		return result{}, err
	}
	mode, ok := parseMode(r)
	if !ok {
		return result{}, fmt.Errorf("赛制无效：%q", firstNonEmpty(r.Mode, r.Format, r.GameMode))
	}
	if mode == ModeYouth3 {
		return runYouth(r)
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
	return m.result(nil), nil
}
