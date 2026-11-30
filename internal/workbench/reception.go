package workbench

func (m *match) receive(a Action, pressure float64) float64 {
	skill := m.awayGrade(4, receiveGrade)
	if m.server == "away" {
		deep, short := m.grade(4, receiveGrade), m.grade(5, receiveGrade)
		switch a.Receive {
		case "deep":
			skill = deep + .12*(pressure-.55)
		case "short":
			skill = short + .12*(.55-pressure)
		default:
			skill = (deep + short) / 2
		}
	}
	return limit(.5 + skill*.55 - pressure*.55 + (m.random.Float64()-.5)*.46)
}
