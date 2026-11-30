package workbench

func (m *match) set(pass float64, home bool) float64 {
	if home {
		return limit(pass*.65 + m.grade(2, setGrade)*.35)
	}
	return limit(pass*.65 + m.awayGrade(2, setGrade)*.35)
}
