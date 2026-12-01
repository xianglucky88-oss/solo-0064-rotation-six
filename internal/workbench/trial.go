package workbench

import "fmt"

// trialResult is what /api/trial returns. The ledger view carries ball counts,
// attack uses still available, the rejected attempt and the next decisions, so
// the creator and the teammate see the same referee state.
type trialResult struct {
	Home    int         `json:"home"`
	Away    int         `json:"away"`
	Server  string      `json:"server"`
	Winner  string      `json:"winner"`
	Lineup  []Spot      `json:"lineup"`
	Bench   []Spot      `json:"bench"`
	Rallies []Rally     `json:"rallies"`
	View    endgameView `json:"view"`
	Route   []Action    `json:"route,omitempty"`
}

func (p *plan) output() trialResult {
	return trialResult{
		Home:    p.home,
		Away:    p.away,
		Server:  p.server,
		Winner:  p.winner,
		Lineup:  spots(p.line[:], p.players, p.fatigue),
		Bench:   p.bench(),
		Rallies: p.rallies,
		View:    p.view(),
		Route:   p.route,
	}
}

// trial plays proposed actions against a saved endgame and reports the ledger.
// Every submitted ball is judged on its own, so playing a different ball from
// the suggested route is allowed as long as the limits hold; the route is
// echoed back for reference but never played automatically. An imported share
// therefore starts at the cut and can be followed ball by ball.
//
// A refused ball is reported with unchanged state, never as a request error;
// only a malformed endgame file is refused outright.
func trial(r request) (trialResult, error) {
	if err := validate(r); err != nil {
		return trialResult{}, err
	}
	if r.Limits != nil || r.Through != nil {
		return trialResult{}, fmt.Errorf("试玩请把限制放在 endgame.limits 里")
	}
	if r.Endgame == nil {
		return trialResult{}, fmt.Errorf("试玩需要 endgame 状态")
	}
	if err := checkShare(r); err != nil {
		return trialResult{}, err
	}
	p, err := newPlan(r)
	if err != nil {
		return trialResult{}, err
	}
	p.replay(r.Actions)
	out := p.output()
	if p.winner == "" {
		out.Route = r.Route
	}
	return out, nil
}
