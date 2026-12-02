package workbench

import "math/rand"

type match struct {
	target, home, away, swaps int
	server, winner            string
	players                   []Player
	fatigue                   []int
	line, awayLine            [6]int
	rallies                   []Rally
	random                    *rand.Rand
	// duel, when set, makes both sides follow the tactics passed to playBall
	// instead of deriving the away side's choice automatically.
	duel bool
}

func newMatch(r request) *match {
	return newMatchSeed(r.Target, r.Players, r.Seed)
}

func newMatchSeed(target int, players []Player, seed int64) *match {
	order := [6]int{0, 1, 2, 3, 4, 5}
	return &match{target: target, server: "home", players: players, fatigue: make([]int, len(players)), line: order, awayLine: order, rallies: []Rally{}, random: rand.New(rand.NewSource(seed))}
}
