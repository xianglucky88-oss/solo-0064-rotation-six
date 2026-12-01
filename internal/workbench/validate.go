package workbench

import "fmt"

func validate(r request) error {
	if r.Target < 5 || r.Target > 25 || r.Seed < 1 || r.Seed > 99999999 || len(r.Players) < 6 || len(r.Players) > 10 || len(r.Actions) > 60 {
		return fmt.Errorf("目标分 5–25，种子 1–99999999，名单 6–10 人，回放最多 60 球")
	}
	names := map[string]bool{}
	for _, p := range r.Players {
		if !p.valid() || names[p.Name] {
			return fmt.Errorf("球员姓名必须唯一，各能力范围 1–99")
		}
		names[p.Name] = true
	}
	if _, ok := parseAwayMode(r.Opponent, r.Mode, r.AwayStyle, r.Strategy); !ok {
		return fmt.Errorf("客队打法无效：opponent 仅支持 classic（原有循环）或 scout（观察适应）")
	}
	return nil
}
