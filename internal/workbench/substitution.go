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
	if m.swaps >= m.maxSwaps || s.Slot < 1 || s.Slot > 6 || s.Player < 0 || s.Player >= len(m.players) {
		return fmt.Errorf("换人超过本场名额（%d）或位置无效", m.maxSwaps)
	}
	if m.retired[s.Player] {
		return fmt.Errorf("伤退球员 %s 此后不能再上场", m.players[s.Player].Name)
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
