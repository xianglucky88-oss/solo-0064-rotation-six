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
	feedRandom                *rand.Rand
	mode                      string
}

func newMatch(r request) *match {
	order := [6]int{0, 1, 2, 3, 4, 5}
	return &match{
		target:     r.Target,
		server:     "home",
		players:    r.Players,
		fatigue:    make([]int, len(r.Players)),
		line:       order,
		awayLine:   order,
		rallies:    []Rally{},
		random:     rand.New(rand.NewSource(r.Seed)),
		feedRandom: rand.New(rand.NewSource(r.Seed + feedSeedSalt)),
		mode:       ModeNormal,
	}
}

// feedSeedSalt keeps the dedicated feed-ball stream independent from the
// official-rally stream, so practice feeds never consume official samples.
const feedSeedSalt int64 = 0x4645_4544_5933 // "FEEDY3"
