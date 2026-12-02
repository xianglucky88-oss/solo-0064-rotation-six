package workbench

import "math/rand"

type match struct {
	target, home, away, swaps int
	server, winner            string
	players                   []Player
	awayPlayers               []Player
	fatigue                   []int
	line, awayLine            [6]int
	rallies                   []Rally
	random                    *rand.Rand
}

func newMatch(r request) *match {
	order := [6]int{0, 1, 2, 3, 4, 5}
	away := r.AwayPlayers
	if len(away) == 0 {
		away = visitors[:]
	}
	return &match{target: r.Target, server: "home", players: r.Players, awayPlayers: away, fatigue: make([]int, len(r.Players)), line: order, awayLine: order, rallies: []Rally{}, random: rand.New(rand.NewSource(r.Seed))}
}
