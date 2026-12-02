package workbench

// homeReceive resolves the receiving side's pass when the away team serves.
func (m *match) homeReceive(t Tactics, pressure float64) float64 {
	deep, short := m.grade(4, receiveGrade), m.grade(5, receiveGrade)
	skill := (deep + short) / 2
	switch t.Receive {
	case "deep":
		skill = deep + .12*(pressure-.55)
	case "short":
		skill = short + .12*(.55-pressure)
	}
	return limit(.5 + skill*.55 - pressure*.55 + (m.random.Float64()-.5)*.46)
}

// awayReceive resolves the receiving side's pass when the home team serves.
// The automatic away side keeps a fixed reception posture; in a duel the
// away coach's receipt tactic applies.
func (m *match) awayReceive(t Tactics, pressure float64) float64 {
	deep, short := m.awayGrade(4, receiveGrade), m.awayGrade(5, receiveGrade)
	skill := deep
	if m.duel {
		skill = (deep + short) / 2
		switch t.Receive {
		case "deep":
			skill = deep + .12*(pressure-.55)
		case "short":
			skill = short + .12*(.55-pressure)
		}
	}
	return limit(.5 + skill*.55 - pressure*.55 + (m.random.Float64()-.5)*.46)
}
