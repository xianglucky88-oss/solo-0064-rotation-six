package workbench

import (
	"fmt"
	"strings"
)

// Format identifiers. The empty string and ModeNormal denote the original
// per-rally format; ModeYouth3 is the 青训三球制 (one official serve plus
// two practice feeds per group).
const (
	ModeNormal = "normal"
	ModeYouth3 = "youth3"
	feedPass   = 0.75
)

// Ball stages inside a youth group.
const (
	stageOfficial    = "official"
	stageReceiveFeed = "receive-feed"
	stageServeFeed   = "serve-feed"
	stageOver        = "over"
)

// parseMode resolves the format carried by a request. Several JSON/Go field
// names and value spellings are accepted so archives and callers written
// against equivalent naming keep working. An unknown non-empty value is
// returned as-is with ok=false so validation can reject it.
func parseMode(r request) (string, bool) {
	raw := firstNonEmpty(r.Mode, r.Format, r.GameMode)
	if raw == "" {
		return ModeNormal, true
	}
	token := normalizeToken(raw)
	switch token {
	case "", "normal", "classic", "standard", "regular", "default", "official",
		"普通", "普通赛制", "常规", "标准赛制":
		return ModeNormal, true
	case "youth3", "youth-3", "youth_3", "youth", "youththree", "youthtraining",
		"three", "threeball", "three-ball", "three_ball", "3ball", "3",
		"training", "train", "junior", "qingxun", "qingxunsanqiu", "sanqiu",
		"青训", "青训三球制", "三球制", "三球":
		return ModeYouth3, true
	}
	// Tolerate descriptive spellings such as "youth-format" / "youth_three".
	if strings.Contains(token, "youth") || strings.Contains(token, "qingxun") ||
		strings.Contains(token, "sanqiu") || token == "three" {
		return ModeYouth3, true
	}
	if strings.Contains(raw, "青训") || strings.Contains(raw, "三球") {
		return ModeYouth3, true
	}
	return raw, false
}

func normalizeToken(s string) string {
	out := make([]rune, 0, len(s))
	for _, c := range s {
		switch c {
		case ' ', '-', '_', '\t':
			continue
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out = append(out, c)
	}
	return string(out)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func otherTeam(team string) string {
	if team == "home" {
		return "away"
	}
	return "home"
}

func teamCN(team string) string {
	if team == "home" {
		return "主队"
	}
	return "客队"
}

// runYouth drives the 青训三球制 schedule. Every action is one ball:
//
//	pos 0 of a group -> the official serve rally (full normal path, primary RNG)
//	pos 1            -> feed to the group's official receiving team
//	pos 2            -> feed to the group's official serving team
//
// Substitutions are only honoured on the official ball (the window before
// the group's official serve). A swap attached to either feed ball is
// rejected without stopping that ball. At a completed group with no winner the
// official receiving team rotates one position and serves the next group.
func runYouth(r request) (result, error) {
	m := newMatch(r)
	m.mode = ModeYouth3
	var notes []string
	for i, a := range r.Actions {
		if m.winner != "" {
			return result{}, fmt.Errorf("比赛已结束，第 %d 球多余", i+1)
		}
		played := len(m.rallies)
		pos := played % 3
		group := played/3 + 1

		var rally Rally
		switch pos {
		case 0:
			// The official ball is a full formal rally: validate the action
			// exactly as the ordinary format does. The attached swap is the
			// pre-group substitution window and is applied strictly.
			if err := a.valid(); err != nil {
				return result{}, fmt.Errorf("第 %d 球：%w", i+1, err)
			}
			if err := m.substitute(a.Swap); err != nil {
				return result{}, fmt.Errorf("第 %d 球：%w", i+1, err)
			}
			rally = m.playOfficial(a)
			rally.Group = group
			rally.Stage = stageOfficial

		case 1, 2:
			// Feed passes are fixed at 0.75, so a compact action only needs
			// its attack choice; fill the irrelevant tactical fields before
			// validating the enums.
			feedAction := a
			feedAction.normalizeForFeed()
			if err := feedAction.valid(); err != nil {
				return result{}, fmt.Errorf("第 %d 球：%w", i+1, err)
			}
			if a.Swap != nil {
				notes = append(notes, fmt.Sprintf("第 %d 球属于组内喂球，换人只允许在每组正式发球前进行，本次换人已拒绝，当前球继续", i+1))
			}
			if pos == 1 {
				// First feed goes to the team that received the official serve.
				to := otherTeam(m.server)
				rally = m.playFeed(feedAction, to)
				rally.Stage = stageReceiveFeed
				rally.FeedTo = to
			} else {
				// Second feed goes to the official serving team.
				to := m.server
				rally = m.playFeed(feedAction, to)
				rally.Stage = stageServeFeed
				rally.FeedTo = to
			}
			rally.Group = group
			if a.Swap != nil {
				rally.SwapRejected = true
			}
		}

		m.rallies = append(m.rallies, rally)

		// Rotation and the next group's serve only happen after all three
		// balls of the group are played and the match is still alive.
		if pos == 2 && m.winner == "" {
			m.advanceGroup()
		}
	}
	out := m.result(notes)
	out.Mode = ModeYouth3
	next := m.nextBall()
	out.Next = &next
	return out, nil
}

// normalizeForFeed fills tactical fields that do not affect a fixed-quality
// feed so compact archive actions still validate.
func (a *Action) normalizeForFeed() {
	if a.Receive == "" {
		a.Receive = "balanced"
	}
	if a.Attack == "" {
		a.Attack = "wing"
	}
	if a.Block == "" {
		a.Block = "read"
	}
}

// playFeed resolves one training feed. The first contact is fixed at pass
// quality 0.75 (no receive skill roll and no primary-stream draw); the fed
// team runs the coach-selected attack and the other team blocks. The feed's
// own outcome sample is drawn from feedRandom so official samples stay intact.
func (m *match) playFeed(a Action, fed string) Rally {
	pass := feedPass
	homeAttacking := fed == "home"
	style := a.Attack
	set := m.set(pass, homeAttacking)
	attackChance := m.attackChance(style, set, homeAttacking)
	homeBlocking := !homeAttacking
	blockValue := m.block(a.Block, style, homeBlocking)

	// The blocking/defending side is the default winner ("拦防转得分");
	// the fed attacking side wins on a successful attack roll.
	winner := otherTeam(fed)
	reason := "拦防转得分"
	roll := m.feedRandom.Float64()
	if roll < limit(attackChance-blockValue) {
		winner = fed
		reason = "一攻得分"
	}

	// Same per-ball load model as the formal rally: every on-court home
	// player works; the home attacker (or the home front/block slot when the
	// visitors attack) carries the extra load.
	if homeAttacking {
		m.work(m.line[attackSlot(style)], 2)
	} else {
		m.work(m.line[2], 2)
	}
	m.awardPoint(winner)

	return Rally{
		Number: len(m.rallies) + 1,
		Home:   m.home,
		Away:   m.away,
		Server: otherTeam(fed),
		Pass:   pass,
		Attack: style,
		Reason: reason,
		Winner: winner,
	}
}

// advanceGroup hands the next group's official serve to the team that received
// the just-finished group's official serve, advancing that team's rotation by
// one slot — the same rotation operation a side-out would apply.
func (m *match) advanceGroup() {
	if m.server == "home" {
		rotate(&m.awayLine)
		m.server = "away"
	} else {
		rotate(&m.line)
		m.server = "home"
	}
}

// nextBall describes the upcoming ball for the workbench panel and archives.
func (m *match) nextBall() NextBall {
	if m.winner != "" {
		return NextBall{Stage: stageOver, Group: (len(m.rallies) + 2) / 3, SwapAllowed: false, Label: "比赛已结束，剩余喂球取消"}
	}
	played := len(m.rallies)
	pos := played % 3
	group := played/3 + 1
	serverCN := teamCN(m.server)
	switch pos {
	case 0:
		return NextBall{
			Stage:       stageOfficial,
			Group:       group,
			SwapAllowed: true,
			Label:       fmt.Sprintf("第 %d 组 · 正式发球（%s先开球），组前可换人", group, serverCN),
		}
	case 1:
		to := otherTeam(m.server)
		return NextBall{
			Stage:       stageReceiveFeed,
			Group:       group,
			FeedTo:      to,
			SwapAllowed: false,
			Label:       fmt.Sprintf("第 %d 组 · 喂给%s（当组接发队，一传固定 0.75）", group, teamCN(to)),
		}
	default:
		return NextBall{
			Stage:       stageServeFeed,
			Group:       group,
			FeedTo:      m.server,
			SwapAllowed: false,
			Label:       fmt.Sprintf("第 %d 组 · 喂给%s（当组发球队，一传固定 0.75）", group, serverCN),
		}
	}
}

func (m *match) result(notes []string) result {
	out := result{
		Home:    m.home,
		Away:    m.away,
		Server:  m.server,
		Winner:  m.winner,
		Swaps:   m.swaps,
		Mode:    m.mode,
		Lineup:  spots(m.line[:], m.players, m.fatigue),
		Bench:   m.bench(),
		Rallies: m.rallies,
	}
	if len(notes) > 0 {
		out.Notes = notes
	}
	return out
}
