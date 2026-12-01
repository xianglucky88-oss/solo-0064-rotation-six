package workbench

type Player struct {
	Name    string `json:"name"`
	Serve   int    `json:"serve"`
	Receive int    `json:"receive"`
	Set     int    `json:"set"`
	Hit     int    `json:"hit"`
	Block   int    `json:"block"`

	// Roles 是赛前登记的可顶替职责（如 ["receive","set"]，也接受中文
	// “接发位/组织位”等写法）。仅用于伤退后的补位匹配。
	Roles []string `json:"roles,omitempty"`

	// 以下为输入兼容别名，归一化时合并进 Roles，不出现在规范输出语义中。
	Duties        []string `json:"duties,omitempty"`
	PositionRoles []string `json:"positions,omitempty"`
	CanCover      []string `json:"canCover,omitempty"`
}

func (p Player) valid() bool {
	for _, v := range []int{p.Serve, p.Receive, p.Set, p.Hit, p.Block} {
		if v < 1 || v > 99 {
			return false
		}
	}
	return p.Name != ""
}

// registeredRoles 返回该球员赛前登记的职责（已合并别名、去空）。
func (p Player) registeredRoles() []string {
	roles := make([]string, 0, len(p.Roles)+len(p.Duties)+len(p.PositionRoles)+len(p.CanCover))
	seen := map[string]bool{}
	add := func(list []string) {
		for _, role := range list {
			role = normalizeDuty(role)
			if role == "" || seen[role] {
				continue
			}
			seen[role] = true
			roles = append(roles, role)
		}
	}
	add(p.Roles)
	add(p.Duties)
	add(p.PositionRoles)
	add(p.CanCover)
	return roles
}
