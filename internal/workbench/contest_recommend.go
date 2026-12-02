package workbench

// 可触范围判定与“首次同触”推荐算法。
//
// 核心约定（与题目逐条对应）：
//  1. 时间量化到整数毫秒；同触要求双方在同一个 t 都能接触“当时的球”。
//  2. 对固定的（主队队员 p，主队起跳 h）与（客队争球 q，客队起跳 a），分别求出
//     各自在原球路上可触的整数毫秒集合 H、A。
//  3. 争球开始后的第一下必须由双方同一拍碰到：若 H∪A 中最早的毫秒只属于一侧，
//     则该侧已先单独碰球，之后即使同一拍双方都够得着也不算成功。因此组合成功
//     当且仅当 min(H∪A) 同时属于 H 与 A（等价于最早可触毫秒就是共同接触毫秒）。
//  4. 试算全程只读原球路与输入状态。

import (
	"sort"
)

// canReach 判断球员 p 在起跳时刻 jumpMs、接触毫秒 contactMs 时能否碰到球位 ball。
func canReach(p ReachPlayer, jumpMs, contactMs int, ball ContestCoordinate) bool {
	d := contactMs - jumpMs
	if d < p.OffsetMin || d > p.OffsetMax {
		return false
	}
	switch p.Mode {
	case "box":
		dx, dy := ball.X-p.X, ball.Y-p.Y
		if dx*dx+dy*dy > p.ReachRadius*p.ReachRadius+contestEpsilon {
			return false
		}
		zMin, zMax := 0.0, mathInf()
		if p.ReachZMin != nil {
			zMin = *p.ReachZMin
		}
		if p.ReachZMax != nil {
			zMax = *p.ReachZMax
		}
		return ball.Z >= zMin-contestEpsilon && ball.Z <= zMax+contestEpsilon
	default: // parabola
		air := p.AirMs
		if air <= 0 {
			air = 600
		}
		phase := float64(d) / float64(air)
		if phase < 0 {
			phase = 0
		}
		if phase > 1 {
			phase = 1
		}
		handZ := p.StandingReach + p.JumpHeight*sinPi(phase)
		hand := ContestCoordinate{X: p.X, Y: p.Y, Z: handZ}
		return dist3(ball, hand) <= p.ReachRadius+contestEpsilon
	}
}

// reachTimes 返回球员 p 以 jumpMs 起跳时，在球路 tracks 上所有可触的整数毫秒（升序）。
// 扫描范围与“起跳后偏移窗口”取交集，避免在滞空窗口之外做无谓插值。
func reachTimes(p ReachPlayer, jumpMs int, tracks []ContestBallPoint) []int {
	if len(tracks) == 0 {
		return nil
	}
	firstT, lastT := tracks[0].T, tracks[len(tracks)-1].T
	lo := firstT
	if bound := jumpMs + p.OffsetMin; bound > lo {
		lo = bound
	}
	hi := lastT
	if bound := jumpMs + p.OffsetMax; bound < hi {
		hi = bound
	}
	out := make([]int, 0, 16)
	for t := lo; t <= hi; t++ {
		pos, ok := ballAt(tracks, t)
		if !ok {
			continue
		}
		if canReach(p, jumpMs, t, pos) {
			out = append(out, t)
		}
	}
	return out
}

// firstSameTouch 判定一对起跳是否构成“首次同触”，返回共同的首次接触毫秒。
// hSet/aSet 分别是主/客在各自起跳下的可触毫秒集合（升序）。
func firstSameTouch(hSet, aSet []int) (int, bool) {
	if len(hSet) == 0 || len(aSet) == 0 {
		return 0, false
	}
	earliestUnion := hSet[0]
	if aSet[0] < earliestUnion {
		earliestUnion = aSet[0]
	}
	// 最早的可触机会必须两边都在（同一毫秒），否则已有一方先单独碰球。
	if !containsInt(hSet, earliestUnion) || !containsInt(aSet, earliestUnion) {
		return 0, false
	}
	return earliestUnion, true
}

func containsInt(xs []int, v int) bool {
	i := sort.SearchInts(xs, v)
	return i < len(xs) && xs[i] == v
}

// AwayMatch 是与推荐主队选择配对成功的一个客队起跳时刻。
type AwayMatch struct {
	AwayJumpMs int `json:"awayJumpMs"`
	ContactMs  int `json:"contactMs"`
}

// RankedPair 是一个（主队队员，主队起跳时刻）组合的试算结果。
type RankedPair struct {
	PlayerID    string      `json:"playerId"`
	PlayerName  string      `json:"playerName"`
	PlayerIndex int         `json:"playerIndex"`
	HomeJumpMs  int         `json:"homeJumpMs"`
	Count       int         `json:"count"`
	ContactMs   int         `json:"contactMs,omitempty"` // 该组合首个成功同触毫秒（取最早配对）
	Matches     []AwayMatch `json:"matches"`
}

// PlayerBest 是每名主队队员的最佳推荐。
type PlayerBest struct {
	PlayerID      string `json:"playerId"`
	PlayerName    string `json:"playerName"`
	BestJumpMs    int    `json:"bestJumpMs"`
	BestCount     int    `json:"bestCount"`
	BestContactMs int    `json:"bestContactMs,omitempty"`
}

// RecommendResult 是推荐结论。
type RecommendResult struct {
	PlayerID   string      `json:"playerId"`
	PlayerName string      `json:"playerName"`
	JumpMs     int         `json:"jumpMs"`
	ContactMs  int         `json:"contactMs"`
	Count      int         `json:"count"`
	TieBreak   string      `json:"tieBreak"`
	Matches    []AwayMatch `json:"matches"`
}

// RecommendResponse 是 /api/contest/recommend 的完整结果。
type RecommendResponse struct {
	OK               bool             `json:"ok"`
	Message          string           `json:"message,omitempty"`
	Recommendation   *RecommendResult `json:"recommendation"` // 全部为零时显式 null
	Count            int              `json:"count"`
	Ranking          []RankedPair     `json:"ranking"`
	PlayerBest       []PlayerBest     `json:"playerBest"`
	EvaluatedPairs   int              `json:"evaluatedPairs"`
	EvaluatedMoments int              `json:"evaluatedMoments"`
}

// recommend 执行纯试算：不修改 in。
func recommend(in ContestInput) (RecommendResponse, error) {
	in = cloneContestInput(in)
	in.normalize()
	if err := in.validate(); err != nil {
		return RecommendResponse{}, err
	}
	q, err := in.awayContestant()
	if err != nil {
		return RecommendResponse{}, err
	}

	// 客队每个起跳时刻的可触集合只算一次。
	awaySets := make(map[int][]int, in.Away.Window.End-in.Away.Window.Start+1)
	for a := in.Away.Window.Start; a <= in.Away.Window.End; a++ {
		awaySets[a] = reachTimes(q, a, in.Ball.Points)
	}

	ranking := make([]RankedPair, 0, len(in.Home.Players)*(in.Home.Window.End-in.Home.Window.Start+1))
	playerBest := make([]PlayerBest, 0, len(in.Home.Players))
	evaluatedMoments := 0

	for pi, p := range in.Home.Players {
		var best *RankedPair
		for h := in.Home.Window.Start; h <= in.Home.Window.End; h++ {
			evaluatedMoments++
			hSet := reachTimes(p, h, in.Ball.Points)
			pair := RankedPair{
				PlayerID: p.ID, PlayerName: p.Name, PlayerIndex: pi,
				HomeJumpMs: h, Matches: []AwayMatch{},
			}
			for a := in.Away.Window.Start; a <= in.Away.Window.End; a++ {
				evaluatedMoments++ // 组合比对计数（含客队时刻维度）
				if t, ok := firstSameTouch(hSet, awaySets[a]); ok {
					pair.Count++
					pair.Matches = append(pair.Matches, AwayMatch{AwayJumpMs: a, ContactMs: t})
					if pair.ContactMs == 0 || t < pair.ContactMs {
						pair.ContactMs = t
					}
				}
			}
			if best == nil || pair.Count > best.Count || (pair.Count == best.Count && h < best.HomeJumpMs) {
				cp := pair
				cp.Matches = append([]AwayMatch(nil), pair.Matches...)
				best = &cp
			}
			ranking = append(ranking, pair)
		}
		if best != nil {
			playerBest = append(playerBest, PlayerBest{
				PlayerID: best.PlayerID, PlayerName: best.PlayerName,
				BestJumpMs: best.HomeJumpMs, BestCount: best.Count, BestContactMs: best.ContactMs,
			})
		}
	}

	// 全局排序：数量降序 → 推荐起跳时刻升序（主队并列取最早）→ 输入顺序。
	sort.SliceStable(ranking, func(i, j int) bool {
		if ranking[i].Count != ranking[j].Count {
			return ranking[i].Count > ranking[j].Count
		}
		if ranking[i].HomeJumpMs != ranking[j].HomeJumpMs {
			return ranking[i].HomeJumpMs < ranking[j].HomeJumpMs
		}
		return ranking[i].PlayerIndex < ranking[j].PlayerIndex
	})

	resp := RecommendResponse{
		OK:               true,
		Ranking:          ranking,
		PlayerBest:       playerBest,
		EvaluatedPairs:   len(ranking),
		EvaluatedMoments: evaluatedMoments,
	}
	if len(ranking) == 0 || ranking[0].Count == 0 {
		resp.Message = "所有主队队员在各自可选起跳时段内，都无法与客队在同一毫秒形成首次同触，暂无推荐。"
		return resp, nil
	}
	top := ranking[0]
	matches := append([]AwayMatch(nil), top.Matches...)
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].AwayJumpMs != matches[j].AwayJumpMs {
			return matches[i].AwayJumpMs < matches[j].AwayJumpMs
		}
		return matches[i].ContactMs < matches[j].ContactMs
	})
	resp.Count = top.Count
	resp.Recommendation = &RecommendResult{
		PlayerID: top.PlayerID, PlayerName: top.PlayerName,
		JumpMs: top.HomeJumpMs, ContactMs: top.ContactMs,
		Count:    top.Count,
		TieBreak: "数量最多优先；同数量取最早主队起跳时刻；仍并列取名单顺序靠前队员",
		Matches:  matches,
	}
	return resp, nil
}
