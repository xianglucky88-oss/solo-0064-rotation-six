package workbench

func (m *match) block(tactic string, kind string, home bool) float64 {
	if !home {
		return .12 + m.awayGrade(2, blockGrade)*.18
	}
	grade := (m.grade(1, blockGrade) + m.grade(2, blockGrade)) / 2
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
	return .08 + grade*.25 + adjustment
}
