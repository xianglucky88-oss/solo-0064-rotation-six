package workbench

func (m *match) servingPressure() float64 {
	if m.server == "home" {
		return m.grade(0, serveGrade)
	}
	return m.awayGrade(0, serveGrade)
}
