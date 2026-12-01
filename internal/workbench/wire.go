package workbench

type request struct {
	Seed    int64    `json:"seed"`
	Target  int      `json:"target"`
	Players []Player `json:"players"`
	Actions []Action `json:"actions"`

	// MaxSwaps 可选地覆盖每场换人上限；缺省为项目简化规则的 3 次。
	MaxSwaps int `json:"maxSwaps,omitempty"`

	// 输入兼容别名。
	SwapLimit       int `json:"swapLimit,omitempty"`
	SubstitutionCap int `json:"substitutionCap,omitempty"`
}

// InjuryPlayer 记录一名伤退球员及其离开的缺位。
type InjuryPlayer struct {
	Player   int    `json:"player"`
	Name     string `json:"name"`
	Slot     int    `json:"slot"`
	Duty     string `json:"duty"`
	DutyName string `json:"dutyName"`
}

// FillRecord 记录“谁补了哪个缺位”。
type FillRecord struct {
	Slot          int    `json:"slot"`
	Duty          string `json:"duty"`
	DutyName      string `json:"dutyName"`
	InjuredPlayer int    `json:"injuredPlayer"`
	InjuredName   string `json:"injuredName"`
	Player        int    `json:"player"`
	Name          string `json:"name"`
}

// InjuryEpisode 是一次死球伤退登记到整组确认（或缺员判负）的完整回放记录，
// 用于核对谁补了哪个缺位、时点以及退场球员之后是否再上场。
type InjuryEpisode struct {
	ID           int            `json:"id"`
	AfterRally   int            `json:"afterRally"` // 伤退发生在第几个已打球之后（死球时点）
	AtRally      int            `json:"atRally"`    // 处理完成后下一球的球号
	Home         int            `json:"home"`       // 死球时主队比分
	Away         int            `json:"away"`       // 死球时客队比分
	Server       string         `json:"server"`     // 死球时发球方（刚换发球权后可对照）
	Status       string         `json:"status"`     // resolved=整组补齐；forfeit=缺员判负
	Reason       string         `json:"reason,omitempty"`
	Message      string         `json:"message,omitempty"`
	EndedAtRally int            `json:"endedAtRally"` // 事件结束时点：补齐=下一球号；判负=最后已打球号
	Injured      []InjuryPlayer `json:"injured"`
	Fills        []FillRecord   `json:"fills"`

	// Substitutions 是 Fills 的兼容别名（谁补了哪个缺位）。
	Substitutions []FillRecord `json:"substitutions,omitempty"`
	// EndedAt 是 EndedAtRally 的兼容别名。
	EndedAt int `json:"endedAt,omitempty"`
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

	// 伤退补位审计与缺员结局。
	Episodes       []InjuryEpisode `json:"episodes"`
	Retired        []InjuryPlayer  `json:"retired"`
	EndReason      string          `json:"endReason,omitempty"` // score=正常达分结束；shortage=缺员判负
	RemainingSwaps int             `json:"remainingSwaps"`
	MaxSwaps       int             `json:"maxSwaps"`

	// 兼容别名：Events/Injured 与 Episodes/Retired 同内容；
	// Forfeit/Shortage 表示是否以缺员判负结束。
	Events   []InjuryEpisode `json:"events,omitempty"`
	Injured  []InjuryPlayer  `json:"injured,omitempty"`
	Forfeit  bool            `json:"forfeit,omitempty"`
	Shortage bool            `json:"shortage,omitempty"`
}
