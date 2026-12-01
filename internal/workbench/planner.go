package workbench

import (
	"fmt"
	"sort"
)

// Vacancy 是当前轮转中一个因伤退而空出的位置。Slot 为 1 基位置号，
// Duty 为该位置的职责，Player/Name 是刚退场的原队员（审计用）。
type Vacancy struct {
	Slot   int    `json:"slot"`
	Duty   string `json:"duty"`
	Player int    `json:"player,omitempty"`
	Name   string `json:"name,omitempty"`
}

// Candidate 是赛前登记了可顶替职责的候补（替补席上、未退场的球员）。
type Candidate struct {
	Index int      `json:"index"`
	Name  string   `json:"name"`
	Roles []string `json:"roles"`
}

// Fill 是一组补位选择中的一条：把 Player 放到 Slot 缺位。
type Fill struct {
	Slot   int    `json:"slot"`
	Player int    `json:"player"`
	Duty   string `json:"duty,omitempty"`
}

// VacancyOptions 是一个缺位及其在当前选择下仍能凑齐合法六人的候补列表。
type VacancyOptions struct {
	Slot     int         `json:"slot"`
	Duty     string      `json:"duty"`
	DutyName string      `json:"dutyName"`
	Player   int         `json:"player,omitempty"`
	Name     string      `json:"name,omitempty"`
	Options  []Candidate `json:"options"`
}

// Plan 是教练从任一缺位开始选择时的完整规划结果。
type Plan struct {
	Remaining  int              `json:"remaining"` // 本场剩余换人名额
	Vacancies  []VacancyOptions `json:"vacancies"`
	Draft      []Fill           `json:"draft"`
	Feasible   bool             `json:"feasible"`   // 不考虑当前草稿，是否存在整组合法方案
	Extendable bool             `json:"extendable"` // 当前草稿能否扩展成整组合法六人
	Complete   bool             `json:"complete"`   // 所有缺位都已合法选定
	Reason     string           `json:"reason,omitempty"`
	Message    string           `json:"message,omitempty"`
}

// 规划结论原因码。
const (
	PlanReasonQuota     = "quota"    // 剩余名额少于缺位数
	PlanReasonCoverage  = "coverage" // 候补职责无法覆盖全部缺位
	PlanReasonDraft     = "draft"    // 当前草稿本身不合法
	PlanReasonNoVacancy = "no_vacancy"
	PlanReasonConfirmed = "confirmed" // 教练主动确认缺员判负
)

// PlanGroup 实现题目要求的筛选规则：对每个缺位，只返回在当前草稿之外
// 仍能与其余缺位一起完成“职责匹配 + 一人一位 + 名额限制”的候补。
//
// vacancies 为本次死球登记的全部缺位（可一次多人）；candidates 为当前
// 可上场的候补；draft 为教练已经做出的选择（可含正在编辑的缺位自身）；
// remaining 为本场剩余换人名额（整组每人扣一个）。
func PlanGroup(vacancies []Vacancy, candidates []Candidate, draft []Fill, remaining int) Plan {
	plan := Plan{
		Remaining: remaining,
		Vacancies: []VacancyOptions{},
		Draft:     normalizeFills(draft),
	}
	if len(vacancies) == 0 {
		plan.Feasible, plan.Extendable, plan.Complete = true, true, true
		return plan
	}

	vs := sortedVacancies(vacancies)
	cs := sortedCandidates(candidates)

	// 名额是整组的硬约束：每个缺位都要一人、一次换人。
	quotaOK := len(vs) <= remaining
	if !quotaOK {
		plan.Reason = PlanReasonQuota
		plan.Message = fmt.Sprintf("有 %d 个缺位，但本场只剩 %d 个换人名额，无法凑齐六人", len(vs), remaining)
	} else if ok, _ := matchingComplete(vs, cs, nil); !ok {
		plan.Reason = PlanReasonCoverage
		plan.Message = fmt.Sprintf("候补登记的职责无法覆盖全部缺位，凑不齐合法六人")
	}
	plan.Feasible = quotaOK && plan.Reason == ""

	// 当前草稿是否合法且可扩展（名额也是整组合法性的一部分）。
	extendable, draftReason := matchingComplete(vs, cs, plan.Draft)
	plan.Extendable = quotaOK && extendable
	if !extendable && plan.Reason == "" {
		plan.Reason = PlanReasonDraft
		plan.Message = draftReason
	}
	plan.Complete = quotaOK && len(plan.Draft) == len(vs) && extendable

	// 逐缺位计算可行候补。计算某个缺位的选项时，把该缺位自己的草稿选择
	// 视为待编辑值（不固定），其余草稿选择作为固定约束。
	// 名额不足时任何选择都无法凑齐合法六人，各缺位候选列表一律为空。
	for _, v := range vs {
		vo := VacancyOptions{
			Slot: v.Slot, Duty: v.Duty, DutyName: dutyLabel(v.Duty),
			Player: v.Player, Name: v.Name, Options: []Candidate{},
		}
		if quotaOK {
			for _, c := range cs {
				if !dutiesMatch(v.Duty, c.Roles) {
					continue
				}
				assign := make([]Fill, 0, len(plan.Draft)+1)
				for _, f := range plan.Draft {
					if f.Slot != v.Slot {
						assign = append(assign, f)
					}
				}
				assign = append(assign, Fill{Slot: v.Slot, Player: c.Index, Duty: v.Duty})
				if ok, _ := matchingComplete(vs, cs, assign); ok {
					vo.Options = append(vo.Options, c)
				}
			}
		}
		plan.Vacancies = append(plan.Vacancies, vo)
	}
	return plan
}

// normalizeFills 去重/排序草稿，保证输出稳定。
func normalizeFills(fills []Fill) []Fill {
	out := make([]Fill, 0, len(fills))
	seen := map[int]bool{}
	for _, f := range fills {
		if f.Slot <= 0 || seen[f.Slot] {
			continue
		}
		seen[f.Slot] = true
		out = append(out, Fill{Slot: f.Slot, Player: f.Player, Duty: f.Duty})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slot < out[j].Slot })
	return out
}

func sortedVacancies(vs []Vacancy) []Vacancy {
	out := append([]Vacancy(nil), vs...)
	sort.Slice(out, func(i, j int) bool { return out[i].Slot < out[j].Slot })
	return out
}

func sortedCandidates(cs []Candidate) []Candidate {
	out := append([]Candidate(nil), cs...)
	sort.Slice(out, func(i, j int) bool { return out[i].Index < out[j].Index })
	return out
}

// matchingComplete 判断固定草稿 assign（slot -> player）之外的缺位能否
// 用候补完成一一匹配，且职责全部相符、人员不重复。
func matchingComplete(vs []Vacancy, cs []Candidate, assign []Fill) (bool, string) {
	vBySlot := map[int]Vacancy{}
	for _, v := range vs {
		vBySlot[v.Slot] = v
	}
	cByIndex := map[int]Candidate{}
	for _, c := range cs {
		cByIndex[c.Index] = c
	}

	usedPlayer := map[int]int{} // player index -> slot fixed to
	fixedSlots := map[int]bool{}
	for _, f := range assign {
		v, ok := vBySlot[f.Slot]
		if !ok {
			return false, "选择了不存在的缺位位置"
		}
		c, ok := cByIndex[f.Player]
		if !ok {
			return false, "选择的候补不在可顶上名单中"
		}
		if !dutiesMatch(v.Duty, c.Roles) {
			return false, fmt.Sprintf("候补 %s 未登记可顶 %s", c.Name, dutyLabel(v.Duty))
		}
		if other, dup := usedPlayer[f.Player]; dup {
			return false, fmt.Sprintf("同一候补被安排到多个位置（slot %d 与 %d）", other, f.Slot)
		}
		usedPlayer[f.Player] = f.Slot
		fixedSlots[f.Slot] = true
	}

	// 待匹配缺位（草稿未覆盖的）。
	pending := []Vacancy{}
	for _, v := range sortedVacancies(vs) {
		if !fixedSlots[v.Slot] {
			pending = append(pending, v)
		}
	}
	if len(pending) == 0 {
		return true, ""
	}

	// 二部图匹配：缺位 -> 候补。已被固定草稿占用的候补视为已匹配。
	match := map[int]int{} // vacancy slot -> candidate index
	var augment func(vi int, seen map[int]bool) bool
	augment = func(vi int, seen map[int]bool) bool {
		v := pending[vi]
		for _, c := range sortedCandidates(cs) {
			if _, fixed := usedPlayer[c.Index]; fixed {
				continue
			}
			if !dutiesMatch(v.Duty, c.Roles) || seen[c.Index] {
				continue
			}
			seen[c.Index] = true
			if prevSlot, ok := match[c.Index]; !ok || augment(slotIndex(pending, prevSlot), seen) {
				match[c.Index] = v.Slot
				return true
			}
		}
		return false
	}
	for i := range pending {
		if !augment(i, map[int]bool{}) {
			return false, "候补职责或人数无法完成匹配"
		}
	}
	return true, ""
}

func slotIndex(vs []Vacancy, slot int) int {
	for i, v := range vs {
		if v.Slot == slot {
			return i
		}
	}
	return -1
}
