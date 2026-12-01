package workbench

type request struct {
	Seed    int64    `json:"seed"`
	Target  int      `json:"target"`
	Players []Player `json:"players"`
	Actions []Action `json:"actions"`
	// Resume 是纸质记分卡接管时核实的赛前盘点状态。存在时 run 不再从
	// 0:0、主队先发的新盘开始，而是从该比分/球权/轮位/体力继续，
	// 并用顶层 Seed（接管后另选的新种子）驱动接管后的随机抽样。
	Resume *Resume `json:"resume,omitempty"`
	// Checkpoint/Restore 是 Resume 的等价别名，便于外部存档与测试使用。
	Checkpoint *Resume `json:"checkpoint,omitempty"`
	Restore    *Resume `json:"restore,omitempty"`
}

// Resume 保存接管时点已经核实的事实。HomeLine 为主队六个轮位上的
// Players 下标（必须是赛前首发顺序 0..5 的一个轮转），AwayLine 为
// 客队内置名单 visitors 的 0..5 轮转；Fatigue 与 Players 等长，
// 取值 0–40。RallyBase 是接管前已打的球数（= Home+Away）。
type Resume struct {
	Home        int    `json:"home"`
	Away        int    `json:"away"`
	Server      string `json:"server"`
	FirstServer string `json:"firstServer,omitempty"`
	HomeLine    [6]int `json:"homeLine"`
	AwayLine    [6]int `json:"awayLine"`
	Fatigue     []int  `json:"fatigue,omitempty"`
	RallyBase   int    `json:"rallyBase,omitempty"`
}

type result struct {
	Home    int     `json:"home"`
	Away    int     `json:"away"`
	Server  string  `json:"server"`
	Winner  string  `json:"winner"`
	Swaps   int     `json:"swaps"`
	Lineup  []Spot  `json:"lineup"`
	Bench   []Spot  `json:"bench"`
	Rallies []Rally `json:"rallies"`
}

// normalizeAliases 把 request 上的等价盘点字段归一到 Resume。
func (r *request) normalizeAliases() {
	if r.Resume == nil {
		switch {
		case r.Checkpoint != nil:
			r.Resume = r.Checkpoint
		case r.Restore != nil:
			r.Resume = r.Restore
		}
	}
}
