package workbench

// request is the single JSON shape accepted by /api/run, /api/endgame and
// /api/trial.
//
// A plain match replay sets actions. An endgame plan sets limits (and
// optionally through, the number of existing rallies to keep). An imported
// endgame sets endgame and either its own actions or the proven route; the
// roster, seed and target travel with it so the very same rallies can be
// re-derived anywhere.
type request struct {
	Seed    int64         `json:"seed"`
	Target  int           `json:"target"`
	Players []Player      `json:"players"`
	Actions []Action      `json:"actions"`
	Through *int          `json:"through,omitempty"`
	Limits  *limits       `json:"limits,omitempty"`
	Endgame *endgameState `json:"endgame,omitempty"`
	Route   []Action      `json:"route,omitempty"`
}

// result is a finished or in-progress match. For endgame requests the view
// carries the referee ledger; plain replays leave it empty.
type result struct {
	Home    int          `json:"home"`
	Away    int          `json:"away"`
	Server  string       `json:"server"`
	Winner  string       `json:"winner"`
	Swaps   int          `json:"swaps"`
	Lineup  []Spot       `json:"lineup"`
	Bench   []Spot       `json:"bench"`
	Rallies []Rally      `json:"rallies"`
	View    *endgameView `json:"view,omitempty"`
}
