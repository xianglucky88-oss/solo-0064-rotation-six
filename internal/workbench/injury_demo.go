package workbench

import "net/http"

// injuryDemoSeed 与下方动作序列是固定种子下手工核对过的回放：
// 第 1 球用丙完成一次普通换人（用掉 1 个名额），第 2 球客队得分、
// 发球权由主队换到客队；随后死球时点登记两名首发伤退。
const injuryDemoSeed int64 = 1

// injuryDemoPlayers 构造题目中的甲乙组合：六名首发 + 四名候补
// （甲、乙是本次伤退补位的关键两人，丙用于提前用掉一个名额，丁为无关候补）。
// 甲（下标 6）赛前登记可顶接发与组织；乙（下标 7）只能顶组织。
func injuryDemoPlayers() []Player {
	return []Player{
		{Name: "首发0", Serve: 70, Receive: 66, Set: 60, Hit: 72, Block: 66, Roles: []string{DutyServe}},
		{Name: "首发1", Serve: 68, Receive: 64, Set: 62, Hit: 80, Block: 72, Roles: []string{DutyAttack}},
		{Name: "组织原任", Serve: 60, Receive: 62, Set: 88, Hit: 70, Block: 74, Roles: []string{DutySet}},
		{Name: "首发3", Serve: 64, Receive: 68, Set: 60, Hit: 76, Block: 82, Roles: []string{DutyBlock}},
		{Name: "接发原任", Serve: 62, Receive: 88, Set: 60, Hit: 64, Block: 58, Roles: []string{DutyReceive}},
		{Name: "首发5", Serve: 72, Receive: 70, Set: 64, Hit: 74, Block: 66, Roles: []string{DutyReceive}},
		{Name: "甲", Serve: 70, Receive: 85, Set: 84, Hit: 80, Block: 70, Roles: []string{DutyReceive, DutySet}},
		{Name: "乙", Serve: 66, Receive: 60, Set: 86, Hit: 70, Block: 72, Roles: []string{DutySet}},
		{Name: "丙", Serve: 65, Receive: 58, Set: 58, Hit: 74, Block: 78, Roles: []string{DutyBlock}},
		{Name: "丁", Serve: 60, Receive: 62, Set: 60, Hit: 70, Block: 76, Roles: []string{DutyBlock}},
	}
}

// InjuryDemoBundle 是交互式规划示例：请求停在伤退登记之前，
// Injuries 给出建议勾选的两名伤退队员（组织位 slot3 下标2、接发位 slot5 下标4）。
type InjuryDemoBundle struct {
	Title   string  `json:"title"`
	Hint    string  `json:"hint"`
	Request request `json:"request"`
	// Injuries 是建议在规划面板中勾选的伤退球员下标。
	Injuries []int `json:"injuries"`
}

// DemoInjuryPlan 返回“两个名额、接发位+组织位同时空出、甲兼两项、乙只顶组织”
// 的交互式规划回放。动作序列先完成一次普通换人（slot1 换上丙）并打完第 1 球，
// 因此本场已用 1 个名额、剩余恰为 2；此时轮转线为 [8,1,2,3,4,5]。
func DemoInjuryPlan() InjuryDemoBundle {
	req := request{
		Seed:    injuryDemoSeed,
		Target:  11,
		Players: injuryDemoPlayers(),
		Actions: []Action{
			{
				Receive: "balanced", Attack: "wing", Block: "read",
				Swap: &Swap{Slot: 1, Player: 8}, // 换上丙，扣 1 个名额（剩余 2）
			},
		},
	}
	return InjuryDemoBundle{
		Title:    "伤退补位规划示例 · 接发位与组织位同时空出（剩余 2 个名额）",
		Hint:     "已替你勾选组织位（slot 3 · 组织原任）与接发位（slot 5 · 接发原任）。先从组织位看：只应出现乙；选甲顶接发后再选乙；撤回后可重新从任一缺位开始。",
		Request:  req,
		Injuries: []int{2, 4},
	}
}

func demoInjuryPlanHTTP(w http.ResponseWriter, r *http.Request) {
	reply(w, http.StatusOK, DemoInjuryPlan())
}

// DemoInjuryReplay 返回完整的、可直接重算的伤退回放：
// 第 1 球前用丙完成普通换人；第 2 球刚换过发球权（主→客）后，
// 在死球时点登记下标 2、4 两人伤退，并整组确认乙补组织位（slot3）、
// 甲补接发位（slot5）；之后再打 3 球，用于核对审计记录。
func DemoInjuryReplay() request {
	return request{
		Seed:    injuryDemoSeed,
		Target:  15,
		Players: injuryDemoPlayers(),
		Actions: []Action{
			{Receive: "balanced", Attack: "wing", Block: "read", Swap: &Swap{Slot: 1, Player: 8}},
			{Receive: "deep", Attack: "quick", Block: "commit"},
			{
				Receive: "balanced", Attack: "wing", Block: "read",
				Injuries: []int{2, 4},
				Replacements: []Replacement{
					{Slot: 3, Player: 7}, // 乙只能顶组织 → 组织位
					{Slot: 5, Player: 6}, // 甲两项都能顶 → 接发位（唯一合法匹配）
				},
			},
			{Receive: "balanced", Attack: "wing", Block: "read"},
			{Receive: "short", Attack: "tip", Block: "spread"},
			{Receive: "deep", Attack: "quick", Block: "commit"},
		},
	}
}

func demoInjuryReplayHTTP(w http.ResponseWriter, r *http.Request) {
	reply(w, http.StatusOK, DemoInjuryReplay())
}
