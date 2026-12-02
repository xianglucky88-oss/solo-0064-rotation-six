package workbench

func (m *match) block(tactic string, kind string, home bool) float64 {
	if !home {
		// The automatic visitors keep their fixed baseline block in the
		// single-player simulator; in a duel the away coach's tactic applies.
		grade := m.awayGrade(2, blockGrade)
		if !m.duel {
			return .12 + grade*.18
		}
		return .08 + grade*.25 + blockAdjustment(tactic, kind)
	}
	grade := (m.grade(1, blockGrade) + m.grade(2, blockGrade)) / 2
	return .08 + grade*.25 + blockAdjustment(tactic, kind)
}

func blockAdjustment(tactic, kind string) float64 {
	adjustment := .03
	if tactic == "commit" {
		adjustment = -.03
		if kind == "quick" {
			adjustment = .17
		}
	}
	if tactic == "spread" && kind == "wing" {
		adjustment = .11
	}
	return adjustment
}
