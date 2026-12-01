package workbench

import "math/rand"

// randomStream is a single seeded math/rand sequence exposed by index. It
// grows lazily, so any number of matches can fork at arbitrary sampling
// positions and read the same value the original stream would have produced.
// A rally draws exactly two samples (reception, then the resolve roll), which
// keeps the position equal to twice the number of rallies played.
type randomStream struct {
	source *rand.Rand
	values []float64
}

func (s *randomStream) at(index int) float64 {
	for len(s.values) <= index {
		s.values = append(s.values, s.source.Float64())
	}
	return s.values[index]
}

type rng struct {
	stream *randomStream
	next   int
}

func newRNG(seed int64) *rng {
	return &rng{stream: &randomStream{source: rand.New(rand.NewSource(seed))}}
}

func (r *rng) Float64() float64 {
	value := r.stream.at(r.next)
	r.next++
	return value
}

// clone forks the sampling position. Values come from the shared seeded
// stream, so sibling branches never disturb each other's random progress.
func (r *rng) clone() *rng { return &rng{stream: r.stream, next: r.next} }

// draws is the number of samples consumed so far.
func (r *rng) draws() int { return r.next }
