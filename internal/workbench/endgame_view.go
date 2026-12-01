package workbench

import (
	"fmt"
	"sort"
)

// nextChoice is one selectable next decision with the attack ledger it would
// leave. A ball that would execute an exhausted route carries a Reason and is
// refused before it can change anything.
type nextChoice struct {
	Action    Action `json:"action"`
	QuickLeft *int   `json:"quickLeft,omitempty"`
	WingLeft  *int   `json:"wingLeft,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// endgameView is the live ledger shown while trialing and after import.
// Attack use is only charged for routes the home side actually executed, so
// these counters are always the referee's, never the client's.
type endgameView struct {
	Played     int          `json:"played"`
	Balls      int          `json:"balls"`
	BallsUsed  int          `json:"ballsUsed"`
	BallsLeft  int          `json:"ballsLeft"`
	TotalBalls int          `json:"totalBalls"`
	QuickUsed  int          `json:"quickUsed"`
	QuickLeft  *int         `json:"quickLeft,omitempty"`
	WingUsed   int          `json:"wingUsed"`
	WingLeft   *int         `json:"wingLeft,omitempty"`
	NextDraw   int          `json:"nextDraw"`
	Status     string       `json:"status"`
	Situation  string       `json:"situation,omitempty"`
	Choices    []nextChoice `json:"choices,omitempty"`
	Rejected   *rejection   `json:"rejected,omitempty"`
}

type rejection struct {
	Ball   int    `json:"ball"`
	Action Action `json:"action"`
	Reason string `json:"reason"`
}

// view summarizes where the endgame stands. Choices map each selectable
// decision to the attack uses it would leave if played next, which lets the UI
// warn before a ball is wasted.
func (p *plan) view() endgameView {
	v := endgameView{
		Played:     p.state.Played,
		Balls:      p.limits.Balls,
		BallsUsed:  len(p.rallies),
		BallsLeft:  p.limits.Balls - len(p.rallies),
		TotalBalls: p.state.Played + p.limits.Balls,
		QuickUsed:  p.used["quick"],
		QuickLeft:  leftFor(limitValue(p.limits.Quick), p.used["quick"]),
		WingUsed:   p.used["wing"],
		WingLeft:   leftFor(limitValue(p.limits.Wing), p.used["wing"]),
		NextDraw:   p.random.draws(),
		Rejected:   p.rejected,
	}
	switch {
	case p.winner == "home":
		v.Status = "won"
	case p.winner == "away" || v.BallsLeft <= 0:
		v.Status = "failed"
	default:
		v.Status = "playing"
	}
	v.Situation = situation(p)
	if v.Status == "playing" {
		v.Choices = p.choosing()
	}
	return v
}

// choosing lists selectable decisions. A choice whose first ball would execute
// an exhausted route is still shown, marked with a Reason, so the caller can
// refuse it without disturbing the match.
func (p *plan) choosing() []nextChoice {
	out := []nextChoice{}
	for _, a := range endgameChoices(p.server) {
		c := nextChoice{Action: a}
		trial := p.clone()
		rr := trial.play(a)
		trial.rallies = append(trial.rallies, rr)
		style := executedStyle(a, rr)
		q, w := p.used["quick"], p.used["wing"]
		if style == "quick" {
			q++
		}
		if style == "wing" {
			w++
		}
		c.QuickLeft = leftFor(limitValue(p.limits.Quick), q)
		c.WingLeft = leftFor(limitValue(p.limits.Wing), w)
		if style != "" {
			max := limitValue(map[string]*int{"quick": p.limits.Quick, "wing": p.limits.Wing}[style])
			if max >= 0 && p.used[style] >= max {
				c.Reason = fmt.Sprintf("%s次数已耗尽，这一球会被拒绝", attackName(style))
			}
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return actionKey(out[i].Action) < actionKey(out[j].Action) })
	return out
}

func actionKey(a Action) string { return a.Receive + "/" + a.Attack + "/" + a.Block }

func situation(p *plan) string {
	serving := "主队发球"
	if p.server == "away" {
		serving = "客队发球，主队接发"
	}
	return fmt.Sprintf("第 %d 球前：主队 %d : %d 客队，%s", p.state.Played+len(p.rallies)+1, p.home, p.away, serving)
}
