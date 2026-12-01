package workbench

type request struct {
	Seed      int64    `json:"seed"`
	Target    int      `json:"target"`
	Players   []Player `json:"players"`
	Actions   []Action `json:"actions"`
	Opponent  string   `json:"opponent,omitempty"` // 客队自动打法："" / classic（原有循环）或 scout（观察本场实际球路）
	Mode      string   `json:"mode,omitempty"`     // 打法选择的兼容字段
	AwayStyle string   `json:"awayStyle,omitempty"`
	Strategy  string   `json:"strategy,omitempty"`
}
type result struct {
	Home       int     `json:"home"`
	Away       int     `json:"away"`
	Server     string  `json:"server"`
	Winner     string  `json:"winner"`
	Swaps      int     `json:"swaps"`
	Opponent   string  `json:"opponent"`
	Lineup     []Spot  `json:"lineup"`
	AwayLineup []Spot  `json:"awayLineup,omitempty"`
	Bench      []Spot  `json:"bench"`
	Rallies    []Rally `json:"rallies"`
}
