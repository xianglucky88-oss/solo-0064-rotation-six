package workbench

import "fmt"

// limits are the challenge rules attached to an endgame: how many further
// rallies may be played and how often the home side may execute a quick or
// wing attack. A nil attack limit leaves that route unrestricted.
type limits struct {
	Balls int  `json:"balls"`
	Quick *int `json:"quick,omitempty"`
	Wing  *int `json:"wing,omitempty"`
}

func limitValue(max *int) int {
	if max == nil {
		return -1
	}
	return *max
}

func leftFor(max, used int) *int {
	if max < 0 {
		return nil
	}
	left := max - used
	if left < 0 {
		left = 0
	}
	return &left
}

func (l limits) valid() error {
	if l.Balls < 1 || l.Balls > 5 {
		return fmt.Errorf("续打球数必须在 1–5 之间")
	}
	if l.Quick != nil && *l.Quick < 0 {
		return fmt.Errorf("快攻次数不能为负")
	}
	if l.Wing != nil && *l.Wing < 0 {
		return fmt.Errorf("边攻次数不能为负")
	}
	return nil
}

// endgameState is the complete continuation state cut from a live match:
// score, service possession, both rotations, the home lineup, fatigue and the
// number of random samples already consumed. Swaps are frozen, so play
// continues with the same six players.
type endgameState struct {
	Home     int    `json:"home"`
	Away     int    `json:"away"`
	Server   string `json:"server"`
	Swaps    int    `json:"swaps"`
	Line     [6]int `json:"line"`
	AwayLine [6]int `json:"awayLine"`
	Fatigue  []int  `json:"fatigue"`
	Draws    int    `json:"draws"`
	Played   int    `json:"played"`
	Limits   limits `json:"limits"`
}

func (e endgameState) valid(r request) error {
	if e.Server != "home" && e.Server != "away" {
		return fmt.Errorf("残局发球方无效")
	}
	if e.Home < 0 || e.Away < 0 || e.Played < 0 || e.Draws < 0 {
		return fmt.Errorf("残局比分或进度无效")
	}
	if e.Draws != 2*e.Played {
		return fmt.Errorf("残局随机进度与已打球数不一致")
	}
	if e.Played+e.Limits.Balls > 60 {
		return fmt.Errorf("原有 %d 球加续打 %d 球超过 60 球上限", e.Played, e.Limits.Balls)
	}
	if decided(e.Home, e.Away, r.Target) {
		return fmt.Errorf("残局在截取时已经分出胜负")
	}
	if len(e.Fatigue) != len(r.Players) {
		return fmt.Errorf("残局体力与名单不匹配")
	}
	for _, i := range e.Line {
		if i < 0 || i >= len(r.Players) {
			return fmt.Errorf("残局主队阵容超出名单")
		}
	}
	for _, i := range e.AwayLine {
		if i < 0 || i >= len(r.Players) {
			return fmt.Errorf("残局客队阵容超出名单")
		}
	}
	return nil
}

// executedStyle reports which home attack route was actually executed. Home
// only attacks when it receives, and an away serve ace skips the attack
// entirely. A block kill of the home attack still counts as execution.
func executedStyle(a Action, r Rally) string {
	if r.Server != "away" || r.Pass < .145 {
		return ""
	}
	if a.Attack == "quick" || a.Attack == "wing" {
		return a.Attack
	}
	return ""
}

func attackName(style string) string {
	if style == "quick" {
		return "快攻"
	}
	return "边攻"
}

// routeStep is one ball of a proven winning route with the ledger it leaves.
type routeStep struct {
	Ball      int    `json:"ball"`
	Action    Action `json:"action"`
	Result    Rally  `json:"result"`
	QuickLeft *int   `json:"quickLeft,omitempty"`
	WingLeft  *int   `json:"wingLeft,omitempty"`
}

// endgamePlan answers a creation request. Exportable is false whenever the
// search found no winning route inside the limits, and Share is nil in that
// case: a plan that cannot be won is never handed out.
type endgamePlan struct {
	Endgame    endgameState `json:"endgame"`
	Lineup     []Spot       `json:"lineup"`
	Bench      []Spot       `json:"bench"`
	TotalBalls int          `json:"totalBalls"`
	Exportable bool         `json:"exportable"`
	Route      []routeStep  `json:"route,omitempty"`
	Share      *request     `json:"share,omitempty"`
	Reason     string       `json:"reason,omitempty"`
}

// createEndgame cuts an unfinished match at a rally boundary and searches for
// a winning continuation inside the limits. The plan is only exportable when
// such a route exists; the share carries the roster, the cut state and the
// winning route, so a teammate can import it and play the route ball by ball.
func createEndgame(r request) (endgamePlan, error) {
	if err := validate(r); err != nil {
		return endgamePlan{}, err
	}
	if r.Endgame != nil {
		return endgamePlan{}, fmt.Errorf("生成残局不需要再提供 endgame 字段")
	}
	if r.Limits == nil {
		return endgamePlan{}, fmt.Errorf("生成残局需要 limits")
	}
	if err := r.Limits.valid(); err != nil {
		return endgamePlan{}, err
	}
	through := lastUnfinished(r)
	if r.Through != nil {
		through = *r.Through
	}
	if through < 0 || through > len(r.Actions) {
		return endgamePlan{}, fmt.Errorf("截取球数必须在 0–%d 之间", len(r.Actions))
	}
	m := newMatch(r)
	for i, a := range r.Actions[:through] {
		if m.winner != "" {
			return endgamePlan{}, fmt.Errorf("第 %d 球时比赛已结束，残局必须截在未分胜负处", i+1)
		}
		if err := a.valid(); err != nil {
			return endgamePlan{}, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		if err := m.substitute(a.Swap); err != nil {
			return endgamePlan{}, fmt.Errorf("第 %d 球：%w", i+1, err)
		}
		m.rallies = append(m.rallies, m.play(a))
	}
	if m.winner != "" {
		return endgamePlan{}, fmt.Errorf("比赛已经分出胜负，残局必须选在未分胜负的回合末尾")
	}
	// Past substitutions are part of the original match and are already baked
	// into the frozen lineup. From the cut onward no swap is allowed.
	total := through + r.Limits.Balls
	if total > 60 {
		return endgamePlan{}, fmt.Errorf("原有 %d 球加续打 %d 球共 %d 球，超过 60 球上限", through, r.Limits.Balls, total)
	}

	state := m.snapshot()
	state.Played = through
	state.Draws = m.random.draws()
	state.Limits = *r.Limits

	plan := endgamePlan{
		Endgame:    state,
		Lineup:     spots(m.line[:], m.players, m.fatigue),
		Bench:      m.bench(),
		TotalBalls: total,
	}
	base, err := resume(r, state)
	if err != nil {
		return endgamePlan{}, err
	}
	route, ok := solve(base, *r.Limits)
	if !ok {
		plan.Reason = "在限制内没有可行的获胜路线，不能导出"
		return plan, nil
	}
	steps, err := verifyRoute(base.clone(), route, *r.Limits)
	if err != nil {
		return endgamePlan{}, err
	}
	plan.Exportable = true
	plan.Route = steps
	plan.Share = &request{
		Seed:    r.Seed,
		Target:  r.Target,
		Players: r.Players,
		Endgame: &state,
		Route:   route,
	}
	return plan, nil
}

// lastUnfinished finds the longest prefix of the replay whose match has not
// been decided. That is the natural cut for an endgame: the tail after the
// first winning ball is not part of play.
func lastUnfinished(r request) int {
	m := newMatch(r)
	through := 0
	for i, a := range r.Actions {
		if m.winner != "" || a.valid() != nil {
			break
		}
		if err := m.substitute(a.Swap); err != nil {
			break
		}
		m.rallies = append(m.rallies, m.play(a))
		if m.winner == "" {
			through = i + 1
		}
	}
	return through
}

// endgameChoices lists the decisions that can change a rally outcome. When
// home receives, reception and attack matter. When home serves, only the
// block tactic changes the result, so a quick or wing selected then is never
// executed and cannot spend an attack use.
func endgameChoices(server string) []Action {
	out := []Action{}
	if server == "away" {
		for _, attack := range []string{"quick", "wing", "tip"} {
			for _, receive := range []string{"balanced", "deep", "short"} {
				out = append(out, Action{Receive: receive, Attack: attack, Block: "read"})
			}
		}
	}
	for _, block := range []string{"read", "commit", "spread"} {
		out = append(out, Action{Receive: "balanced", Attack: "wing", Block: block})
	}
	return out
}

func solve(m *match, l limits) ([]Action, bool) {
	return search(m, l, l.Balls, 0, 0)
}

// search depth-first explores continuations. A choice that would execute an
// attack route with no uses left is skipped: such a ball is rejected outright,
// so it can never be part of a verified route.
func search(m *match, l limits, left, quick, wing int) ([]Action, bool) {
	if m.winner == "home" {
		return nil, true
	}
	if m.winner == "away" || left <= 0 {
		return nil, false
	}
	for _, a := range endgameChoices(m.server) {
		// Ties come first, then deep, then short; quick before wing. The order
		// only decides which winning route is reported, never whether one exists.
		next := m.clone()
		rr := next.play(a)
		q, w := quick, wing
		if style := executedStyle(a, rr); style != "" {
			if style == "quick" {
				if limitValue(l.Quick) >= 0 && q >= limitValue(l.Quick) {
					continue
				}
				q++
			} else {
				if limitValue(l.Wing) >= 0 && w >= limitValue(l.Wing) {
					continue
				}
				w++
			}
		}
		if rest, ok := search(next, l, left-1, q, w); ok {
			return append([]Action{a}, rest...), true
		}
	}
	return nil, false
}

// verifyRoute replays the found route on a fresh copy of the endgame state and
// records the per-ball ledger teammates will see. It is the final guard: a
// route that breaks a limit or fails to win is refused and never exported.
func verifyRoute(m *match, route []Action, l limits) ([]routeStep, error) {
	if len(route) > l.Balls {
		return nil, fmt.Errorf("路线超过续打球数")
	}
	used := map[string]int{"quick": 0, "wing": 0}
	steps := make([]routeStep, 0, len(route))
	for i, a := range route {
		rr := m.play(a)
		m.rallies = append(m.rallies, rr)
		if style := executedStyle(a, rr); style != "" {
			used[style]++
			max := limitValue(map[string]*int{"quick": l.Quick, "wing": l.Wing}[style])
			if max >= 0 && used[style] > max {
				return nil, fmt.Errorf("路线第 %d 球超出%s次数限制", i+1, attackName(style))
			}
		}
		steps = append(steps, routeStep{
			Ball:      rr.Number,
			Action:    a,
			Result:    rr,
			QuickLeft: leftFor(limitValue(l.Quick), used["quick"]),
			WingLeft:  leftFor(limitValue(l.Wing), used["wing"]),
		})
	}
	if m.winner != "home" {
		return nil, fmt.Errorf("路线没有在限制内为主队取胜")
	}
	return steps, nil
}
