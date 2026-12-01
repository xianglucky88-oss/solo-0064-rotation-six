package workbench

import "fmt"

const maxActions = 300

func validate(r request) error {
	if r.Seed < 1 || r.Seed > 99999999 || len(r.Players) < 6 || len(r.Players) > 10 || len(r.Actions) > maxActions {
		return fmt.Errorf("种子 1–99999999，名单 6–10 人，整场回放最多 %d 球", maxActions)
	}
	names := map[string]bool{}
	for _, p := range r.Players {
		if !p.valid() || names[p.Name] {
			return fmt.Errorf("球员姓名必须唯一，各能力范围 1–99")
		}
		names[p.Name] = true
	}
	if len(r.Intermissions) > 2 {
		return fmt.Errorf("三局两胜最多只有两次局间")
	}
	for i, in := range r.Intermissions {
		if err := validateIntermission(in, len(r.Players)); err != nil {
			return fmt.Errorf("第 %d 次局间：%w", i+1, err)
		}
	}
	return nil
}

func validateIntermission(in Intermission, n int) error {
	seen := map[int]bool{}
	for _, p := range in.Lineup {
		if p < 0 || p >= n || seen[p] {
			return fmt.Errorf("下一局首发必须是六个不同的在册球员")
		}
		seen[p] = true
	}
	if len(in.Available) != n {
		return fmt.Errorf("每名球员都要登记可来的理疗时段")
	}
	for p, slots := range in.Available {
		slotsSeen := map[int]bool{}
		for _, s := range slots {
			if s < 1 || s > therapySegments || slotsSeen[s] {
				return fmt.Errorf("第 %d 名球员的理疗时段只能是 1–4 且不重复", p+1)
			}
			slotsSeen[s] = true
		}
	}
	if len(in.Goals) != n {
		return fmt.Errorf("每名球员都要登记开球前疲劳上限")
	}
	for p, goal := range in.Goals {
		if goal < 0 || goal > 40 {
			return fmt.Errorf("第 %d 名球员的疲劳上限需在 0–40 之间", p+1)
		}
	}
	if in.Relax != nil && (*in.Relax < 0 || *in.Relax >= n) {
		return fmt.Errorf("放宽目标的球员编号无效")
	}
	if in.RelaxedGoal != nil && (*in.RelaxedGoal < 0 || *in.RelaxedGoal > 40) {
		return fmt.Errorf("放宽后的疲劳上限需在 0–40 之间")
	}
	used := map[int]bool{}
	for _, t := range in.Therapy {
		if t.Segment < 1 || t.Segment > therapySegments || t.Player < 0 || t.Player >= n {
			return fmt.Errorf("理疗安排越界")
		}
		if used[t.Segment] {
			return fmt.Errorf("第 %d 段理疗只能给一人", t.Segment)
		}
		used[t.Segment] = true
	}
	return nil
}
