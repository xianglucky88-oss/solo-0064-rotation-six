package workbench

import "strings"

// 赛前登记的可顶替职责（duty）。轮转的每个位置对应一种职责，
// 替补球员在名单中登记自己能顶的职责；伤退后缺位按所在轮换位的职责匹配。
const (
	DutyReceive = "receive" // 接发位（ court slot 5 / line 索引 4，接发主责）
	DutySet     = "set"     // 组织位（court slot 3 / line 索引 2，二传）
	DutyServe   = "serve"   // 发球位（court slot 1 / line 索引 0）
	DutyAttack  = "attack"  // 进攻位（court slot 2、4 等进攻/拦网轮转位）
	DutyBlock   = "block"   // 拦网位
)

// dutyLabels 把规范职责标识映射为界面与回放中使用的中文名。
var dutyLabels = map[string]string{
	DutyReceive: "接发位",
	DutySet:     "组织位",
	DutyServe:   "发球位",
	DutyAttack:  "进攻位",
	DutyBlock:   "拦网位",
}

// dutyAliases 接受测试与高级输入中可能出现的中英文写法，统一到规范标识。
var dutyAliases = map[string]string{
	"接发": DutyReceive, "接发位": DutyReceive, "接发球": DutyReceive, "一传": DutyReceive,
	"reception": DutyReceive, "receiving": DutyReceive, "receiver": DutyReceive, "receive": DutyReceive, "r": DutyReceive,
	"组织": DutySet, "组织位": DutySet, "二传": DutySet, "传球": DutySet, "setter": DutySet, "setting": DutySet, "set": DutySet, "s": DutySet,
	"发球": DutyServe, "发球位": DutyServe, "server": DutyServe, "serve": DutyServe,
	"进攻": DutyAttack, "进攻位": DutyAttack, "攻手": DutyAttack, "attacker": DutyAttack, "attack": DutyAttack, "hit": DutyAttack, "hitter": DutyAttack, "wing": DutyAttack, "a": DutyAttack,
	"拦网": DutyBlock, "拦网位": DutyBlock, "blocker": DutyBlock, "block": DutyBlock, "b": DutyBlock,
}

// normalizeDuty 把任意职责写法归一化；未知写法在去空格、小写后原样返回，
// 这样使用同一套自定义标识（例如 "R"/"S"）的输入仍能按字面匹配。
func normalizeDuty(duty string) string {
	d := strings.TrimSpace(duty)
	if d == "" {
		return ""
	}
	if canonical, ok := dutyAliases[strings.ToLower(d)]; ok {
		return canonical
	}
	if canonical, ok := dutyAliases[d]; ok {
		return canonical
	}
	return strings.ToLower(d)
}

func dutyLabel(duty string) string {
	if label, ok := dutyLabels[normalizeDuty(duty)]; ok {
		return label
	}
	return strings.TrimSpace(duty)
}

// dutiesMatch 判断候补登记的职责是否能覆盖缺位要求的职责。
// 先按归一化标识比较，再按原始写法兜底。
func dutiesMatch(required string, offered []string) bool {
	want := normalizeDuty(required)
	for _, raw := range offered {
		have := normalizeDuty(raw)
		if have != "" && have == want {
			return true
		}
		if strings.TrimSpace(raw) == strings.TrimSpace(required) && required != "" {
			return true
		}
	}
	return false
}

// dutyForSlot 返回 1 基 court slot（与 Swap.Slot、Spot.Slot 一致）对应的
// 轮转职责。模拟中组织技术取 line[2]（slot 3），接发主技术取 line[4]
// （slot 5），深/短接发还使用 line[5]（slot 6），发球取 line[0]（slot 1）。
func dutyForSlot(slot int) string {
	switch slot {
	case 1:
		return DutyServe
	case 2:
		return DutyAttack
	case 3:
		return DutySet
	case 4:
		return DutyAttack
	case 5, 6:
		return DutyReceive
	default:
		return ""
	}
}
