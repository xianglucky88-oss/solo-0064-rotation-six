package workbench

import "math/rand"

const defaultMaxSwaps = 3

type match struct {
	target, home, away, swaps int
	maxSwaps                  int
	server, winner            string
	endReason                 string
	players                   []Player
	fatigue                   []int
	line, awayLine            [6]int
	retired                   map[int]bool
	episodes                  []InjuryEpisode
	rallies                   []Rally
	random                    *rand.Rand
}

func newMatch(r request) *match {
	order := [6]int{0, 1, 2, 3, 4, 5}
	maxSwaps := r.MaxSwaps
	if maxSwaps == 0 {
		maxSwaps = r.SwapLimit
	}
	if maxSwaps == 0 {
		maxSwaps = r.SubstitutionCap
	}
	if maxSwaps <= 0 {
		maxSwaps = defaultMaxSwaps
	}
	return &match{
		target: r.Target, server: "home", players: r.Players,
		fatigue: make([]int, len(r.Players)), line: order, awayLine: order,
		maxSwaps: maxSwaps,
		retired:  map[int]bool{},
		episodes: []InjuryEpisode{},
		rallies:  []Rally{},
		random:   rand.New(rand.NewSource(r.Seed)),
	}
}

func (m *match) remainingSwaps() int {
	left := m.maxSwaps - m.swaps
	if left < 0 {
		return 0
	}
	return left
}
