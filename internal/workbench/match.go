package workbench

import "math/rand"

type match struct {
	target, home, away, swaps int
	server, winner            string
	players                   []Player
	fatigue                   []int
	line, awayLine            [6]int
	rallies                   []Rally
	seed                      int64
	random                    *rand.Rand
}

func newMatch(r request) *match {
	order := [6]int{0, 1, 2, 3, 4, 5}
	return &match{target: r.Target, server: "home", players: r.Players, fatigue: make([]int, len(r.Players)), line: order, awayLine: order, rallies: []Rally{}, seed: r.Seed, random: rand.New(rand.NewSource(r.Seed))}
}
