package workbench

import "fmt"

func validate(r request) error {
	if r.Target < 5 || r.Target > 25 || r.Seed < 1 || r.Seed > 99999999 || len(r.Players) < 6 || len(r.Players) > 10 || len(r.Actions) > 60 {
		return fmt.Errorf("目标分 5–25，种子 1–99999999，名单 6–10 人，回放最多 60 球")
	}
	if err := validateRoster(r.Players, "主队"); err != nil {
		return err
	}
	if len(r.AwayPlayers) > 0 {
		if len(r.AwayPlayers) < 6 || len(r.AwayPlayers) > 10 {
			return fmt.Errorf("客队名单需 6–10 人")
		}
		if err := validateRoster(r.AwayPlayers, "客队"); err != nil {
			return err
		}
	}
	return nil
}

func validateRoster(players []Player, side string) error {
	names := map[string]bool{}
	for _, p := range players {
		if !p.valid() || names[p.Name] {
			return fmt.Errorf("%s球员姓名必须唯一，各能力范围 1–99", side)
		}
		names[p.Name] = true
	}
	return nil
}
