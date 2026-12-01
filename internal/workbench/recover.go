package workbench

import (
	"fmt"
	"sort"
	"strings"
)

// 纸质记分卡接管（recovery）：
//
// 电脑没有存回放，教练只凭纸质记分卡上的盘制、当前比分、发球方和赛前
// 名单顺序，按本项目原有的判胜（score.go）与换发轮转（rotation.go）规则
// 反推中断时点双方仍可能的轮位。场边补认（SightingClue）与记分台补录
// 某球得分方（RallyClue）都是叠加在事实之上的约束；约束把相容的比分
// 过程与轮位组合逐步排除，直到双方六个位置都唯一，才允许接管。

const (
	sideHome = "home"
	sideAway = "away"

	recoverStatusReady     = "ready"
	recoverStatusAmbiguous = "ambiguous"

	recoverCodeInvalid       = "invalid"
	recoverCodeUnreachable   = "unreachable"
	recoverCodeContradiction = "contradiction"
	recoverCodeEnded         = "ended"
	recoverCodeNotReady      = "not-ready"

	recoverHintSighting = "sighting"
	recoverHintRally    = "rally"

	recoverMaxFatigue = 40
)

// RecoveryError 让 HTTP 层与调用方按机器可读 code 区分
// 输入非法 / 比分不可达 / 资料矛盾 / 比赛已结束 / 尚未唯一。
type RecoveryError struct {
	Code string
	Msg  string
}

func (e *RecoveryError) Error() string { return e.Msg }

func recoveryError(code, format string, args ...any) *RecoveryError {
	return &RecoveryError{Code: code, Msg: fmt.Sprintf(format, args...)}
}

// SightingClue 是“场边补认”：Side 队 Slot（1–6）轮位上的球员。
// 用 Player（名单下标；主队为 Players 下标、客队为内置 visitors 下标）
// 或 Name 指定均可；Name 非空时按姓名解析。
type SightingClue struct {
	Side   string `json:"side"`
	Slot   int    `json:"slot"`
	Player int    `json:"player,omitempty"`
	Name   string `json:"name,omitempty"`
}

// RallyClue 是“记分台补录”：第 Number 球（从 1 起按时间顺序）由 Winner 得分。
type RallyClue struct {
	Number int    `json:"number"`
	Winner string `json:"winner"`
}

// RecoverInput 是一次恢复分析的全部输入。Seed/Fatigue 只在 BuildTakeover
// 构造接管请求时使用；AnalyzeRecovery 只做轮位推理。
type RecoverInput struct {
	Target      int            `json:"target"`
	Home        int            `json:"home"`
	Away        int            `json:"away"`
	Server      string         `json:"server"`
	FirstServer string         `json:"firstServer,omitempty"`
	Players     []Player       `json:"players"`
	Sightings   []SightingClue `json:"sightings,omitempty"`
	RallyClues  []RallyClue    `json:"rallyClues,omitempty"`
	Seed        int64          `json:"seed,omitempty"`
	Fatigue     []int          `json:"fatigue,omitempty"`
}

// SlotOption 是某个轮位上仍可能的一名球员。
type SlotOption struct {
	Player int    `json:"player"`
	Name   string `json:"name"`
	Worlds int64  `json:"worlds"`
}

// SlotView 是一个轮位的候选球员集合；Unique 为 true 表示该位已被资料锁定。
type SlotView struct {
	Slot    int          `json:"slot"`
	Unique  bool         `json:"unique"`
	Options []SlotOption `json:"options"`
}

// SideView 汇总一方六个轮位的候选情况。
type SideView struct {
	Side   string     `json:"side"`
	Unique bool       `json:"unique"`
	Slots  []SlotView `json:"slots"`
}

// Placement 是一组与现有资料相容的双方轮位（各自由赛前顺序轮转 offset 次）。
type Placement struct {
	OffsetHome int    `json:"offsetHome"`
	OffsetAway int    `json:"offsetAway"`
	HomeLine   [6]int `json:"homeLine"`
	AwayLine   [6]int `json:"awayLine"`
	Home       []Spot `json:"home"`
	Away       []Spot `json:"away"`
	Worlds     int64  `json:"worlds"`
}

// HintAnswer 是建议核对的一条线索的某个可能答案，以及采纳后剩余的站位组合数。
type HintAnswer struct {
	Player     int    `json:"player,omitempty"`
	Name       string `json:"name,omitempty"`
	Winner     string `json:"winner,omitempty"`
	Placements int    `json:"placements"`
	Worlds     int64  `json:"worlds"`
	Narrowing  bool   `json:"narrowing"`
}

// ClueHint 是系统提示教练去核对的一项线索；至少有一个相容答案能排除站位。
type ClueHint struct {
	Kind     string       `json:"kind"`
	Side     string       `json:"side,omitempty"`
	Slot     int          `json:"slot,omitempty"`
	Number   int          `json:"number,omitempty"`
	Question string       `json:"question"`
	Answers  []HintAnswer `json:"answers"`
}

// VerifiedState 是双方站位唯一后核实的接管盘点。
type VerifiedState struct {
	Target      int    `json:"target"`
	Home        int    `json:"home"`
	Away        int    `json:"away"`
	Server      string `json:"server"`
	FirstServer string `json:"firstServer"`
	RallyBase   int    `json:"rallyBase"`
	HomeLine    [6]int `json:"homeLine"`
	AwayLine    [6]int `json:"awayLine"`
	HomeSpots   []Spot `json:"homeLineup"`
	AwaySpots   []Spot `json:"awayLineup"`
}

// RecoverReport 是恢复分析结果。Status 为 ready 时 Ready=true 且 Verified 非空。
type RecoverReport struct {
	Status      string         `json:"status"`
	Target      int            `json:"target"`
	Home        int            `json:"home"`
	Away        int            `json:"away"`
	Server      string         `json:"server"`
	FirstServer string         `json:"firstServer"`
	RallyCount  int            `json:"rallyCount"`
	WorldCount  int64          `json:"worldCount"`
	Placements  []Placement    `json:"placements"`
	HomeView    SideView       `json:"homeView"`
	AwayView    SideView       `json:"awayView"`
	Ready       bool           `json:"ready"`
	Verified    *VerifiedState `json:"verified,omitempty"`
	Hint        *ClueHint      `json:"hint,omitempty"`
	Suggestions []ClueHint     `json:"suggestions"`
}

// normalSighting 是归一化后的补认：直接给出该方最终轮位的轮转偏移。
type normalSighting struct {
	Side   string
	Offset int
}

type recoverySpec struct {
	target, home, away, rallies int
	server, first               string
	players                     []Player
	sightings                   []normalSighting
	rallyAt                     map[int]string
}

// AnalyzeRecovery 按现有资料枚举仍可能的双方轮位并给出下一步核对建议。
// 资料矛盾、比分不可达或比赛已结束时返回 *RecoveryError。
func AnalyzeRecovery(in RecoverInput) (*RecoverReport, error) {
	spec, err := prepareRecovery(in)
	if err != nil {
		return nil, err
	}
	if matchDecided(spec.target, spec.home, spec.away) {
		return nil, recoveryError(recoverCodeEnded, "当前比分 %d:%d 已满足判胜条件（目标 %d 分、领先两分或封顶 %d），比赛已经结束，不能接管",
			spec.home, spec.away, spec.target, spec.target+5)
	}

	// 先只用盘制/比分/发球方（含开局发球方）验证可达性。
	baseAgg, _ := solveRecovery(spec, nil)
	if len(baseAgg) == 0 {
		return nil, recoveryError(recoverCodeUnreachable,
			"比分 %d:%d、当前%s发球、开局%s先发，在目标 %d 分的原判胜与换发规则下不可达",
			spec.home, spec.away, sideNameCN(spec.server), sideNameCN(spec.first), spec.target)
	}

	agg, _ := solveRecovery(spec, spec.rallyAt)
	agg = filterSightings(agg, spec.sightings)
	if len(agg) == 0 {
		return nil, recoveryError(recoverCodeContradiction,
			"补认的轮位球员或补录的得分球与记分卡事实不相容：没有任何一套站位能同时满足全部资料，请核对或撤回冲突线索")
	}
	var total int64
	for _, count := range agg {
		total += count
	}
	report := buildReport(spec, agg, total)
	if report.Ready {
		return report, nil
	}
	hint, suggestions := buildHints(spec, agg)
	report.Hint = hint
	report.Suggestions = suggestions
	return report, nil
}

// BuildTakeover 在站位唯一时构造可直接交给 run 的接管请求（含新种子与体力）。
func BuildTakeover(in RecoverInput) (*request, *RecoverReport, error) {
	report, err := AnalyzeRecovery(in)
	if err != nil {
		return nil, report, err
	}
	if !report.Ready || report.Verified == nil {
		return nil, report, recoveryError(recoverCodeNotReady, "双方站位仍不唯一，尚不能接管；请按提示补认轮位或补录得分球")
	}
	if in.Seed < 1 || in.Seed > 99999999 {
		return nil, report, recoveryError(recoverCodeInvalid, "接管后需要另选 1–99999999 之间的新种子")
	}
	if len(in.Players) < 6 || len(in.Players) > 10 {
		return nil, report, recoveryError(recoverCodeInvalid, "接管需要 6–10 人的赛前名单与顺序")
	}
	names := map[string]bool{}
	for _, p := range in.Players {
		if !p.valid() || names[p.Name] {
			return nil, report, recoveryError(recoverCodeInvalid, "球员姓名必须唯一，各能力范围 1–99")
		}
		names[p.Name] = true
	}
	fatigue := in.Fatigue
	if len(fatigue) == 0 {
		fatigue = make([]int, len(in.Players))
	}
	if len(fatigue) != len(in.Players) {
		return nil, report, recoveryError(recoverCodeInvalid, "录入体力人数（%d）与名单人数（%d）不一致", len(fatigue), len(in.Players))
	}
	for i, f := range fatigue {
		if f < 0 || f > recoverMaxFatigue {
			return nil, report, recoveryError(recoverCodeInvalid, "第 %d 名球员的疲劳值须在 0–40 之间", i+1)
		}
	}
	v := report.Verified
	req := &request{
		Seed:    in.Seed,
		Target:  in.Target,
		Players: in.Players,
		Actions: []Action{},
		Resume: &Resume{
			Home:        v.Home,
			Away:        v.Away,
			Server:      v.Server,
			FirstServer: v.FirstServer,
			HomeLine:    v.HomeLine,
			AwayLine:    v.AwayLine,
			Fatigue:     append([]int(nil), fatigue...),
			RallyBase:   v.RallyBase,
		},
	}
	return req, report, nil
}

func prepareRecovery(in RecoverInput) (*recoverySpec, error) {
	if in.Target < 5 || in.Target > 25 {
		return nil, recoveryError(recoverCodeInvalid, "盘制目标分需在 5–25 之间")
	}
	if in.Home < 0 || in.Away < 0 {
		return nil, recoveryError(recoverCodeInvalid, "比分不能为负")
	}
	if in.Home > in.Target+5 || in.Away > in.Target+5 {
		return nil, recoveryError(recoverCodeUnreachable, "比分超过目标分加五的盘制上限，记分卡可能抄录有误")
	}
	server, err := normalizeSide(in.Server, "当前发球方")
	if err != nil {
		return nil, recoveryError(recoverCodeInvalid, "%v", err)
	}
	first := sideHome
	if strings.TrimSpace(in.FirstServer) != "" {
		first, err = normalizeSide(in.FirstServer, "开局发球方")
		if err != nil {
			return nil, recoveryError(recoverCodeInvalid, "%v", err)
		}
	}
	if len(in.Players) != 0 {
		if len(in.Players) < 6 || len(in.Players) > 10 {
			return nil, recoveryError(recoverCodeInvalid, "赛前名单需为 6–10 人")
		}
		names := map[string]bool{}
		for _, p := range in.Players {
			if !p.valid() || names[p.Name] {
				return nil, recoveryError(recoverCodeInvalid, "球员姓名必须唯一，各能力范围 1–99")
			}
			names[p.Name] = true
		}
	}

	spec := &recoverySpec{
		target:  in.Target,
		home:    in.Home,
		away:    in.Away,
		rallies: in.Home + in.Away,
		server:  server,
		first:   first,
		players: in.Players,
		rallyAt: map[int]string{},
	}

	for _, c := range in.RallyClues {
		w, err := normalizeSide(c.Winner, "第 %d 球的得分方", c.Number)
		if err != nil {
			return nil, recoveryError(recoverCodeInvalid, "%v", err)
		}
		if c.Number < 1 || c.Number > spec.rallies {
			return nil, recoveryError(recoverCodeInvalid, "第 %d 球超出当前比分对应的 %d 球总数", c.Number, spec.rallies)
		}
		if prev, ok := spec.rallyAt[c.Number]; ok && prev != w {
			return nil, recoveryError(recoverCodeContradiction, "第 %d 球既补录为主队得分又补录为客队得分，资料自相矛盾", c.Number)
		}
		spec.rallyAt[c.Number] = w
	}

	for _, s := range in.Sightings {
		side, err := normalizeSide(s.Side, "补认球员所属方")
		if err != nil {
			return nil, recoveryError(recoverCodeInvalid, "%v", err)
		}
		if s.Slot < 1 || s.Slot > 6 {
			return nil, recoveryError(recoverCodeInvalid, "轮位编号需在 1–6 之间")
		}
		idx, err := resolveSighting(s, side, in.Players)
		if err != nil {
			return nil, err
		}
		offset := mod6(idx - (s.Slot - 1))
		spec.sightings = append(spec.sightings, normalSighting{Side: side, Offset: offset})
	}
	return spec, nil
}

// resolveSighting 把一条补认解析为该方赛前顺序中的球员下标（0–5）。
func resolveSighting(s SightingClue, side string, players []Player) (int, error) {
	names := make([]string, 6)
	if side == sideHome {
		if len(players) < 6 {
			return -1, recoveryError(recoverCodeInvalid, "补认主队球员需要先提供赛前名单和顺序")
		}
		for i := 0; i < 6; i++ {
			names[i] = players[i].Name
		}
	} else {
		for i, p := range visitors {
			names[i] = p.Name
		}
	}

	if strings.TrimSpace(s.Name) != "" {
		name := strings.TrimSpace(s.Name)
		for i, n := range names {
			if n == name {
				return i, nil
			}
		}
		// 名字落在主队替补席：与“此前没换过人”的前提冲突。
		if side == sideHome {
			for i := 6; i < len(players); i++ {
				if players[i].Name == name {
					return -1, recoveryError(recoverCodeContradiction, "“%s”在赛前名单的替补区；已确认此前没换过人，不可能出现在轮位上", name)
				}
			}
		}
		return -1, recoveryError(recoverCodeContradiction, "%s 赛前顺序的六个首发中找不到球员“%s”", sideNameCN(side), name)
	}
	if s.Player < 0 || s.Player > 5 {
		return -1, recoveryError(recoverCodeInvalid, "%s第 %d 号位补认的球员下标 %d 不在赛前首发顺序内", sideNameCN(side), s.Slot, s.Player)
	}
	return s.Player, nil
}

// solveRecovery 用与 match.award/sideout 完全相同的规则做动态规划，
// 枚举长度恰为 home+away、比分恰为 (home,away)、终局发球方为 server 的
// 全部胜者序列，并把终态按双方轮转偏移聚合成站位组合。
// rallyAt 为额外/已录的“第 n 球得分方”约束；传 nil 表示不加球线索。
func solveRecovery(spec *recoverySpec, rallyAt map[int]string) (map[[2]int]int64, int64) {
	type state struct {
		i  int
		h  int
		s  string
		oh int
		oa int
	}
	dp := map[state]int64{{i: 0, h: 0, s: spec.first, oh: 0, oa: 0}: 1}

	for n := 1; n <= spec.rallies; n++ {
		next := map[state]int64{}
		fixed, hasFixed := rallyAt[n]
		for st, count := range dp {
			winners := []string{sideHome, sideAway}
			if hasFixed {
				winners = []string{fixed}
			}
			for _, w := range winners {
				nh := st.h
				if w == sideHome {
					nh++
				}
				ns, noh, noa := st.s, st.oh, st.oa
				if w != st.s {
					// 换发：得分的接发球方轮转一位并成为新发球方。
					if w == sideHome {
						noh = mod6(st.oh + 1)
					} else {
						noa = mod6(st.oa + 1)
					}
					ns = w
				}
				na := n - nh
				// 真实比赛在判胜那一刻就结束；若某前缀已结束而后面还有球，
				// 该序列不可能属于这张进行中的记分卡。
				if n < spec.rallies && matchDecided(spec.target, nh, na) {
					continue
				}
				key := state{i: n, h: nh, s: ns, oh: noh, oa: noa}
				next[key] += count
			}
		}
		dp = next
		if len(dp) == 0 {
			return map[[2]int]int64{}, 0
		}
	}

	agg := map[[2]int]int64{}
	var total int64
	for st, count := range dp {
		if st.h != spec.home || st.s != spec.server {
			continue
		}
		key := [2]int{st.oh, st.oa}
		agg[key] += count
		total += count
	}
	return agg, total
}

func filterSightings(agg map[[2]int]int64, sightings []normalSighting) map[[2]int]int64 {
	if len(sightings) == 0 {
		return agg
	}
	out := map[[2]int]int64{}
	for pair, count := range agg {
		ok := true
		for _, s := range sightings {
			off := pair[0]
			if s.Side == sideAway {
				off = pair[1]
			}
			if off != s.Offset {
				ok = false
				break
			}
		}
		if ok {
			out[pair] = count
		}
	}
	return out
}

func rotationLine(offset int) [6]int {
	var line [6]int
	for slot := 0; slot < 6; slot++ {
		line[slot] = mod6(slot + offset)
	}
	return line
}

func mod6(x int) int {
	return ((x % 6) + 6) % 6
}

func sideNameCN(side string) string {
	if side == sideHome {
		return "主队"
	}
	return "客队"
}

func normalizeSide(raw, what string, args ...any) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, " ", "")
	switch s {
	case "home", "h", "1", "主", "主队", "主场", "home team", "hometeam":
		return sideHome, nil
	case "away", "a", "0", "客", "客队", "客场", "visitor", "visitors", "away team", "awayteam":
		return sideAway, nil
	default:
		if len(args) > 0 {
			return "", fmt.Errorf(what+"取值无效（需为 home/away 或 主/客）", args...)
		}
		return "", fmt.Errorf("%s取值无效（需为 home/away 或 主/客）", what)
	}
}

// homePlayerName 取主队赛前顺序中的球员名；名单缺失时给出可核对的占位名。
func homePlayerName(players []Player, idx int) string {
	if idx >= 0 && idx < len(players) && players[idx].Name != "" {
		return players[idx].Name
	}
	return fmt.Sprintf("主队%d号", idx+1)
}

func awayPlayerName(idx int) string {
	if idx >= 0 && idx < len(visitors) {
		return visitors[idx].Name
	}
	return fmt.Sprintf("客队%d号", idx+1)
}

func placementSpots(line [6]int, players []Player, away bool) []Spot {
	out := make([]Spot, 6)
	for slot, idx := range line {
		name := awayPlayerName(idx)
		if !away {
			name = homePlayerName(players, idx)
		}
		out[slot] = Spot{Slot: slot + 1, Index: idx, Name: name, Fatigue: 0}
	}
	return out
}

func sortedPairs(agg map[[2]int]int64) [][2]int {
	pairs := make([][2]int, 0, len(agg))
	for p := range agg {
		pairs = append(pairs, p)
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i][0] != pairs[j][0] {
			return pairs[i][0] < pairs[j][0]
		}
		return pairs[i][1] < pairs[j][1]
	})
	return pairs
}

func buildReport(spec *recoverySpec, agg map[[2]int]int64, total int64) *RecoverReport {
	pairs := sortedPairs(agg)
	rep := &RecoverReport{
		Status:      recoverStatusAmbiguous,
		Target:      spec.target,
		Home:        spec.home,
		Away:        spec.away,
		Server:      spec.server,
		FirstServer: spec.first,
		RallyCount:  spec.rallies,
		WorldCount:  total,
		Placements:  []Placement{},
		Suggestions: []ClueHint{},
	}
	for _, p := range pairs {
		hl := rotationLine(p[0])
		al := rotationLine(p[1])
		rep.Placements = append(rep.Placements, Placement{
			OffsetHome: p[0], OffsetAway: p[1],
			HomeLine: hl, AwayLine: al,
			Home:   placementSpots(hl, spec.players, false),
			Away:   placementSpots(al, nil, true),
			Worlds: agg[p],
		})
	}
	rep.HomeView = buildSideView(spec, rep.Placements, sideHome)
	rep.AwayView = buildSideView(spec, rep.Placements, sideAway)
	rep.Ready = len(pairs) == 1
	if rep.Ready {
		pl := rep.Placements[0]
		rep.Status = recoverStatusReady
		rep.Hint = nil
		rep.Suggestions = []ClueHint{}
		rep.Verified = &VerifiedState{
			Target: spec.target, Home: spec.home, Away: spec.away,
			Server: spec.server, FirstServer: spec.first, RallyBase: spec.rallies,
			HomeLine: pl.HomeLine, AwayLine: pl.AwayLine,
			HomeSpots: pl.Home, AwaySpots: pl.Away,
		}
	}
	return rep
}

func buildSideView(spec *recoverySpec, placements []Placement, side string) SideView {
	view := SideView{Side: side, Slots: make([]SlotView, 6)}
	for slot := 0; slot < 6; slot++ {
		byPlayer := map[int]*SlotOption{}
		order := []int{}
		for _, pl := range placements {
			line := pl.HomeLine
			if side == sideAway {
				line = pl.AwayLine
			}
			idx := line[slot]
			opt, ok := byPlayer[idx]
			if !ok {
				name := homePlayerName(spec.players, idx)
				if side == sideAway {
					name = awayPlayerName(idx)
				}
				order = append(order, idx)
				byPlayer[idx] = &SlotOption{Player: idx, Name: name}
				opt = byPlayer[idx]
			}
			opt.Worlds += pl.Worlds
		}
		sort.Ints(order)
		opts := make([]SlotOption, 0, len(order))
		for _, idx := range order {
			opts = append(opts, *byPlayer[idx])
		}
		view.Slots[slot] = SlotView{Slot: slot + 1, Unique: len(opts) == 1, Options: opts}
	}
	view.Unique = true
	for _, sv := range view.Slots {
		if !sv.Unique {
			view.Unique = false
			break
		}
	}
	return view
}

// hintCandidate 是内部排序用的候选线索。
type hintCandidate struct {
	hint        ClueHint
	worst       int
	narrowCount int
	order       int
}

func buildHints(spec *recoverySpec, agg map[[2]int]int64) (*ClueHint, []ClueHint) {
	candidates := []hintCandidate{}
	order := 0

	// 两类线索都生成候选：场边补认轮位球员（直接锁定该方偏移），
	// 记分台补录某球得分方（沿换发链排除过程与站位）。
	for _, side := range []string{sideHome, sideAway} {
		for slot := 1; slot <= 6; slot++ {
			c := buildSightingHint(spec, agg, side, slot, order)
			order++
			if c != nil {
				candidates = append(candidates, *c)
			}
		}
	}
	for n := 1; n <= spec.rallies; n++ {
		if _, recorded := spec.rallyAt[n]; recorded {
			continue
		}
		c := buildRallyHint(spec, agg, n, order)
		order++
		if c != nil {
			candidates = append(candidates, *c)
		}
	}
	if len(candidates) == 0 {
		return nil, []ClueHint{}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].worst != candidates[j].worst {
			return candidates[i].worst < candidates[j].worst
		}
		if candidates[i].narrowCount != candidates[j].narrowCount {
			return candidates[i].narrowCount > candidates[j].narrowCount
		}
		return candidates[i].order < candidates[j].order
	})
	ranked := make([]ClueHint, 0, len(candidates))
	for _, c := range candidates {
		ranked = append(ranked, c.hint)
	}
	primary := ranked[0]
	return &primary, diverseHints(ranked, 8)
}

// diverseHints 在按信息量排序的候选中取 limit 项，并保证两类线索都有
// 代表（若存在），方便教练单独补录或交叉使用。
func diverseHints(ranked []ClueHint, limit int) []ClueHint {
	if len(ranked) <= limit {
		return append([]ClueHint{}, ranked...)
	}
	picked := []ClueHint{ranked[0]}
	seenKind := map[string]bool{ranked[0].Kind: true}
	for _, h := range ranked[1:] {
		if len(picked) >= limit {
			break
		}
		if !seenKind[h.Kind] {
			picked = append(picked, h)
			seenKind[h.Kind] = true
		}
	}
	for _, h := range ranked[1:] {
		if len(picked) >= limit {
			break
		}
		dup := false
		for _, p := range picked {
			if p.Kind == h.Kind && p.Side == h.Side && p.Slot == h.Slot && p.Number == h.Number {
				dup = true
				break
			}
		}
		if !dup {
			picked = append(picked, h)
		}
	}
	return picked
}

func branchStats(agg map[[2]int]int64) (placements int, worlds int64) {
	placements = len(agg)
	for _, c := range agg {
		worlds += c
	}
	return
}

func buildSightingHint(spec *recoverySpec, agg map[[2]int]int64, side string, slot int, order int) *hintCandidate {
	k := slot - 1
	// 该位上出现的不同球员及其对应的该方偏移。
	type option struct {
		player int
		offset int
	}
	seen := map[int]bool{}
	options := []option{}
	for p := range agg {
		off := p[0]
		if side == sideAway {
			off = p[1]
		}
		player := mod6(k + off)
		if !seen[player] {
			seen[player] = true
			options = append(options, option{player: player, offset: off})
		}
	}
	if len(options) <= 1 {
		return nil
	}
	sort.Slice(options, func(i, j int) bool { return options[i].player < options[j].player })

	totalPairs := len(agg)
	answers := []HintAnswer{}
	worst, narrow := 0, 0
	for _, op := range options {
		branch := map[[2]int]int64{}
		for p, cnt := range agg {
			off := p[0]
			if side == sideAway {
				off = p[1]
			}
			if off == op.offset {
				branch[p] = cnt
			}
		}
		pl, wd := branchStats(branch)
		narrowing := pl < totalPairs
		if narrowing {
			narrow++
		}
		if pl > worst {
			worst = pl
		}
		name := homePlayerName(spec.players, op.player)
		if side == sideAway {
			name = awayPlayerName(op.player)
		}
		answers = append(answers, HintAnswer{Player: op.player, Name: name, Placements: pl, Worlds: wd, Narrowing: narrowing})
	}
	serveNote := ""
	if side == spec.server && slot == 1 {
		serveNote = "（1 号位正是当前发球位）"
	}
	q := fmt.Sprintf("请场边核对%s %d 号位轮位上的球员%s：", sideNameCN(side), slot, serveNote)
	h := ClueHint{Kind: recoverHintSighting, Side: side, Slot: slot, Question: q, Answers: answers}
	return &hintCandidate{hint: h, worst: worst, narrowCount: narrow, order: order}
}

func buildRallyHint(spec *recoverySpec, agg map[[2]int]int64, n int, order int) *hintCandidate {
	answers := []HintAnswer{}
	worst, narrow := 0, 0
	for _, w := range []string{sideHome, sideAway} {
		merged := map[int]string{}
		for k, v := range spec.rallyAt {
			merged[k] = v
		}
		merged[n] = w
		branch, _ := solveRecovery(spec, merged)
		branch = filterSightings(branch, spec.sightings)
		pl, wd := branchStats(branch)
		narrowing := pl < len(agg)
		if narrowing {
			narrow++
		}
		if pl > worst {
			worst = pl
		}
		answers = append(answers, HintAnswer{Winner: w, Name: sideNameCN(w), Placements: pl, Worlds: wd, Narrowing: narrowing})
	}
	if narrow == 0 {
		return nil // 两种答案都不能排除站位，不值得提示
	}
	q := fmt.Sprintf("请记分台核对第 %d 球由哪一方得分：", n)
	h := ClueHint{Kind: recoverHintRally, Number: n, Question: q, Answers: answers}
	return &hintCandidate{hint: h, worst: worst, narrowCount: narrow, order: order}
}
