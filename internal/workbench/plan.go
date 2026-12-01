package workbench

import "fmt"

// plan is the referee for a trial or an imported endgame. Every ball is
// re-derived from the seed and the saved state, so editing outcomes or text on
// the client cannot change a result: only the submitted actions matter, and
// each ball is accepted or refused by the same rules that created the plan.
//
// Acceptance is atomic. A refused ball is evaluated on a clone, so score,
// both rotations, fatigue and the random sampling position stay exactly where
// they were before the attempt.
type plan struct {
	*match
	state    endgameState
	limits   limits
	used     map[string]int
	rejected *rejection
	route    []Action
}

func newPlan(r request) (*plan, error) {
	if r.Endgame == nil {
		return nil, fmt.Errorf("缺少残局状态 endgame")
	}
	if err := r.Endgame.valid(r); err != nil {
		return nil, err
	}
	if err := r.Endgame.Limits.valid(); err != nil {
		return nil, err
	}
	m, err := resume(r, *r.Endgame)
	if err != nil {
		return nil, err
	}
	return &plan{match: m, state: *r.Endgame, limits: r.Endgame.Limits, used: map[string]int{"quick": 0, "wing": 0}, route: r.Route}, nil
}

func limitLeft(max, used int) int {
	if max < 0 {
		return -1
	}
	return max - used
}

// playBall plays one proposed ball and updates the attack ledger from the
// route home actually executed. A ball that would execute an exhausted route
// is refused before it changes anything.
func (p *plan) playBall(a Action) error {
	if p.winner != "" {
		return fmt.Errorf("比赛已结束")
	}
	if len(p.rallies) >= p.limits.Balls {
		return fmt.Errorf("已用满续打球数")
	}
	if a.Swap != nil {
		return fmt.Errorf("残局不换人")
	}
	if err := a.valid(); err != nil {
		return err
	}
	trial := p.clone()
	rr := trial.play(a)
	trial.rallies = append(trial.rallies, rr)
	style := executedStyle(a, rr)
	if style != "" {
		max := limitValue(map[string]*int{"quick": p.limits.Quick, "wing": p.limits.Wing}[style])
		if max >= 0 && p.used[style] >= max {
			return fmt.Errorf("%s次数已耗尽，这一球不能执行%s", attackName(style), attackName(style))
		}
	}
	p.match = trial
	if style != "" {
		p.used[style]++
	}
	return nil
}
