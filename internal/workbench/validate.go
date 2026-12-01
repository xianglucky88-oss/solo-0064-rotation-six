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
	if p := r.Practice; p != nil {
		if p.Before < 0 || p.Before > len(r.Actions) {
			return fmt.Errorf("练习开练位置须在 0 到 %d 之间", len(r.Actions))
		}
		if !p.validLeads(len(r.Players)) {
			return fmt.Errorf("深接与短接负责人须为名单内的球员")
		}
		if !p.validPassLine() {
			return fmt.Errorf("达标线只能取 0.45 或 0.70")
		}
		if !p.validAdopt() {
			return fmt.Errorf("采用分工只能是 deep、short 或留空")
		}
		if !p.validAdoptLead(len(r.Players)) {
			return fmt.Errorf("采用的接发人编号无效")
		}
	}
	return nil
}
