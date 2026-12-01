package workbench

import "fmt"

// replay walks submitted actions one ball at a time and stops at the first
// refused ball, recording it. Everything after the refusal is ignored until
// the caller corrects that ball, which mirrors playing a shared endgame one
// ball at a time.
func (p *plan) replay(actions []Action) {
	for _, a := range actions {
		if err := p.playBall(a); err != nil {
			p.reject(a, err)
			return
		}
	}
}

func (p *plan) reject(a Action, err error) {
	p.rejected = &rejection{Ball: p.state.Played + len(p.rallies) + 1, Action: a, Reason: err.Error()}
}

// checkShare replays the route carried by an imported endgame from its saved
// state. Any attached route must still win inside the limits, so a forged or
// stale route cannot be imported as a proven plan.
func checkShare(r request) error {
	if len(r.Route) == 0 {
		return nil
	}
	m, err := resume(r, *r.Endgame)
	if err != nil {
		return err
	}
	var quick, wing int
	for i, a := range r.Route {
		if m.winner != "" {
			return fmt.Errorf("第 %d 球时比赛已结束，路线多余", i+1)
		}
		if i >= r.Endgame.Limits.Balls {
			return fmt.Errorf("路线超过续打球数")
		}
		if err := a.valid(); err != nil {
			return fmt.Errorf("路线第 %d 球：%w", i+1, err)
		}
		if a.Swap != nil {
			return fmt.Errorf("残局路线不能换人")
		}
		rr := m.play(a)
		m.rallies = append(m.rallies, rr)
		if style := executedStyle(a, rr); style != "" {
			switch style {
			case "quick":
				quick++
				if max := limitValue(r.Endgame.Limits.Quick); max >= 0 && quick > max {
					return fmt.Errorf("路线第 %d 球超出快攻次数限制", i+1)
				}
			case "wing":
				wing++
				if max := limitValue(r.Endgame.Limits.Wing); max >= 0 && wing > max {
					return fmt.Errorf("路线第 %d 球超出边攻次数限制", i+1)
				}
			}
		}
	}
	if m.winner != "home" {
		return fmt.Errorf("导入的路线没有在限制内为主队取胜")
	}
	return nil
}
