package workbench

type request struct {
	Seed     int64    `json:"seed"`
	Target   int      `json:"target"`
	Mode     string   `json:"mode,omitempty"`
	Format   string   `json:"format,omitempty"`
	GameMode string   `json:"gameMode,omitempty"`
	Players  []Player `json:"players"`
	Actions  []Action `json:"actions"`
}
type result struct {
	Home    int       `json:"home"`
	Away    int       `json:"away"`
	Server  string    `json:"server"`
	Winner  string    `json:"winner"`
	Swaps   int       `json:"swaps"`
	Mode    string    `json:"mode"`
	Next    *NextBall `json:"next,omitempty"`
	Notes   []string  `json:"notes,omitempty"`
	Lineup  []Spot    `json:"lineup"`
	Bench   []Spot    `json:"bench"`
	Rallies []Rally   `json:"rallies"`
}

// NextBall describes the ball the workbench should play next. It is used by
// the 青训三球制 so the UI and archive reopen flow know which drill slot is
// coming; the normal format always reports its single formal rally slot.
type NextBall struct {
	Stage       string `json:"stage"`
	Group       int    `json:"group"`
	FeedTo      string `json:"feedTo,omitempty"`
	SwapAllowed bool   `json:"swapAllowed"`
	Label       string `json:"label"`
}
