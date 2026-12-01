package workbench

type match struct {
	target, home, away, swaps int
	history                   int
	server, winner            string
	players                   []Player
	fatigue                   []int
	line, awayLine            [6]int
	rallies                   []Rally
	random                    *rng
}

func newMatch(r request) *match {
	order := [6]int{0, 1, 2, 3, 4, 5}
	return &match{target: r.Target, server: "home", players: r.Players, fatigue: make([]int, len(r.Players)), line: order, awayLine: order, rallies: []Rally{}, random: newRNG(r.Seed)}
}

// clone copies every mutable field so a trial rally can be evaluated without
// touching the original score, rotation, fatigue or random position.
func (m *match) clone() *match {
	next := *m
	next.fatigue = append([]int(nil), m.fatigue...)
	next.rallies = append([]Rally(nil), m.rallies...)
	next.random = m.random.clone()
	return &next
}

// snapshot captures the whole continuation state of a live match.
func (m *match) snapshot() endgameState {
	return endgameState{
		Home:     m.home,
		Away:     m.away,
		Server:   m.server,
		Swaps:    m.swaps,
		Line:     m.line,
		AwayLine: m.awayLine,
		Fatigue:  append([]int(nil), m.fatigue...),
		Draws:    m.random.draws(),
	}
}

// resume rebuilds a match from a saved endgame state at the exact random
// sampling position. Each rally consumes two samples, so Draws is validated
// against the rally count when the state was cut.
func resume(r request, e endgameState) (*match, error) {
	if err := e.valid(r); err != nil {
		return nil, err
	}
	m := newMatch(r)
	m.home, m.away = e.Home, e.Away
	m.server, m.swaps = e.Server, e.Swaps
	m.line, m.awayLine = e.Line, e.AwayLine
	m.history = e.Played
	m.fatigue = append([]int(nil), e.Fatigue...)
	m.random = newRNG(r.Seed)
	for i := 0; i < e.Draws; i++ {
		m.random.Float64()
	}
	return m, nil
}
