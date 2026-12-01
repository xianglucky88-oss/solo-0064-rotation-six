package workbench

var visitors = [6]Player{{"岚", 62, 53, 60, 68, 60}, {"丘", 75, 67, 56, 76, 70}, {"川", 60, 65, 79, 60, 56}, {"望", 72, 49, 57, 79, 78}, {"青", 55, 80, 61, 54, 46}, {"风", 66, 76, 63, 65, 57}}

func (m *match) awayGrade(slot int, skill func(Player) int) float64 {
	return float64(skill(visitors[m.awayLine[slot]])) / 100
}
func (m *match) visitingAttack() string {
	return []string{"quick", "wing", "tip"}[(m.awayLine[2]+m.away/3)%3]
}

// awaySpots 按当前客队轮转站位生成展示用名单（客队为内置队伍，无疲劳/换人）。
func (m *match) awaySpots() []Spot {
	out := make([]Spot, 0, 6)
	for slot, index := range m.awayLine {
		p := visitors[index]
		out = append(out, Spot{Slot: slot + 1, Index: index, Name: p.Name, Fatigue: 0})
	}
	return out
}
