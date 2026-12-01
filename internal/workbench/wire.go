package workbench

type request struct {
	Seed          int64          `json:"seed"`
	Players       []Player       `json:"players"`
	Actions       []Action       `json:"actions"`
	Intermissions []Intermission `json:"intermissions"`
}

// Therapy 把一个理疗时段（1–4）登记给一名球员。
type Therapy struct {
	Segment int `json:"segment"`
	Player  int `json:"player"`
}

// Intermission 是两局之间的局间安排。未确认时只作为工作台的规划草稿，
// 确认后 Therapy 才会真正扣减疲劳并开启下一局。
type Intermission struct {
	Lineup      [6]int    `json:"lineup"`
	Available   [][]int   `json:"available"`
	Goals       []int     `json:"goals"`
	Relax       *int      `json:"relax,omitempty"`
	RelaxedGoal *int      `json:"relaxedGoal,omitempty"`
	Therapy     []Therapy `json:"therapy"`
	Confirmed   bool      `json:"confirmed"`
}

type SetResult struct {
	Number int    `json:"number"`
	Target int    `json:"target"`
	Home   int    `json:"home"`
	Away   int    `json:"away"`
	Winner string `json:"winner"`
}

type result struct {
	State        string            `json:"state"`
	HomeWins     int               `json:"homeWins"`
	AwayWins     int               `json:"awayWins"`
	Home         int               `json:"home"`
	Away         int               `json:"away"`
	Server       string            `json:"server"`
	Swaps        int               `json:"swaps"`
	Sets         []SetResult       `json:"sets"`
	Lineup       []Spot            `json:"lineup"`
	Bench        []Spot            `json:"bench"`
	Rallies      []Rally           `json:"rallies"`
	Intermission *IntermissionView `json:"intermission,omitempty"`
}
