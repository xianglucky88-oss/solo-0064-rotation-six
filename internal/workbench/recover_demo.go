package workbench

// recoverDemo 给出题目中的标准核对场景：目标 5 分、主队先发、
// 打到 3:3 仍由主队发球。仅凭这些事实，双方轮位仍有三组可能。
func recoverDemo() RecoverInput {
	return RecoverInput{
		Target:      5,
		Home:        3,
		Away:        3,
		Server:      sideHome,
		FirstServer: sideHome,
		Players:     demo().Players,
		Sightings:   []SightingClue{},
		RallyClues:  []RallyClue{},
	}
}

// takeoverDemoSeed 是示例接管时建议的新种子（仅用于一键演示）。
const takeoverDemoSeed int64 = 20261201
