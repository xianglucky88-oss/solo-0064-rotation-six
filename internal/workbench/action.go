package workbench

import (
	"encoding/json"
	"fmt"
	"sort"
)

type Action struct {
	Receive string `json:"receive"`
	Attack  string `json:"attack"`
	Block   string `json:"block"`
	Swap    *Swap  `json:"swap,omitempty"`

	// Injuries 是死球时一次登记的伤退球员下标（对应 request.Players），
	// 可以是一人或多人；退出的球员此后永久不能再上场。
	Injuries []int `json:"injuries,omitempty"`

	// Replacements 是整组确认后的补位方案：每条把 Player 放进 Slot 缺位，
	// 整组原子生效并按人数扣减本场换人名额。
	Replacements []Replacement `json:"replacements,omitempty"`

	// Forfeit 表示教练确认无法凑齐六人、按缺员判对方获胜；
	// 规划发现职责/名额不可行时引擎也会自动走到同一结局。
	Forfeit bool `json:"forfeit,omitempty"`

	// 以下为输入兼容别名，归一化时合并到规范字段。
	Withdrawals   []int         `json:"withdrawals,omitempty"`
	InjuredIDs    []int         `json:"injured,omitempty"`
	RetiredIDs    []int         `json:"retired,omitempty"`
	InjuryIDs     []int         `json:"injury,omitempty"`
	Swaps         []Swap        `json:"swaps,omitempty"`
	Substitutions []Swap        `json:"substitutions,omitempty"`
	Group         []Replacement `json:"group,omitempty"`
	Fills         []Replacement `json:"fills,omitempty"`
	Concede       bool          `json:"concede,omitempty"`
	ShortHanded   bool          `json:"shortHanded,omitempty"`
	Abandon       bool          `json:"abandon,omitempty"`
}

// Replacement 描述一条补位：slot 为被填补的 1 基位置，player 为候补下标。
type Replacement struct {
	Slot   int    `json:"slot"`
	Player int    `json:"player"`
	Duty   string `json:"duty,omitempty"`
	Name   string `json:"name,omitempty"`

	playerProvided bool
}

// UnmarshalJSON 兼容 slot/position/pos 与 player/index/sub/playerIndex
// 以及按姓名指定候补的写法。
func (r *Replacement) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	readInt := func(keys ...string) int {
		for _, key := range keys {
			if v, ok := raw[key]; ok {
				var n int
				if err := json.Unmarshal(v, &n); err == nil {
					return n
				}
			}
		}
		return 0
	}
	readString := func(keys ...string) string {
		for _, key := range keys {
			if v, ok := raw[key]; ok {
				var s string
				if err := json.Unmarshal(v, &s); err == nil {
					return s
				}
			}
		}
		return ""
	}
	r.Slot = readInt("slot", "position", "pos", "slotIndex")
	r.Player = readInt("player", "index", "sub", "playerIndex", "player_index")
	r.playerProvided = false
	for _, key := range []string{"player", "index", "sub", "playerIndex", "player_index"} {
		if _, ok := raw[key]; ok {
			r.playerProvided = true
			break
		}
	}
	r.Duty = readString("duty", "role", "positionDuty")
	r.Name = readString("name", "playerName", "player_name")
	return nil
}

// PlayerIndex 返回补位对应的候补下标；仅给姓名时返回 -1，由调用方按名单解析。
func (r Replacement) PlayerIndex() (int, bool) {
	if r.playerProvided || r.Player != 0 {
		return r.Player, true
	}
	if r.Name != "" {
		return -1, false
	}
	return r.Player, true
}

func (a Action) valid() error {
	if a.Receive != "balanced" && a.Receive != "deep" && a.Receive != "short" {
		return fmt.Errorf("接发方案无效")
	}
	if a.Attack != "quick" && a.Attack != "wing" && a.Attack != "tip" {
		return fmt.Errorf("进攻方案无效")
	}
	if a.Block != "read" && a.Block != "commit" && a.Block != "spread" {
		return fmt.Errorf("拦网方案无效")
	}
	return nil
}

// hasInjuryBatch 表示该指令在死球时点包含伤退登记（可能附带整组补位或判负）。
func (a Action) hasInjuryBatch() bool {
	return len(a.Injuries) > 0 || a.Forfeit
}

// normalize 把各种别名写法合并到规范字段，并稳定补位顺序。
func (a *Action) normalize() {
	a.Injuries = mergeUniqueInts(a.Injuries, a.Withdrawals, a.InjuredIDs, a.RetiredIDs, a.InjuryIDs)
	fills := make([]Replacement, 0, len(a.Replacements)+len(a.Group)+len(a.Fills)+len(a.Swaps)+len(a.Substitutions))
	fills = append(fills, a.Replacements...)
	fills = append(fills, a.Group...)
	fills = append(fills, a.Fills...)
	for _, s := range a.Swaps {
		fills = append(fills, Replacement{Slot: s.Slot, Player: s.Player})
	}
	for _, s := range a.Substitutions {
		fills = append(fills, Replacement{Slot: s.Slot, Player: s.Player})
	}
	a.Replacements = dedupeReplacements(fills)
	if a.Concede || a.ShortHanded || a.Abandon {
		a.Forfeit = true
	}
}

func mergeUniqueInts(lists ...[]int) []int {
	seen := map[int]bool{}
	out := []int{}
	for _, list := range lists {
		for _, v := range list {
			if v < 0 || seen[v] {
				continue
			}
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Ints(out)
	return out
}

func dedupeReplacements(in []Replacement) []Replacement {
	seenSlot := map[int]bool{}
	out := make([]Replacement, 0, len(in))
	for _, r := range in {
		if r.Slot <= 0 || seenSlot[r.Slot] {
			continue
		}
		seenSlot[r.Slot] = true
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slot < out[j].Slot })
	return out
}

// normalizeRequest 合并请求中所有指令的兼容别名。
func (r *request) normalize() {
	for i := range r.Actions {
		r.Actions[i].normalize()
	}
}
