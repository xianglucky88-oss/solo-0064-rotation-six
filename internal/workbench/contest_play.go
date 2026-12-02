package workbench

// 实战核算：按真正碰到的球（含改道球路）推进这一球的争球，
// 执行题目给定的触球计数、同触重置、出界得分以及原项目的得分/换发/轮转规则。

import (
	"fmt"
	"math/rand"
)

// ResolveContest 对一次具体的双方起跳选择做实战核算，返回可保存的核对记录。
// 该函数是纯计算：不写存储、不修改入参情景。
func ResolveContest(req ContestPlayRequest) (*ContestRecord, error) {
	in := cloneContestInput(req.Scenario)
	in.normalize()
	if err := in.validate(); err != nil {
		return nil, err
	}
	sel := req.Selection
	hp, _, err := in.homePlayer(sel.HomePlayerID)
	if err != nil {
		return nil, err
	}
	if sel.HomeJumpMs < in.Home.Window.Start || sel.HomeJumpMs > in.Home.Window.End {
		return nil, fmt.Errorf("主队起跳时刻 %d 不在可选时段 [%d,%d] 内", sel.HomeJumpMs, in.Home.Window.Start, in.Home.Window.End)
	}
	q, err := resolveAwayPlayer(in, sel.AwayPlayerID)
	if err != nil {
		return nil, err
	}
	if sel.AwayJumpMs < in.Away.Window.Start || sel.AwayJumpMs > in.Away.Window.End {
		return nil, fmt.Errorf("客队起跳时刻 %d 不在可选时段 [%d,%d] 内", sel.AwayJumpMs, in.Away.Window.Start, in.Away.Window.End)
	}

	before := contestSnapshot(in.Match)
	rec := &ContestRecord{
		Version:     contestRecordVersion,
		Label:       in.Label,
		Scenario:    in,
		Selection:   sel,
		Contacts:    []ContestContactEvent{},
		ScoreBefore: before,
		ScoreAfter:  before,
	}

	rt := &contestRuntime{
		in:          in,
		hp:          hp,
		aq:          q,
		homeJump:    sel.HomeJumpMs,
		awayJump:    sel.AwayJumpMs,
		track:       append([]ContestBallPoint(nil), in.Ball.Points...),
		minT:        in.Ball.Points[0].T,
		homeTouches: in.Home.Touches,
		awayTouches: in.Away.Touches,
		rec:         rec,
	}

	for rt.step = 0; rt.step < maxResolveStep; rt.step++ {
		t, homeReach, awayReach, found := rt.nextContact()
		if !found {
			rt.resolveLanding()
			return rec, nil
		}
		if homeReach && awayReach {
			rt.resolveSameTouch(t)
			return rec, nil
		}
		if homeReach {
			if !rt.resolveSolo(t, "home") {
				return rec, nil // 已决得分/犯规
			}
		} else {
			if !rt.resolveSolo(t, "away") {
				return rec, nil
			}
		}
	}
	rec.Outcome = "continue"
	rec.Reason = fmt.Sprintf("争球核算达到 %d 步上限，按当前触球与计数保存", maxResolveStep)
	rec.HomeTouches, rec.AwayTouches = rt.homeTouches, rt.awayTouches
	return rec, nil
}

func resolveAwayPlayer(in ContestInput, id string) (ReachPlayer, error) {
	if id != "" {
		for _, p := range in.Away.Players {
			if p.ID == id {
				return p, nil
			}
		}
		return ReachPlayer{}, fmt.Errorf("客队队员不存在：%s", id)
	}
	return in.awayContestant()
}

type contestRuntime struct {
	in          ContestInput
	hp          ReachPlayer
	aq          ReachPlayer
	homeJump    int
	awayJump    int
	track       []ContestBallPoint
	minT        int
	homeTouches int
	awayTouches int
	lastSolo    string
	step        int
	rec         *ContestRecord
}

// nextContact 在当前球路上找最早的可触毫秒，并报告双方各自是否够到。
func (rt *contestRuntime) nextContact() (t int, homeReach, awayReach bool, found bool) {
	hSet := reachTimes(rt.hp, rt.homeJump, rt.track)
	aSet := reachTimes(rt.aq, rt.awayJump, rt.track)
	hFirst, aFirst := -1, -1
	for _, x := range hSet {
		if x >= rt.minT {
			hFirst = x
			break
		}
	}
	for _, x := range aSet {
		if x >= rt.minT {
			aFirst = x
			break
		}
	}
	if hFirst < 0 && aFirst < 0 {
		return 0, false, false, false
	}
	t = hFirst
	if aFirst >= 0 && (t < 0 || aFirst < t) {
		t = aFirst
	}
	return t, containsInt(hSet, t), containsInt(aSet, t), true
}

func (rt *contestRuntime) addEvent(ev ContestContactEvent) {
	ev.Seq = len(rt.rec.Contacts) + 1
	rt.rec.Contacts = append(rt.rec.Contacts, ev)
}

// resolveSameTouch 处理双方同一毫秒同触：记录同触，按改道后球路直接判定回场重置或出界得分。
func (rt *contestRuntime) resolveSameTouch(t int) {
	pos, _ := ballAt(rt.track, t)
	rt.addEvent(ContestContactEvent{
		Ms: t, Side: "same", Kind: "same",
		PlayerID: rt.hp.ID, PlayerName: rt.hp.Name,
		OtherPlayerID: rt.aq.ID, OtherPlayerName: rt.aq.Name,
		Note: "双方在同一毫秒接触当时的球，计同触",
	})

	dirX, dirY := rt.sameRedirectDirection(t)
	policy := rt.in.Redirect
	track := redirectTrack(policy, t, pos, dirX, dirY, policy.LandingX, policy.LandingY)
	end := track[len(track)-1]
	_, inCourt, side := courtRegion(rt.in.Court, ContestCoordinate{end.X, end.Y, end.Z})

	rt.rec.HomeTouches = rt.homeTouches
	rt.rec.AwayTouches = rt.awayTouches

	if inCourt {
		// 同触后球回到某侧场内：该侧重新有三次触球（连续触数清零）。
		if side == "home" {
			rt.homeTouches = 0
		} else {
			rt.awayTouches = 0
		}
		rt.rec.HomeTouches = rt.homeTouches
		rt.rec.AwayTouches = rt.awayTouches
		rt.rec.Outcome = "same_reset"
		rt.rec.ReturnSide = side
		rt.rec.Reason = fmt.Sprintf("同触后改道球直接回到%s侧场内，该侧重新获得三次触球", sideCN(side))
		rt.rec.ScoreAfter = rt.rec.ScoreBefore
		return
	}

	// 同触后直接弹到某侧场外：规则规定“另一边丢分”，即出界归属侧得分。
	winner := side
	rt.rec.Outcome = "point"
	rt.rec.OutSide = side
	rt.rec.Winner = winner
	rt.rec.Reason = fmt.Sprintf("同触后球直接弹到%s侧场外，%s丢分，%s得分",
		sideCN(side), sideCN(oppositeSide(side)), sideCN(winner))
	rt.applyAward(winner)
}

// resolveSolo 处理一方先单独碰球：累计连续触数、判第四下，并生成改道球路继续判定另一方能否碰到。
// 返回 false 表示本球已决（犯规得分），调用方应结束核算。
func (rt *contestRuntime) resolveSolo(t int, side string) bool {
	pos, _ := ballAt(rt.track, t)
	var playerID, playerName string
	if side == "home" {
		playerID, playerName = rt.hp.ID, rt.hp.Name
	} else {
		playerID, playerName = rt.aq.ID, rt.aq.Name
	}

	// 连续触球计数：同队连续单独触球累加；换对方单独触球时算对方第一下。
	if rt.lastSolo == "" || rt.lastSolo == side {
		if side == "home" {
			rt.homeTouches++
		} else {
			rt.awayTouches++
		}
	} else {
		if side == "home" {
			rt.homeTouches = 1
		} else {
			rt.awayTouches = 1
		}
	}
	rt.lastSolo = side
	count := rt.homeTouches
	if side == "away" {
		count = rt.awayTouches
	}

	rt.addEvent(ContestContactEvent{
		Ms: t, Side: side, Kind: "solo",
		PlayerID: playerID, PlayerName: playerName,
		Note: fmt.Sprintf("%s单独触球，本队连续第 %d 下", sideCN(side), count),
	})
	rt.rec.HomeTouches = rt.homeTouches
	rt.rec.AwayTouches = rt.awayTouches

	// 超过三次触球（如主队在已有两下后再连碰两次到第四下）即犯规，对方得分。
	if count > 3 {
		winner := oppositeSide(side)
		rt.rec.Outcome = "fault"
		rt.rec.Winner = winner
		rt.rec.Reason = fmt.Sprintf("%s队本次争球累计第 %d 次触球，超过三次，%s得分",
			sideCN(side), count, sideCN(winner))
		rt.applyAward(winner)
		return false
	}

	dirX, dirY := rt.soloRedirectDirection(side)
	policy := rt.in.Redirect
	rt.track = redirectTrack(policy, t, pos, dirX, dirY, policy.LandingX, policy.LandingY)
	rt.minT = t + 1
	return true
}

// resolveLanding 在改道球路之后再无人可触时，按落点判定本球结果。
func (rt *contestRuntime) resolveLanding() {
	rt.rec.HomeTouches = rt.homeTouches
	rt.rec.AwayTouches = rt.awayTouches
	if len(rt.rec.Contacts) == 0 {
		rt.rec.Outcome = "no_contact"
		rt.rec.Reason = "双方在给定来球与起跳时段内均未接触到球，争球未发生"
		rt.rec.ScoreAfter = rt.rec.ScoreBefore
		return
	}
	end := rt.track[len(rt.track)-1]
	region, inCourt, side := courtRegion(rt.in.Court, ContestCoordinate{end.X, end.Y, end.Z})
	_ = region
	if inCourt {
		rt.rec.Outcome = "in_court_continue"
		rt.rec.ReturnSide = side
		rt.rec.Reason = fmt.Sprintf("改道后的球在无人再触情况下落入%s侧场内，按规则比赛继续", sideCN(side))
		rt.rec.ScoreAfter = rt.rec.ScoreBefore
		return
	}
	// 出界：由最后单独触球方承担（同触路径已在 resolveSameTouch 直接结案，不会到这里）。
	last := rt.lastSolo
	if last == "" {
		last = side
	}
	winner := oppositeSide(last)
	rt.rec.Outcome = "point"
	rt.rec.OutSide = side
	rt.rec.Winner = winner
	rt.rec.Reason = fmt.Sprintf("%s最后单独触球后球直接出%s侧场外，%s得分",
		sideCN(last), sideCN(side), sideCN(winner))
	rt.applyAward(winner)
}

func (rt *contestRuntime) sameRedirectDirection(t int) (float64, float64) {
	switch rt.in.Redirect.SameToward {
	case "home":
		return -1, 0
	case "away":
		return 1, 0
	case "reverse":
		vx := trackVelocityX(rt.in.Ball.Points, t)
		if vx == 0 {
			return -1, 0
		}
		return -signFloat(vx), 0
	default: // auto：沿来球在接触时刻的水平方向
		vx := trackVelocityX(rt.in.Ball.Points, t)
		if vx == 0 {
			return 1, 0
		}
		return signFloat(vx), 0
	}
}

func (rt *contestRuntime) soloRedirectDirection(side string) (float64, float64) {
	switch rt.in.Redirect.SoloToward {
	case "same":
		if side == "home" {
			return -1, 0
		}
		return 1, 0
	case "home":
		return -1, 0
	case "away":
		return 1, 0
	default: // opponent：把球改道向对方场地
		if side == "home" {
			return 1, 0
		}
		return -1, 0
	}
}

// applyAward 复用原比赛的得分/换发/轮转规则（score.go 与 rotation.go）。
func (rt *contestRuntime) applyAward(winner string) {
	b := rt.rec.ScoreBefore
	m := &match{
		target:   b.Target,
		home:     b.HomeScore,
		away:     b.AwayScore,
		server:   b.Server,
		line:     [6]int{0, 1, 2, 3, 4, 5},
		awayLine: [6]int{0, 1, 2, 3, 4, 5},
		random:   rand.New(rand.NewSource(20261201)),
	}
	m.award(winner)
	after := ContestScoreSnapshot{
		Target:       b.Target,
		HomeScore:    m.home,
		AwayScore:    m.away,
		Server:       m.server,
		HomeRotation: append([]string(nil), b.HomeRotation...),
		AwayRotation: append([]string(nil), b.AwayRotation...),
	}
	// 与 match.sideout 同一条件：得分方不是发球方时，得分方轮转并获得发球权。
	if winner == "home" && b.Server != "home" {
		after.HomeRotation = rotationNames(b.HomeRotation)
	}
	if winner == "away" && b.Server != "away" {
		after.AwayRotation = rotationNames(b.AwayRotation)
	}
	rt.rec.ScoreAfter = after
	rt.rec.MatchWinner = m.winner
}

func contestSnapshot(m ContestMatchContext) ContestScoreSnapshot {
	return ContestScoreSnapshot{
		Target:       m.Target,
		HomeScore:    m.HomeScore,
		AwayScore:    m.AwayScore,
		Server:       m.Server,
		HomeRotation: append([]string(nil), m.HomeRotation...),
		AwayRotation: append([]string(nil), m.AwayRotation...),
	}
}

func sideCN(side string) string {
	switch side {
	case "home":
		return "主"
	case "away":
		return "客"
	default:
		return side
	}
}

func oppositeSide(side string) string {
	if side == "home" {
		return "away"
	}
	return "home"
}

func signFloat(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}
