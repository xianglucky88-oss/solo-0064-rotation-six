package workbench

import "fmt"

func run(r request) (result, error) {
	if err := validate(r); err != nil {
		return result{}, err
	}
	m := newMatch(r)
	hold := -1
	if r.Practice != nil {
		hold = r.Practice.Before
	}
	var report *PracticeReport
	for i, a := range r.Actions {
		if hold == i {
			var err error
			report, err = m.startPractice(r.Practice)
			if err != nil {
				return result{}, err
			}
			// Whether the drill can be held is fixed once at its point; if
			// the quota cannot be assembled it is skipped and adoption is
			// ignored.
			hold = -1
		}
		if m.winner != "" {
			return result{}, fmt.Errorf("比赛已结束，第 %d 球多余", i+1)
		}
		if err := a.valid(); err != nil {
			return result{}, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		if err := m.substitute(a.Swap); err != nil {
			return result{}, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		if err := m.checkAdoption(); err != nil {
			return result{}, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		m.rallies = append(m.rallies, m.play(a))
	}
	if hold >= 0 {
		if m.winner != "" {
			return result{}, fmt.Errorf("比赛已结束，练习无法在开练位置开始")
		}
		var err error
		report, err = m.startPractice(r.Practice)
		if err != nil {
			return result{}, err
		}
	}
	if report != nil && report.Status == "planned" {
		m.finishPractice(report)
	}
	return result{m.home, m.away, m.server, m.winner, m.swaps,
		spots(m.line[:], m.players, m.fatigue), m.bench(), report, m.rallies}, nil
}
