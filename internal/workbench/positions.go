package workbench

type Spot struct {
	Slot    int    `json:"slot"`
	Index   int    `json:"index"`
	Name    string `json:"name"`
	Fatigue int    `json:"fatigue"`
}

func spots(indices []int, players []Player, energy []int) []Spot {
	out := make([]Spot, 0, len(indices))
	for i, j := range indices {
		out = append(out, Spot{i + 1, j, players[j].Name, energy[j]})
	}
	return out
}
func (m *match) bench() []Spot {
	active := make([]bool, len(m.players))
	for _, j := range m.line {
		active[j] = true
	}
	out := []int{}
	for j, on := range active {
		if !on {
			out = append(out, j)
		}
	}
	return spots(out, m.players, m.fatigue)
}
