package workbench

import "math/rand"

// 三局两胜：前两局目标 9 分，决胜局目标 5 分；每局沿用领先两分与目标分加五封顶。
var setTargets = []int{9, 9, 5}

// 开球方按主队、客队、主队轮换。
var setServers = []string{"home", "away", "home"}

type match struct {
	random         *rand.Rand
	players        []Player
	fatigue        []int
	line, awayLine [6]int
	rallies        []Rally
	sets           []SetResult
	target         int
	number         int
	home, away     int
	homeWins       int
	awayWins       int
	swaps          int
	server         string
	winner         string
}

func newMatch(r request) *match {
	order := [6]int{0, 1, 2, 3, 4, 5}
	return &match{
		random:   rand.New(rand.NewSource(r.Seed)),
		players:  r.Players,
		fatigue:  make([]int, len(r.Players)),
		line:     order,
		awayLine: order,
		rallies:  []Rally{},
		sets:     []SetResult{},
		number:   1,
		target:   setTargets[0],
		server:   setServers[0],
	}
}

// finished 表示已经赢下两局，整场结束。
func (m *match) finished() bool {
	return m.homeWins == 2 || m.awayWins == 2
}
