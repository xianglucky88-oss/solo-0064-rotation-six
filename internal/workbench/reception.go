package workbench

// receive rolls one reception. The single perturbation draw is unchanged from
// the normal model; only the skill composition differs when an adopted drill
// formation is spent on this home reception. It returns the receiver's name
// when an adopted formation was used, otherwise an empty string.
func (m *match) receive(a Action, pressure float64) (float64, string) {
	perturbation := (m.random.Float64() - .5) * .46
	if m.server == "away" {
		if m.adoptionPending() {
			m.practiceConsumed = true
			m.practiceConsumedBall = len(m.rallies) + 1
			return practiceQuality(
					m.players[m.practiceReceiver].Receive,
					m.fatigue[m.practiceReceiver],
					m.practiceSide, pressure, perturbation),
				m.players[m.practiceReceiver].Name
		}
		deep, short := m.grade(4, receiveGrade), m.grade(5, receiveGrade)
		skill := (deep + short) / 2
		switch a.Receive {
		case "deep":
			skill = deep + .12*(pressure-.55)
		case "short":
			skill = short + .12*(.55-pressure)
		}
		return limit(.5 + skill*.55 - pressure*.55 + perturbation), ""
	}
	skill := m.awayGrade(4, receiveGrade)
	return limit(.5 + skill*.55 - pressure*.55 + perturbation), ""
}
