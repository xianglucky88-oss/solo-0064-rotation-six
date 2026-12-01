package workbench

type request struct {
	Seed     int64           `json:"seed"`
	Target   int             `json:"target"`
	Players  []Player        `json:"players"`
	Practice *PracticeConfig `json:"practice,omitempty"`
	Actions  []Action        `json:"actions"`
}
type result struct {
	Home     int             `json:"home"`
	Away     int             `json:"away"`
	Server   string          `json:"server"`
	Winner   string          `json:"winner"`
	Swaps    int             `json:"swaps"`
	Lineup   []Spot          `json:"lineup"`
	Bench    []Spot          `json:"bench"`
	Practice *PracticeReport `json:"practice,omitempty"`
	Rallies  []Rally         `json:"rallies"`
}
