package workbench

// blockAdjustment 是拦网方案对特定攻路的战术修正，主客队共用同一套枚举语义：
// commit（盯快）对 quick 有大幅加成、对其他攻路反而松动；
// spread（扩边）对 wing 有加成；read 为基线阅读。
func blockAdjustment(tactic string, kind string) float64 {
	adjustment := .03
	if tactic == "commit" {
		adjustment = -.03
		if kind == "quick" {
			adjustment = .17
		}
	}
	if tactic == "spread" && kind == "wing" {
		adjustment = .11
	}
	return adjustment
}

// block 计算拦网方对 kind 攻路的拦网强度。home 表示拦网方是否为主队：
// 主队拦网使用 Action.Block（homeTactic）；客队拦网在 classic 模式下保持
// 原有固定基线（不套战术修正，保证旧回放逐球不变），在 scout 模式下使用
// 观察打法在本球发出前定下的 awayTactic。
func (m *match) block(homeTactic, awayTactic string, kind string, home bool) float64 {
	if !home {
		base := .12 + m.awayGrade(2, blockGrade)*.18
		if m.mode == awayModeScout {
			return base + blockAdjustment(awayTactic, kind)
		}
		return base
	}
	grade := (m.grade(1, blockGrade) + m.grade(2, blockGrade)) / 2
	return .08 + grade*.25 + blockAdjustment(homeTactic, kind)
}
