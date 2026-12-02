package workbench

var visitors = [6]Player{{"岚", 62, 53, 60, 68, 60}, {"丘", 75, 67, 56, 76, 70}, {"川", 60, 65, 79, 60, 56}, {"望", 72, 49, 57, 79, 78}, {"青", 55, 80, 61, 54, 46}, {"风", 66, 76, 63, 65, 57}}

func (m *match) awayGrade(slot int, skill func(Player) int) float64 {
	return float64(skill(m.awayPlayers[m.awayLine[slot]])) / 100
}
func (m *match) visitingAttack() string {
	return []string{"quick", "wing", "tip"}[(m.awayLine[2]+m.away/3)%3]
}
