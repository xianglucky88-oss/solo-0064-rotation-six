package workbench

func (m *match) work(target int, extra int) {
	active := make([]bool, len(m.players))
	for _, i := range m.line {
		active[i] = true
		m.fatigue[i] = min(40, m.fatigue[i]+1)
	}
	m.fatigue[target] = min(40, m.fatigue[target]+extra)
	for i, on := range active {
		if !on {
			m.fatigue[i] = max(0, m.fatigue[i]-3)
		}
	}
}
func (m *match) grade(slot int, skill func(Player) int) float64 {
	index := m.line[slot]
	return float64(skill(m.players[index])-m.fatigue[index]/2) / 100
}
