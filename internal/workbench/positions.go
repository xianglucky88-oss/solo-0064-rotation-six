package workbench

type Spot struct {
	Slot    int    `json:"slot"`
	Index   int    `json:"index"`
	Name    string `json:"name"`
	Fatigue int    `json:"fatigue"`
}

func spots(indices []int, players []Player, energy []int) []Spot {
	out := make([]Spot, 0, len(indices))
	for i, j := range indices {
		out = append(out, Spot{i + 1, j, players[j].Name, energy[j]})
	}
	return out
}
func (m *match) bench() []Spot {
	active := make([]bool, len(m.players))
	for _, j := range m.line {
		if j >= 0 {
			active[j] = true
		}
	}
	out := []int{}
	for j, on := range active {
		if !on && !m.retired[j] {
			out = append(out, j)
		}
	}
	return spots(out, m.players, m.fatigue)
}

// retiredPlayers 返回永久退场球员的审计信息（按名单下标排序）。
// 位置/职责取自伤退登记时的缺位记录（补齐后原 slot 已被候补占据）。
func (m *match) retiredPlayers() []InjuryPlayer {
	byPlayer := map[int]InjuryPlayer{}
	for _, ep := range m.episodes {
		for _, inj := range ep.Injured {
			if _, ok := byPlayer[inj.Player]; !ok {
				byPlayer[inj.Player] = inj
			}
		}
	}
	out := make([]InjuryPlayer, 0, len(byPlayer))
	for j := 0; j < len(m.players); j++ {
		if info, ok := byPlayer[j]; ok {
			out = append(out, info)
		}
	}
	return out
}

// slotAndDutyOf 返回球员当前在主队轮转中的 1 基位置与职责；
// 已不在线上（例如刚被换下）时 slot 返回 0。
func (m *match) slotAndDutyOf(player int) (int, string) {
	for k, j := range m.line {
		if j == player {
			slot := k + 1
			return slot, dutyForSlot(slot)
		}
	}
	return 0, ""
}

// benchCandidates 构造规划用候补列表：替补席、未伤退、名单下标合法。
func (m *match) benchCandidates() []Candidate {
	active := make([]bool, len(m.players))
	for _, j := range m.line {
		if j >= 0 {
			active[j] = true
		}
	}
	out := []Candidate{}
	for j, p := range m.players {
		if active[j] || m.retired[j] {
			continue
		}
		out = append(out, Candidate{Index: j, Name: p.Name, Roles: p.registeredRoles()})
	}
	return out
}
