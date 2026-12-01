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

	// Reception-drill adoption. The drill itself is computed before a formal
	// ball and never touches match fatigue or the random source; only an
	// adopted formation changes the next formal home reception.
	practiceArmed        bool
	practiceSide         string
	practiceReceiver     int
	practiceConsumed     bool
	practiceConsumedBall int
}

func newMatch(r request) *match {
	order := [6]int{0, 1, 2, 3, 4, 5}
	return &match{target: r.Target, server: "home", players: r.Players, fatigue: make([]int, len(r.Players)), line: order, awayLine: order, rallies: []Rally{}, random: rand.New(rand.NewSource(r.Seed))}
}
