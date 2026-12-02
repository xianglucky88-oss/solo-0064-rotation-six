package workbench

// 近网争球（轮转六人）计时与裁决模型。
//
// 时间一律以整数毫秒计：只有双方在同一毫秒都接触“当时的球”才算同触。
// 试算推荐只读取给定原球路与起跳时段，不修改输入与比赛状态；实战核算则按
// 真正碰到的球（含改道后的球路）推进，并把触球时刻、各队触数、得分与轮转
// 写入可保存、可重开核对的记录。

import (
	"fmt"
	"math"
)

// ContestCoordinate 是场地坐标系中的一个三维点，单位米。
// 球网平面为 x=0：主队场地 x<0，客队场地 x>0；
// y 沿球网方向（边线在 y=±Width/2）；z 为距地面高度。
type ContestCoordinate struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// ContestBallPoint 是原球路上的一个整数毫秒关键帧。
type ContestBallPoint struct {
	T int     `json:"t"` // 整数毫秒
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// ContestBallTrack 是来球球路，按 T 严格递增的关键帧分段线性插值。
type ContestBallTrack struct {
	Radius float64            `json:"radius,omitempty"` // 球半径（米），仅作记录，触球判定以可触范围为准
	Points []ContestBallPoint `json:"points"`
}

// ContestTimeWindow 是某一方的可选起跳时段，闭区间，单位整数毫秒。
type ContestTimeWindow struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// ReachPlayer 描述一名球员“起跳后的可触范围”。
//
// 起跳时刻为 JumpMs；接触时刻为整数毫秒 t，令偏移 d=t-JumpMs。
//   - Mode="parabola"（默认）：触球参考点为 (X,Y,StandingReach+JumpHeight*sin(πd/AirMs))，
//     球与该点的三维距离不超过 ReachRadius 即够到。
//   - Mode="box"：在偏移窗口内，球只需落在以 (X,Y) 为心、ReachRadius 为半径的
//     水平圆柱且高度在 [ReachZMin,ReachZMax] 内。
type ReachPlayer struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	X             float64  `json:"x"`
	Y             float64  `json:"y"`
	Mode          string   `json:"mode,omitempty"` // parabola | box，默认 parabola
	ReachRadius   float64  `json:"reachRadius,omitempty"`
	StandingReach float64  `json:"standingReach,omitempty"`
	JumpHeight    float64  `json:"jumpHeight,omitempty"`
	AirMs         int      `json:"airMs,omitempty"`
	OffsetMin     int      `json:"offsetMin,omitempty"`
	OffsetMax     int      `json:"offsetMax,omitempty"`
	ReachZMin     *float64 `json:"reachZMin,omitempty"`
	ReachZMax     *float64 `json:"reachZMax,omitempty"`
}

// ContestSide 是一方在争球练习中的给定信息。
type ContestSide struct {
	Window       ContestTimeWindow `json:"window"`
	Players      []ReachPlayer     `json:"players"`
	ContestantID string            `json:"contestantId,omitempty"` // 客队上网争球球员；单人可省略
	Touches      int               `json:"touches,omitempty"`      // 进入本球争球前本队已累计的连续触数
	Rotation     []string          `json:"rotation,omitempty"`     // 六个站位（slot1..6）球员姓名，用于轮转核对
}

// ContestCourt 是场地尺寸（米），默认标准排球场每侧 9×9、网高 2.43。
type ContestCourt struct {
	Length    float64 `json:"length,omitempty"`    // 沿 x 总长（默认 18）
	Width     float64 `json:"width,omitempty"`     // 沿 y 宽（默认 9）
	NetHeight float64 `json:"netHeight,omitempty"` // 默认 2.43
}

// ContestRedirectPolicy 控制一次触球后改道球路的确定性生成。
type ContestRedirectPolicy struct {
	FlightMs        int      `json:"flightMs,omitempty"`        // 触球到落地的飞行毫秒，默认 700
	HorizontalSpeed float64  `json:"horizontalSpeed,omitempty"` // 水平速度（米/毫秒），默认 0.006
	ApexZ           float64  `json:"apexZ,omitempty"`           // 改道弧线顶点高度，默认接触高度+0.35（至少 3.0）
	SoloToward      string   `json:"soloToward,omitempty"`      // opponent（默认）| same | home | away
	SameToward      string   `json:"sameToward,omitempty"`      // auto（默认，沿来球水平方向）| reverse | home | away
	LandingX        *float64 `json:"landingX,omitempty"`        // 显式落点 x（可选）
	LandingY        *float64 `json:"landingY,omitempty"`        // 显式落点 y（可选）
}

// ContestMatchContext 是实战核算时的比赛状态，得分与轮转照原规则换发。
type ContestMatchContext struct {
	Target       int      `json:"target,omitempty"` // 短盘目标分，默认 11（沿用 5–25 校验）
	HomeScore    int      `json:"homeScore"`
	AwayScore    int      `json:"awayScore"`
	Server       string   `json:"server,omitempty"` // home | away，默认 home
	HomeRotation []string `json:"homeRotation,omitempty"`
	AwayRotation []string `json:"awayRotation,omitempty"`
}

// ContestInput 是争球练习的完整给定输入：来球、双方可触范围、双方起跳时段。
type ContestInput struct {
	Label    string                `json:"label,omitempty"`
	Court    ContestCourt          `json:"court,omitempty"`
	Ball     ContestBallTrack      `json:"ball"`
	Home     ContestSide           `json:"home"`
	Away     ContestSide           `json:"away"`
	Redirect ContestRedirectPolicy `json:"redirect,omitempty"`
	Match    ContestMatchContext   `json:"match,omitempty"`
}

// ContestSelection 是一次实战核算选定的主队队员与双方实际起跳时刻。
type ContestSelection struct {
	HomePlayerID string `json:"homePlayerId"`
	HomeJumpMs   int    `json:"homeJumpMs"`
	AwayPlayerID string `json:"awayPlayerId,omitempty"` // 缺省用 away.contestantId
	AwayJumpMs   int    `json:"awayJumpMs"`
}

// ContestPlayRequest 是 POST /api/contest/play 的请求体。
type ContestPlayRequest struct {
	Scenario  ContestInput     `json:"scenario"`
	Selection ContestSelection `json:"selection"`
}

// ContestContactEvent 是这一球的一次实际触球记录。
type ContestContactEvent struct {
	Seq             int    `json:"seq"`
	Ms              int    `json:"ms"`   // 实际触球毫秒（整数）
	Side            string `json:"side"` // home | away | same
	Kind            string `json:"kind"` // same=双方同拍；solo=单方单独触球
	PlayerID        string `json:"playerId,omitempty"`
	PlayerName      string `json:"playerName,omitempty"`
	OtherPlayerID   string `json:"otherPlayerId,omitempty"` // 同触时另一方球员
	OtherPlayerName string `json:"otherPlayerName,omitempty"`
	Note            string `json:"note,omitempty"`
}

// ContestScoreSnapshot 记录得分与轮转的前后快照。
type ContestScoreSnapshot struct {
	Target       int      `json:"target,omitempty"`
	HomeScore    int      `json:"homeScore"`
	AwayScore    int      `json:"awayScore"`
	Server       string   `json:"server"`
	HomeRotation []string `json:"homeRotation"`
	AwayRotation []string `json:"awayRotation"`
}

// ContestRecord 是一次争球实战核算的可保存、可重开核对记录。
type ContestRecord struct {
	Version        int                   `json:"version"`
	ID             string                `json:"id,omitempty"`
	SavedAt        string                `json:"savedAt,omitempty"`
	Label          string                `json:"label,omitempty"`
	Scenario       ContestInput          `json:"scenario"`
	Selection      ContestSelection      `json:"selection"`
	Contacts       []ContestContactEvent `json:"contacts"`
	HomeTouches    int                   `json:"homeTouches"`      // 核算后主队连续触数
	AwayTouches    int                   `json:"awayTouches"`      // 核算后客队连续触数
	Outcome        string                `json:"outcome"`          // same_reset | in_court_continue | point | fault
	Winner         string                `json:"winner,omitempty"` // home | away
	Reason         string                `json:"reason"`
	OutSide        string                `json:"outSide,omitempty"`    // 同触/出界归属侧
	ReturnSide     string                `json:"returnSide,omitempty"` // 同触后回到哪侧场内
	ScoreBefore    ContestScoreSnapshot  `json:"scoreBefore"`
	ScoreAfter     ContestScoreSnapshot  `json:"scoreAfter"`
	MatchWinner    string                `json:"matchWinner,omitempty"`    // 若本球导致整盘结束，记录胜方
	Recommendation *RecommendResult      `json:"recommendation,omitempty"` // 同一情景的推荐（便于核对是否按推荐实战）
}

// ContestRecordSummary 是已存记录列表项。
type ContestRecordSummary struct {
	ID         string `json:"id"`
	SavedAt    string `json:"savedAt"`
	Label      string `json:"label"`
	HomePlayer string `json:"homePlayer"`
	HomeJumpMs int    `json:"homeJumpMs"`
	AwayJumpMs int    `json:"awayJumpMs"`
	Count      int    `json:"count,omitempty"`
	Outcome    string `json:"outcome"`
	Winner     string `json:"winner,omitempty"`
	HomeScore  int    `json:"homeScore"`
	AwayScore  int    `json:"awayScore"`
}

const contestRecordVersion = 1

// 规则常量。
const (
	contestEpsilon = 1e-9
	maxWindowSpan  = 60000 // 单个起跳时段最多 60000ms，防止枚举失控
	maxTrackSpan   = 120000
	maxResolveStep = 24
)

func contestCourtDefaults(c ContestCourt) ContestCourt {
	if c.Length <= 0 {
		c.Length = 18
	}
	if c.Width <= 0 {
		c.Width = 9
	}
	if c.NetHeight <= 0 {
		c.NetHeight = 2.43
	}
	return c
}

func (p *ReachPlayer) normalize(defaultAir int) {
	if p.Mode == "" {
		p.Mode = "parabola"
	}
	if p.ReachRadius <= 0 {
		p.ReachRadius = 0.5
	}
	if p.StandingReach <= 0 {
		p.StandingReach = 2.3
	}
	if p.JumpHeight < 0 {
		p.JumpHeight = 0
	}
	if p.AirMs <= 0 {
		p.AirMs = defaultAir
	}
	if p.OffsetMax == 0 && p.OffsetMin == 0 {
		p.OffsetMax = p.AirMs
	}
	if p.OffsetMax < p.OffsetMin {
		p.OffsetMax = p.OffsetMin
	}
	if p.Mode == "box" {
		if p.ReachZMax == nil {
			z := p.StandingReach + p.JumpHeight
			p.ReachZMax = &z
		}
		if p.ReachZMin == nil {
			z := 0.0
			p.ReachZMin = &z
		}
	}
}

// normalize 填充默认值（原地），供试算与实战共用。
func (in *ContestInput) normalize() {
	in.Court = contestCourtDefaults(in.Court)
	if in.Redirect.FlightMs <= 0 {
		in.Redirect.FlightMs = 700
	}
	if in.Redirect.HorizontalSpeed <= 0 {
		in.Redirect.HorizontalSpeed = 0.006
	}
	if in.Redirect.ApexZ <= 0 {
		in.Redirect.ApexZ = 0
	}
	if in.Redirect.SoloToward == "" {
		in.Redirect.SoloToward = "opponent"
	}
	if in.Redirect.SameToward == "" {
		in.Redirect.SameToward = "auto"
	}
	for i := range in.Home.Players {
		in.Home.Players[i].normalize(600)
	}
	for i := range in.Away.Players {
		in.Away.Players[i].normalize(600)
	}
	if in.Match.Target <= 0 {
		in.Match.Target = 11
	}
	if in.Match.Server == "" {
		in.Match.Server = "home"
	}
}

func finiteCoord(c ContestCoordinate) bool {
	return isFiniteFloat(c.X) && isFiniteFloat(c.Y) && isFiniteFloat(c.Z)
}

// isFiniteFloat 兼容 Go 1.22（math.IsFinite 自 1.24 才有）。
func isFiniteFloat(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// validate 校验情景；normalize 应先调用。
func (in ContestInput) validate() error {
	if len(in.Ball.Points) < 2 {
		return fmt.Errorf("来球至少需要两个关键帧")
	}
	for i, pt := range in.Ball.Points {
		if !finiteCoord(ContestCoordinate{pt.X, pt.Y, pt.Z}) {
			return fmt.Errorf("来球第 %d 帧坐标必须为有限数", i+1)
		}
		if i > 0 && pt.T <= in.Ball.Points[i-1].T {
			return fmt.Errorf("来球关键帧时间必须严格递增（第 %d 帧）", i+1)
		}
	}
	if span := in.Ball.Points[len(in.Ball.Points)-1].T - in.Ball.Points[0].T; span > maxTrackSpan {
		return fmt.Errorf("来球时间跨度不能超过 %d 毫秒", maxTrackSpan)
	}
	if err := in.Home.Window.validate("主队"); err != nil {
		return err
	}
	if err := in.Away.Window.validate("客队"); err != nil {
		return err
	}
	if len(in.Home.Players) == 0 {
		return fmt.Errorf("主队至少需要一名可选队员")
	}
	if len(in.Away.Players) == 0 {
		return fmt.Errorf("客队至少需要一名上网队员")
	}
	if err := validatePlayers(in.Home.Players, "主队"); err != nil {
		return err
	}
	if err := validatePlayers(in.Away.Players, "客队"); err != nil {
		return err
	}
	if _, err := in.awayContestant(); err != nil {
		return err
	}
	if in.Match.Server != "home" && in.Match.Server != "away" {
		return fmt.Errorf("发球方只能是 home 或 away")
	}
	if in.Match.Target < 5 || in.Match.Target > 25 {
		return fmt.Errorf("目标分需在 5–25 之间")
	}
	if in.Match.HomeScore < 0 || in.Match.AwayScore < 0 {
		return fmt.Errorf("比分不能为负")
	}
	return nil
}

func (w ContestTimeWindow) validate(side string) error {
	if w.Start < 0 || w.End < 0 {
		return fmt.Errorf("%s起跳时段不能为负毫秒", side)
	}
	if w.Start > w.End {
		return fmt.Errorf("%s起跳时段起点晚于终点", side)
	}
	if w.End-w.Start > maxWindowSpan {
		return fmt.Errorf("%s起跳时段跨度不能超过 %d 毫秒", side, maxWindowSpan)
	}
	return nil
}

func validatePlayers(ps []ReachPlayer, side string) error {
	seen := map[string]bool{}
	for i, p := range ps {
		if p.ID == "" {
			return fmt.Errorf("%s第 %d 名队员缺少 id", side, i+1)
		}
		if p.Name == "" {
			return fmt.Errorf("%s队员 %s 缺少姓名", side, p.ID)
		}
		if seen[p.ID] {
			return fmt.Errorf("%s队员 id 重复：%s", side, p.ID)
		}
		seen[p.ID] = true
		if !isFiniteFloat(p.X) || !isFiniteFloat(p.Y) || p.ReachRadius < 0 || p.StandingReach < 0 || p.JumpHeight < 0 {
			return fmt.Errorf("%s队员 %s 的可触范围参数无效", side, p.ID)
		}
		if p.Mode != "parabola" && p.Mode != "box" {
			return fmt.Errorf("%s队员 %s 的 reach.mode 只能是 parabola 或 box", side, p.ID)
		}
	}
	return nil
}

func (in ContestInput) homePlayer(id string) (ReachPlayer, int, error) {
	for i, p := range in.Home.Players {
		if p.ID == id {
			return p, i, nil
		}
	}
	return ReachPlayer{}, -1, fmt.Errorf("主队队员不存在：%s", id)
}

func (in ContestInput) awayContestant() (ReachPlayer, error) {
	if in.Away.ContestantID != "" {
		for _, p := range in.Away.Players {
			if p.ID == in.Away.ContestantID {
				return p, nil
			}
		}
		return ReachPlayer{}, fmt.Errorf("客队争球队员不存在：%s", in.Away.ContestantID)
	}
	if len(in.Away.Players) == 1 {
		return in.Away.Players[0], nil
	}
	return ReachPlayer{}, fmt.Errorf("客队有多名队员时必须指定 away.contestantId")
}

// ballAt 在整数毫秒 t 对原球路（或改道球路）做分段线性插值。
func ballAt(tracks []ContestBallPoint, t int) (ContestCoordinate, bool) {
	if len(tracks) == 0 || t < tracks[0].T || t > tracks[len(tracks)-1].T {
		return ContestCoordinate{}, false
	}
	// 二分定位段。
	lo, hi := 0, len(tracks)-1
	for lo < hi {
		mid := (lo + hi) / 2
		if tracks[mid].T <= t {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	j := lo - 1
	if j < 0 {
		j = 0
	}
	a, b := tracks[j], tracks[minInt(j+1, len(tracks)-1)]
	if a.T == b.T {
		return ContestCoordinate{a.X, a.Y, a.Z}, true
	}
	frac := float64(t-a.T) / float64(b.T-a.T)
	return ContestCoordinate{
		X: a.X + (b.X-a.X)*frac,
		Y: a.Y + (b.Y-a.Y)*frac,
		Z: a.Z + (b.Z-a.Z)*frac,
	}, true
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func dist3(a, b ContestCoordinate) float64 {
	dx, dy, dz := a.X-b.X, a.Y-b.Y, a.Z-b.Z
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}
