package workbench

var visitors = [6]Player{
	{Name: "岚", Serve: 62, Receive: 53, Set: 60, Hit: 68, Block: 60},
	{Name: "丘", Serve: 75, Receive: 67, Set: 56, Hit: 76, Block: 70},
	{Name: "川", Serve: 60, Receive: 65, Set: 79, Hit: 60, Block: 56},
	{Name: "望", Serve: 72, Receive: 49, Set: 57, Hit: 79, Block: 78},
	{Name: "青", Serve: 55, Receive: 80, Set: 61, Hit: 54, Block: 46},
	{Name: "风", Serve: 66, Receive: 76, Set: 63, Hit: 65, Block: 57},
}

func (m *match) awayGrade(slot int, skill func(Player) int) float64 {
	return float64(skill(visitors[m.awayLine[slot]])) / 100
}
func (m *match) visitingAttack() string {
	return []string{"quick", "wing", "tip"}[(m.awayLine[2]+m.away/3)%3]
}
