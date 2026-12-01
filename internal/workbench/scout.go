package workbench

import (
	"fmt"
	"strings"
)

// 客队自动打法。classic 是基线里的循环打法，所有旧请求（不带打法字段）都走它，
// 重放结果与历史版本逐球一致；scout 是会观察本场对抗的新打法：只依据已经
// 实际发起过的球决定下一球的拦网重点，并在自己接发时避开屡次被拦的攻路。
const (
	awayModeClassic = "classic"
	awayModeScout   = "scout"

	scoutRoleBlock  = "block"  // 本球客队发球、主队进攻，客队做拦防决策
	scoutRoleAttack = "attack" // 本球主队发球、客队接发进攻，客队做进攻选路

	// scoutWindowSize 是判断“主队反复使用哪条攻路”时回看的最近实际进攻球数。
	scoutWindowSize = 4
	// scoutFocusRepeat 是窗口内同一条实际攻路至少出现的次数，达到才确立拦网重点。
	scoutFocusRepeat = 3
	// scoutBlockedRepeat 是客队自己的某条攻路被拦防住的累计次数，达到后接发时避开。
	scoutBlockedRepeat = 2
	// scoutReadyBlockGrade 是“合适拦网人”的能力门槛（技能值 / 100）。
	scoutReadyBlockGrade = 0.70
)

// 回合结果原因（与 rally.go 中写入 Rally.Reason 的中文文案保持一致）。
const (
	rallyReasonAce    = "发球直接得分"
	rallyReasonAttack = "一攻得分"
	rallyReasonBlock  = "拦防转得分"
)

// attackPathOrder 给出攻路的固定优先次序，仅用于计数/能力打平时候选的确定性兜底。
var attackPathOrder = []string{"quick", "wing", "tip"}

var awayModeAliases = map[string]string{
	"":            awayModeClassic,
	"classic":     awayModeClassic,
	"default":     awayModeClassic,
	"normal":      awayModeClassic,
	"cycle":       awayModeClassic,
	"loop":        awayModeClassic,
	"legacy":      awayModeClassic,
	"steady":      awayModeClassic,
	"old":         awayModeClassic,
	"传统":          awayModeClassic,
	"经典":          awayModeClassic,
	"经典循环":        awayModeClassic,
	"循环":          awayModeClassic,
	"默认":          awayModeClassic,
	"原有":          awayModeClassic,
	"scout":       awayModeScout,
	"scouting":    awayModeScout,
	"scout-mode":  awayModeScout,
	"observe":     awayModeScout,
	"observation": awayModeScout,
	"observant":   awayModeScout,
	"adaptive":    awayModeScout,
	"adapt":       awayModeScout,
	"watch":       awayModeScout,
	"watching":    awayModeScout,
	"learn":       awayModeScout,
	"learning":    awayModeScout,
	"smart":       awayModeScout,
	"观察":          awayModeScout,
	"观察适应":        awayModeScout,
	"自适应":         awayModeScout,
	"侦察":          awayModeScout,
	"球探":          awayModeScout,
}

// parseAwayMode 从请求里所有打法别名字段中取第一个非空值并归一化。
// 第一个非空值无法识别时返回 ok=false，由校验层拒绝，避免静默退回旧打法。
func parseAwayMode(values ...string) (string, bool) {
	for _, value := range values {
		raw := strings.TrimSpace(value)
		if raw == "" {
			continue
		}
		mode, ok := awayModeAliases[strings.ToLower(raw)]
		if !ok {
			return "", false
		}
		return mode, true
	}
	return awayModeClassic, true
}

// PathTally 是一条攻路在已完成回合中的实际表现统计。
type PathTally struct {
	Played  int `json:"played"`  // 实际发起的次数（发球直接得分的回合不计）
	Scored  int `json:"scored"`  // 该攻路一攻得分次数
	Stopped int `json:"stopped"` // 该攻路被拦防/防守终结次数
	Window  int `json:"window"`  // 在最近判断窗口内出现的次数
}

// ScoutTrace 记录客队观察打法在某一球发出前定下的决策，以及它依据的已完成球。
// 所有字段都只来自本球之前的 m.rallies 与当前轮转站位，不含本球的指令或结果。
type ScoutTrace struct {
	Role          string               `json:"role"`                    // block | attack
	DecidedBall   int                  `json:"decidedBall"`             // 本决策对应的球号（1 起）
	BasedOn       []int                `json:"basedOn"`                 // 直接作为依据的已打球号
	Evidence      map[string]PathTally `json:"evidence,omitempty"`      // 相关攻路方向的累计实际统计
	ObservedFocus string               `json:"observedFocus,omitempty"` // 证据显示主队反复使用的攻路（不论当前能否执行）
	Focus         string               `json:"focus,omitempty"`         // 实际定下的拦网重点攻路
	Tactic        string               `json:"tactic,omitempty"`        // 实际交给拦网公式的方案 read|commit|spread
	Ready         bool                 `json:"ready"`                   // 当前轮转是否有执行该重点的合适拦网人
	Note          string               `json:"note,omitempty"`          // 中文决策说明，供回合明细/回放核对
	Choice        string               `json:"choice,omitempty"`        // attack 角色：客队本球实际选择的攻路
	Avoid         string               `json:"avoid,omitempty"`         // attack 角色：因屡次被拦而避开的攻路
	BlockerName   string               `json:"blockerName,omitempty"`   // block 角色：当前负责该重点的拦网人
	BlockerGrade  float64              `json:"blockerGrade,omitempty"`  // block 角色：拦网人能力值（0–1）
}

// actualAttackPlayed 报告该回合是否真的发起了进攻。
// 发球直接得分时 Rally.Attack 里仍可能记着某条进攻指令，但进攻根本没有打出，
// 这种“指令球”不能作为观察证据。
func (r Rally) actualAttackPlayed() bool {
	return r.Reason != rallyReasonAce
}

func (m *match) rallyByNumber(number int) (Rally, bool) {
	for _, r := range m.rallies {
		if r.Number == number {
			return r, true
		}
	}
	return Rally{}, false
}

func tailNumbers(balls []int, n int) []int {
	if len(balls) <= n {
		return append([]int(nil), balls...)
	}
	return append([]int(nil), balls[len(balls)-n:]...)
}

func cloneTallies(in map[string]PathTally) map[string]PathTally {
	if len(in) == 0 {
		return nil // 与 JSON omitempty 往返后的 nil 地图保持一致
	}
	out := make(map[string]PathTally, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// scoutEvidence 遍历已完成回合，按“实际进攻方”汇总每条攻路的真实表现。
// 返回主队进攻（客队拦防要观察的方向）与客队进攻（客队接发选路要观察的方向）
// 两组统计，以及各自实际发起进攻的球号序列。
func (m *match) scoutEvidence() (home, away map[string]PathTally, homeBalls, awayBalls []int) {
	home = map[string]PathTally{}
	away = map[string]PathTally{}
	for _, r := range m.rallies {
		if !r.actualAttackPlayed() {
			continue
		}
		var tally map[string]PathTally
		var balls *[]int
		if r.Server == "away" {
			// 客队发球 -> 主队接发并实际进攻，这是客队拦网观察的证据。
			tally, balls = home, &homeBalls
		} else {
			// 主队发球 -> 客队接发并实际进攻，这是客队进攻选路的证据。
			tally, balls = away, &awayBalls
		}
		t := tally[r.Attack]
		t.Played++
		if r.Winner != r.Server {
			// 非 Ace 回合中，进攻方得分时 Winner 是接发进攻方（与发球方相反）。
			t.Scored++
		} else {
			t.Stopped++
		}
		tally[r.Attack] = t
		*balls = append(*balls, r.Number)
	}
	return home, away, homeBalls, awayBalls
}

// rankFocus 在窗口频次基础上挑选最突出的攻路：先比窗口次数，再比累计打穿次数，
// 最后按固定攻路顺序兜底，保证同样历史永远得到同样选择。窗口内没有任何实际
// 进攻时返回空串（不能把“指令里出现过”当成观察到的攻路）。
func rankFocus(freq map[string]int, totals map[string]PathTally) string {
	best := ""
	bestFreq, bestScored := -1, -1
	for _, kind := range attackPathOrder {
		f := freq[kind]
		if f == 0 {
			continue
		}
		s := totals[kind].Scored
		if f > bestFreq || (f == bestFreq && s > bestScored) {
			best, bestFreq, bestScored = kind, f, s
		}
	}
	return best
}

// blockerReady 判断当前轮转 2 号位是否有执行观察重点的合适拦网人。
// 客队拦网强度在 blocking.go 中以轮转 2 号位拦网人为主，因此无论重点是
// 快攻（commit 盯快）还是边路（spread 扩边），都以该位置的能力门槛为准；
// 轮转把低能力球员转到 2 号位时，观察打法不硬套专项方案，重新回到阅读。
func (m *match) blockerReady() bool {
	return m.awayGrade(2, blockGrade) >= scoutReadyBlockGrade
}

// counterTactic 把观察到的攻路重点映射成现有拦网方案枚举：
// 盯快对应 commit（对 quick 有大幅加成），扩边对应 spread（对 wing 有加成），
// 吊球没有专门拦法，回到 read。
func counterTactic(kind string) string {
	switch kind {
	case "quick":
		return "commit"
	case "wing":
		return "spread"
	default:
		return "read"
	}
}

func pathName(kind string) string {
	switch kind {
	case "quick":
		return "快攻"
	case "wing":
		return "边路进攻"
	case "tip":
		return "吊球"
	default:
		return kind
	}
}

func blockRoleName(kind string) string {
	switch kind {
	case "quick":
		return "快拦/副攻"
	case "wing":
		return "边拦"
	default:
		return "拦网"
	}
}

// blockerDescriptor 返回当前轮转下负责拦防的 2 号位球员描述与其能力值，
// 写入回放明细，供核对“轮到有合适拦网人的站位”。
func (m *match) blockerDescriptor(kind string) (string, float64) {
	middle := visitors[m.awayLine[2]]
	grade := m.awayGrade(2, blockGrade)
	if kind == "wing" {
		side := visitors[m.awayLine[1]]
		return fmt.Sprintf("%s(2号位,拦网%d)、%s(1号位,拦网%d)", middle.Name, middle.Block, side.Name, side.Block), grade
	}
	return fmt.Sprintf("%s(2号位副攻,拦网%d)", middle.Name, middle.Block), grade
}

// blockScoutTrace 在本球发出前决定客队拦防重点。它只读取 m.rallies 中已完成
// 的回合与当前 awayLine，绝不读取本球 Action 里的进攻指令。
func (m *match) blockScoutTrace(ball int) *ScoutTrace {
	home, _, homeBalls, _ := m.scoutEvidence()
	based := tailNumbers(homeBalls, scoutWindowSize)

	freq := map[string]int{}
	for _, number := range based {
		if r, ok := m.rallyByNumber(number); ok {
			freq[r.Attack]++
		}
	}
	evidence := cloneTallies(home)
	for kind, count := range freq {
		t := evidence[kind]
		t.Window = count
		evidence[kind] = t
	}

	tr := &ScoutTrace{
		Role:        scoutRoleBlock,
		DecidedBall: ball,
		BasedOn:     based,
		Evidence:    evidence,
		Tactic:      "read",
		Ready:       true,
	}
	observed := rankFocus(freq, home)
	tr.ObservedFocus = observed
	if observed == "" || freq[observed] < scoutFocusRepeat {
		tr.Note = fmt.Sprintf("最近 %d 次实际进攻中同一攻路未重复到 %d 次，暂不确立重点，保持阅读拦防", scoutWindowSize, scoutFocusRepeat)
		return tr
	}
	tr.BlockerName, tr.BlockerGrade = m.blockerDescriptor(observed)

	ready := m.blockerReady()
	tr.Ready = ready
	if !ready {
		// 轮转后当前站位用不上合适的拦网人：不能硬盯，重新选择为阅读拦防，
		// 并继续观察，等合适站位或新的攻路模式出现。
		tr.Note = fmt.Sprintf("主队%s已实际重复 %d 次，但当前轮转 2 号位没有能力 ≥%.0f 的合适%s，本球不硬盯，改回阅读拦防并重新选择重点",
			pathName(observed), freq[observed], scoutReadyBlockGrade*100, blockRoleName(observed))
		return tr
	}

	tr.Focus = observed
	tr.Tactic = counterTactic(observed)
	tally := home[observed]
	tr.Note = fmt.Sprintf("依据已实际打出的球 %v：主队%s在窗口内出现 %d 次、全场实际 %d 发中打穿 %d 次；本球发出即定%s，压低可比%s的得分机会，并让可比边攻获得空间",
		based, pathName(observed), freq[observed], tally.Played, tally.Scored, tacticLabel(tr.Tactic), pathName(observed))
	return tr
}

// scoutAttackChoice 在避开 avoid 攻路后，用各剩余攻路的历史成功率与当前
// 对应攻手能力（经当前轮转站位）打分，取最高者；平局按固定攻路顺序。
func (m *match) scoutAttackChoice(totals map[string]PathTally, avoid string) string {
	best, bestScore := "", -1.0
	for _, kind := range attackPathOrder {
		if kind == avoid {
			continue
		}
		t := totals[kind]
		rate := 0.0
		if t.Played > 0 {
			rate = float64(t.Scored) / float64(t.Played)
		}
		power := m.awayGrade(attackSlot(kind), hitGrade)
		score := rate*0.6 + power*0.4
		if score > bestScore {
			best, bestScore = kind, score
		}
	}
	if best == "" {
		return "wing"
	}
	return best
}

// attackScoutTrace 在主队发球、客队接发前决定客队自己的攻路，避开已被主队
// 屡次拦防止住的路径。证据同样只来自已完成且确实发起进攻的回合。
func (m *match) attackScoutTrace(ball int) *ScoutTrace {
	_, away, _, awayBalls := m.scoutEvidence()
	evidence := cloneTallies(away)
	tr := &ScoutTrace{
		Role:        scoutRoleAttack,
		DecidedBall: ball,
		BasedOn:     append([]int(nil), awayBalls...),
		Evidence:    evidence,
		Tactic:      "read",
		Ready:       true,
	}

	avoid := ""
	for _, kind := range attackPathOrder {
		if away[kind].Stopped < scoutBlockedRepeat {
			continue
		}
		// 被拦次数最多的路径优先；次数相同按固定攻路顺序。
		if avoid == "" || away[kind].Stopped > away[avoid].Stopped {
			avoid = kind
		}
	}
	tr.Avoid = avoid
	choice := m.scoutAttackChoice(away, avoid)
	tr.Choice = choice
	if avoid != "" {
		tr.Note = fmt.Sprintf("客队%s已被拦防/防守终结 %d 次（依据球 %v），本次接发避开该攻路，改打%s",
			pathName(avoid), away[avoid].Stopped, tr.BasedOn, pathName(choice))
		return tr
	}
	tr.Note = "客队各攻路尚无被连续拦住的记录，按历史成功率与当前攻手能力选择攻路"
	return tr
}

func tacticLabel(tactic string) string {
	switch tactic {
	case "commit":
		return "盯快（commit）拦防"
	case "spread":
		return "扩边（spread）拦防"
	default:
		return "阅读（read）拦防"
	}
}
