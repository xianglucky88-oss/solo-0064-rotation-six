package workbench

import "fmt"

const (
	EndReasonScore    = "score"    // 按比分规则正常结束
	EndReasonShortage = "shortage" // 缺员判对方获胜

	EpisodeResolved = "resolved" // 整组补位已确认并生效
	EpisodeForfeit  = "forfeit"  // 无法凑齐六人，缺员判负
)

// resolveInjuries 把登记的伤退球员下标解析为当前轮转中的缺位。
// 伤退必须发生在当前在场的六名队员身上；退出者不能重复登记。
func (m *match) resolveInjuries(ids []int) ([]Vacancy, []InjuryPlayer, error) {
	vs := make([]Vacancy, 0, len(ids))
	injured := make([]InjuryPlayer, 0, len(ids))
	seen := map[int]bool{}
	for _, id := range ids {
		if id < 0 || id >= len(m.players) {
			return nil, nil, fmt.Errorf("伤退球员下标 %d 不在名单中", id)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		if m.retired[id] {
			return nil, nil, fmt.Errorf("球员 %s 已伤退，不能再次登记", m.players[id].Name)
		}
		slot, duty := m.slotAndDutyOf(id)
		if slot == 0 {
			return nil, nil, fmt.Errorf("球员 %s 当前不在轮转阵容中，无法登记为伤退缺位", m.players[id].Name)
		}
		vs = append(vs, Vacancy{Slot: slot, Duty: duty, Player: id, Name: m.players[id].Name})
		injured = append(injured, InjuryPlayer{
			Player: id, Name: m.players[id].Name, Slot: slot, Duty: duty, DutyName: dutyLabel(duty),
		})
	}
	if len(vs) == 0 {
		return nil, nil, fmt.Errorf("伤退登记至少需要一名球员")
	}
	return vs, injured, nil
}

// resolveFill 把一条补位输入解析为名单下标（支持按姓名指定）。
func (m *match) resolveFill(r Replacement) (Fill, error) {
	idx, provided := r.PlayerIndex()
	if !provided || idx < 0 {
		name := r.Name
		if name == "" {
			return Fill{}, fmt.Errorf("补位缺少候补球员")
		}
		matches := []int{}
		for i, p := range m.players {
			if p.Name == name {
				matches = append(matches, i)
			}
		}
		if len(matches) == 0 {
			return Fill{}, fmt.Errorf("候补名单中找不到球员 %q", name)
		}
		if len(matches) > 1 {
			return Fill{}, fmt.Errorf("球员姓名 %q 不唯一", name)
		}
		idx = matches[0]
	}
	if idx < 0 || idx >= len(m.players) {
		return Fill{}, fmt.Errorf("补上球员下标 %d 不在名单中", idx)
	}
	return Fill{Slot: r.Slot, Player: idx, Duty: r.Duty}, nil
}

// planPending 为尚未写入回放的伤退登记生成教练规划结果（/api/plan 用）。
func (m *match) planPending(ids []int, draft []Fill, remaining *int) (*Plan, []InjuryPlayer, error) {
	vs, injured, err := m.resolveInjuries(ids)
	if err != nil {
		return nil, nil, err
	}
	left := m.remainingSwaps()
	if remaining != nil {
		left = *remaining
		if left < 0 {
			left = 0
		}
	}
	plan := PlanGroup(vs, m.benchCandidates(), draft, left)
	return &plan, injured, nil
}

// handleInjuryAction 在死球时点处理一个伤退批次：
// 要么整组合法、原子换人与扣名额后返回（随后正常打这一球），
// 要么确认无法凑齐六人，置比赛为缺员判负并保留已有比分与回合。
func (m *match) handleInjuryAction(a Action) error {
	ids := a.Injuries
	if len(ids) == 0 {
		return fmt.Errorf("伤退登记至少需要一名球员")
	}
	vs, injured, err := m.resolveInjuries(ids)
	if err != nil {
		return err
	}

	episode := InjuryEpisode{
		ID:         len(m.episodes) + 1,
		AfterRally: len(m.rallies),
		Home:       m.home,
		Away:       m.away,
		Server:     m.server,
		Injured:    injured,
		Fills:      []FillRecord{},
	}

	// 伤退登记即刻生效：退出球员此后不能再上场（无论本批最终如何结局）。
	for _, inj := range injured {
		m.retired[inj.Player] = true
	}

	candidates := m.benchCandidates()
	remaining := m.remainingSwaps()
	global := PlanGroup(vs, candidates, nil, remaining)

	fills := make([]Fill, 0, len(a.Replacements))
	for _, r := range a.Replacements {
		f, err := m.resolveFill(r)
		if err != nil {
			return err
		}
		fills = append(fills, f)
	}

	groupComplete := len(fills) == len(vs)
	if groupComplete {
		slotSet := map[int]bool{}
		for _, f := range fills {
			if slotSet[f.Slot] {
				groupComplete = false
				break
			}
			slotSet[f.Slot] = true
		}
	}
	if groupComplete {
		if ok, _ := matchingComplete(vs, candidates, fills); !ok || len(vs) > remaining {
			groupComplete = false
		}
	}

	switch {
	case a.Forfeit || (!groupComplete && !global.Feasible):
		// 名额不足或职责无法覆盖：不先换上任何人，整批维持原样，
		// 比赛以缺员判对方（客队）获胜，保留已打各球与当时比分。
		episode.Status = EpisodeForfeit
		episode.Reason = global.Reason
		if episode.Reason == "" && a.Forfeit {
			episode.Reason = PlanReasonConfirmed
		}
		episode.Message = shortageMessage(vs, remaining, global, a.Forfeit)
		episode.EndedAtRally = len(m.rallies)
		m.episodes = append(m.episodes, episode)
		m.winner = "away"
		m.endReason = EndReasonShortage
		return nil

	case groupComplete:
		// 整组确认：原子地占据缺位、扣减名额，然后下一球按实际六人计算。
		records := make([]FillRecord, 0, len(fills))
		vBySlot := map[int]Vacancy{}
		for _, v := range vs {
			vBySlot[v.Slot] = v
		}
		for _, f := range fills {
			v := vBySlot[f.Slot]
			injuredName := ""
			injuredPlayer := -1
			for _, inj := range injured {
				if inj.Slot == f.Slot {
					injuredName = inj.Name
					injuredPlayer = inj.Player
					break
				}
			}
			m.line[f.Slot-1] = f.Player
			records = append(records, FillRecord{
				Slot:          f.Slot,
				Duty:          v.Duty,
				DutyName:      dutyLabel(v.Duty),
				InjuredPlayer: injuredPlayer,
				InjuredName:   injuredName,
				Player:        f.Player,
				Name:          m.players[f.Player].Name,
			})
		}
		m.swaps += len(fills)
		episode.Status = EpisodeResolved
		episode.Fills = records
		episode.AtRally = len(m.rallies) + 1
		episode.EndedAtRally = len(m.rallies) + 1
		m.episodes = append(m.episodes, episode)
		return nil

	default:
		// 客观上存在合法整组方案，但回放没有给出确认后的完整分组。
		return fmt.Errorf("伤退补位尚未整组确认：每个缺位都需要一名候补且整组才能生效")
	}
}

func shortageMessage(vs []Vacancy, remaining int, plan Plan, explicit bool) string {
	switch plan.Reason {
	case PlanReasonQuota:
		return fmt.Sprintf("登记 %d 人伤退、需 %d 次换人，但本场仅剩 %d 个名额，按缺员判客队获胜", len(vs), len(vs), remaining)
	case PlanReasonCoverage:
		return "候补赛前登记的职责无法覆盖全部缺位，凑不齐合法六人，按缺员判客队获胜"
	default:
		if explicit {
			return "教练确认无法凑齐合法六人，按缺员判客队获胜"
		}
		return plan.Message
	}
}

// snapshot 把比赛状态组装为 API 结果。
func (m *match) snapshot() result {
	retired := m.retiredPlayers()
	episodes := make([]InjuryEpisode, len(m.episodes))
	copy(episodes, m.episodes)
	for i := range episodes {
		if episodes[i].Substitutions == nil {
			episodes[i].Substitutions = episodes[i].Fills
		}
		if episodes[i].EndedAt == 0 {
			episodes[i].EndedAt = episodes[i].EndedAtRally
		}
	}
	r := result{
		Home:           m.home,
		Away:           m.away,
		Server:         m.server,
		Winner:         m.winner,
		Swaps:          m.swaps,
		Lineup:         spots(m.line[:], m.players, m.fatigue),
		Bench:          m.bench(),
		Rallies:        m.rallies,
		Episodes:       episodes,
		Retired:        retired,
		EndReason:      m.endReason,
		RemainingSwaps: m.remainingSwaps(),
		MaxSwaps:       m.maxSwaps,
		Events:         episodes,
		Injured:        retired,
		Forfeit:        m.endReason == EndReasonShortage,
		Shortage:       m.endReason == EndReasonShortage,
	}
	if r.Rallies == nil {
		r.Rallies = []Rally{}
	}
	if r.Episodes == nil {
		r.Episodes = []InjuryEpisode{}
	}
	if r.Retired == nil {
		r.Retired = []InjuryPlayer{}
	}
	return r
}
