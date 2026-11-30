package workbench

import "fmt"

type Swap struct {
	Slot   int `json:"slot"`
	Player int `json:"player"`
}

func (m *match) substitute(s *Swap) error {
	if s == nil {
		return nil
	}
	if m.swaps >= 3 || s.Slot < 1 || s.Slot > 6 || s.Player < 0 || s.Player >= len(m.players) {
		return fmt.Errorf("换人超过三次或位置无效")
	}
	for _, i := range m.line {
		if i == s.Player {
			return fmt.Errorf("换上的球员已在场")
		}
	}
	m.line[s.Slot-1] = s.Player
	m.swaps++
	return nil
}
