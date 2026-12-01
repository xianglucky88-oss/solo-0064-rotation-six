package workbench

import (
	"fmt"
)

func run(r request) (result, error) {
	r.normalizeAliases()
	if err := validate(r); err != nil {
		return result{}, err
	}
	if err := validateResume(r); err != nil {
		return result{}, err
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
	return result{m.home, m.away, m.server, m.winner, m.swaps, spots(m.line[:], m.players, m.fatigue), m.bench(), m.rallies}, nil
}

// validateResume 校验纸质记分卡接管盘点。接管状态必须是一盘进行中、
// 球权与轮位合法、体力数组与名单等长且在引擎量程内。
func validateResume(r request) error {
	rs := r.Resume
	if rs == nil {
		return nil
	}
	if rs.Server != "home" && rs.Server != "away" {
		return fmt.Errorf("接管状态的发球方无效")
	}
	if rs.Home < 0 || rs.Away < 0 {
		return fmt.Errorf("接管比分不能为负")
	}
	if matchDecided(r.Target, rs.Home, rs.Away) {
		return fmt.Errorf("接管比分 %d:%d 已结束，不能开球", rs.Home, rs.Away)
	}
	if rs.RallyBase < 0 || rs.RallyBase != rs.Home+rs.Away {
		return fmt.Errorf("接管前已打球数须等于双方比分之和")
	}
	if err := validateLine(rs.HomeLine, len(r.Players), true); err != nil {
		return fmt.Errorf("接管主队轮位无效：%w", err)
	}
	if err := validateLine(rs.AwayLine, len(visitors), false); err != nil {
		return fmt.Errorf("接管客队轮位无效：%w", err)
	}
	if len(rs.Fatigue) != 0 && len(rs.Fatigue) != len(r.Players) {
		return fmt.Errorf("录入体力人数（%d）与名单人数（%d）不一致", len(rs.Fatigue), len(r.Players))
	}
	for i, f := range rs.Fatigue {
		if f < 0 || f > 40 {
			return fmt.Errorf("第 %d 名球员的疲劳值须在 0–40 之间", i+1)
		}
	}
	return nil
}

// validateLine 要求六个槽位下标合法且互不重复。主队接管时此前未换人，
// 六个位置必须恰好是赛前首发顺序 0..5 的一个轮转；客队同理（内置名单）。
func validateLine(line [6]int, rosterSize int, initialOrder bool) error {
	seen := make([]bool, rosterSize)
	for slot, idx := range line {
		if idx < 0 || idx >= rosterSize {
			return fmt.Errorf("第 %d 号位球员下标越界", slot+1)
		}
		if seen[idx] {
			return fmt.Errorf("球员下标 %d 在轮位中重复", idx)
		}
		seen[idx] = true
	}
	if initialOrder && rosterSize >= 6 {
		for i := 0; i < 6; i++ {
			if !seen[i] {
				return fmt.Errorf("六个轮位必须由赛前首发顺序的前六人组成")
			}
		}
	}
	return nil
}
