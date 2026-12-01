package workbench

import "math/rand"

type match struct {
	target, home, away, swaps int
	server, winner            string
	mode                      string
	players                   []Player
	fatigue                   []int
	line, awayLine            [6]int
	rallies                   []Rally
	random                    *rand.Rand
}

func newMatch(r request) *match {
	order := [6]int{0, 1, 2, 3, 4, 5}
	mode, _ := parseAwayMode(r.Opponent, r.Mode, r.AwayStyle, r.Strategy)
	return &match{target: r.Target, server: "home", mode: mode, players: r.Players, fatigue: make([]int, len(r.Players)), line: order, awayLine: order, rallies: []Rally{}, random: rand.New(rand.NewSource(r.Seed))}
}
