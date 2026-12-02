package workbench

import (
	"fmt"
	"math/rand"
	"testing"
)

// oracleBoxReach 是与引擎相互独立的朴素 box 模式可触判定（直接逐毫秒几何计算）。
func oracleBoxReach(p ReachPlayer, jumpMs, t int, pos ContestCoordinate) bool {
	d := t - jumpMs
	if d < p.OffsetMin || d > p.OffsetMax {
		return false
	}
	dx, dy := pos.X-p.X, pos.Y-p.Y
	if dx*dx+dy*dy > p.ReachRadius*p.ReachRadius+1e-9 {
		return false
	}
	zMin, zMax := 0.0, 1e9
	if p.ReachZMin != nil {
		zMin = *p.ReachZMin
	}
	if p.ReachZMax != nil {
		zMax = *p.ReachZMax
	}
	return pos.Z >= zMin-1e-9 && pos.Z <= zMax+1e-9
}

// oraclePairCount 用最直接的双重枚举复算一个（p,h,q,a）是否构成首次同触。
func oraclePairCount(in ContestInput, p ReachPlayer, h int, q ReachPlayer, a int) bool {
	firstUnion := -1
	for t := in.Ball.Points[0].T; t <= in.Ball.Points[len(in.Ball.Points)-1].T; t++ {
		pos, ok := ballAt(in.Ball.Points, t)
		if !ok {
			continue
		}
		if oracleBoxReach(p, h, t, pos) || oracleBoxReach(q, a, t, pos) {
			firstUnion = t
			break
		}
	}
	if firstUnion < 0 {
		return false
	}
	pos, _ := ballAt(in.Ball.Points, firstUnion)
	return oracleBoxReach(p, h, firstUnion, pos) && oracleBoxReach(q, a, firstUnion, pos)
}

func randomContestInput(rng *rand.Rand, caseID int) ContestInput {
	nPts := 3 + rng.Intn(3)
	pts := make([]ContestBallPoint, nPts)
	t := 0
	for i := range pts {
		if i > 0 {
			t += 40 + rng.Intn(60)
		}
		pts[i] = ContestBallPoint{T: t, X: -2.5 + rng.Float64()*5, Y: -0.6 + rng.Float64()*1.2, Z: 2.5 + rng.Float64()*0.7}
	}
	zMaxH, zMin := 3.4+rng.Float64()*0.4, 0.0
	zMaxA := 3.4 + rng.Float64()*0.4
	nHome := 1 + rng.Intn(3)
	homePlayers := make([]ReachPlayer, nHome)
	for i := range homePlayers {
		homePlayers[i] = ReachPlayer{
			ID: fmt.Sprintf("h%d", i+1), Name: fmt.Sprintf("主队%d", i+1),
			X: -0.9 + rng.Float64()*0.9, Y: -0.4 + rng.Float64()*0.8, Mode: "box",
			ReachRadius: 0.3 + rng.Float64()*0.9,
			ReachZMin:   &zMin, ReachZMax: &zMaxH, AirMs: 1000,
		}
	}
	aStart := 120 + rng.Intn(120)
	aEnd := aStart + rng.Intn(50)
	hStart := 120 + rng.Intn(120)
	hEnd := hStart + rng.Intn(50)
	in := ContestInput{
		Label: fmt.Sprintf("random-%d", caseID),
		Ball:  ContestBallTrack{Points: pts},
		Home: ContestSide{
			Window:  ContestTimeWindow{Start: hStart, End: hEnd},
			Touches: rng.Intn(3),
			Players: homePlayers,
		},
		Away: ContestSide{
			Window:       ContestTimeWindow{Start: aStart, End: aEnd},
			ContestantID: "a1",
			Players: []ReachPlayer{{
				ID: "a1", Name: "客队1", X: 0.05 + rng.Float64()*0.9, Y: -0.4 + rng.Float64()*0.8,
				Mode: "box", ReachRadius: 0.3 + rng.Float64()*0.9,
				ReachZMin: &zMin, ReachZMax: &zMaxA, AirMs: 1000,
			}},
		},
		Redirect: ContestRedirectPolicy{SameToward: "home"},
		Match:    ContestMatchContext{Target: 11, HomeScore: rng.Intn(10), AwayScore: rng.Intn(10), Server: "home"},
	}
	return in
}

func TestRecommendOracleRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20261201))
	for caseID := 0; caseID < 300; caseID++ {
		in := randomContestInput(rng, caseID)
		in.normalize()
		resp, err := recommend(in)
		if err != nil {
			t.Fatalf("case %d: recommend error: %v", caseID, err)
		}
		q, err := in.awayContestant()
		if err != nil {
			t.Fatalf("case %d: %v", caseID, err)
		}
		// 独立复算每个（队员,h）的计数，并与引擎 Ranking 逐项比对。
		oracleCounts := map[string]int{}
		bestCount, bestH, bestPlayerIdx := -1, 0, -1
		for pi, p := range in.Home.Players {
			for h := in.Home.Window.Start; h <= in.Home.Window.End; h++ {
				cnt := 0
				for a := in.Away.Window.Start; a <= in.Away.Window.End; a++ {
					if oraclePairCount(in, p, h, q, a) {
						cnt++
					}
				}
				key := fmt.Sprintf("%s@%d", p.ID, h)
				oracleCounts[key] = cnt
				if cnt > bestCount || (cnt == bestCount && (bestPlayerIdx < 0 || h < bestH || (h == bestH && pi < bestPlayerIdx))) {
					bestCount, bestH, bestPlayerIdx = cnt, h, pi
				}
			}
		}
		if len(resp.Ranking) != len(oracleCounts) {
			t.Fatalf("case %d: ranking 条数 %d !=  oracle %d", caseID, len(resp.Ranking), len(oracleCounts))
		}
		for _, pair := range resp.Ranking {
			key := fmt.Sprintf("%s@%d", pair.PlayerID, pair.HomeJumpMs)
			want, ok := oracleCounts[key]
			if !ok {
				t.Fatalf("case %d: 引擎出现未知组合 %s", caseID, key)
			}
			if pair.Count != want {
				t.Fatalf("case %d: %s 引擎计数 %d != 独立复算 %d（情景 %+v）", caseID, key, pair.Count, want, in)
			}
		}
		if bestCount == 0 {
			if resp.Recommendation != nil {
				t.Fatalf("case %d: 全零时不应有推荐", caseID)
			}
			continue
		}
		if resp.Recommendation == nil {
			t.Fatalf("case %d: 最佳计数 %d 但无推荐", caseID, bestCount)
		}
		top := resp.Recommendation
		wantPlayer := in.Home.Players[bestPlayerIdx].ID
		if top.PlayerID != wantPlayer || top.JumpMs != bestH || top.Count != bestCount {
			t.Fatalf("case %d: 推荐 %s@%d count%d !=  oracle %s@%d count%d",
				caseID, top.PlayerID, top.JumpMs, top.Count, wantPlayer, bestH, bestCount)
		}
	}
}
