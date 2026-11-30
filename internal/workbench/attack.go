package workbench

func attackSlot(kind string) int {
	switch kind {
	case "quick":
		return 2
	case "tip":
		return 3
	default:
		return 1
	}
}
func (m *match) attackChance(kind string, set float64, home bool) float64 {
	slot := attackSlot(kind)
	power := m.awayGrade(slot, hitGrade)
	if home {
		power = m.grade(slot, hitGrade)
	}
	switch kind {
	case "quick":
		return .15 + .50*power + .45*set
	case "tip":
		return .42 + .33*power + .10*set
	default:
		return .20 + .57*power + .28*set
	}
}
