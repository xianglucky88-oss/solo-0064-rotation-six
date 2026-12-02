package workbench

import "fmt"

// demoTournamentTeams 返回题目示例的三支自定义队伍（各 7 人名单）。
func demoTournamentTeams() []tournamentTeamDoc {
	return []tournamentTeamDoc{
		{ID: "jia", Name: "甲", Players: []Player{
			{"赵岩", 78, 72, 60, 85, 70}, {"钱朗", 70, 78, 65, 72, 80}, {"孙柠", 65, 70, 88, 62, 75},
			{"李澈", 60, 68, 62, 78, 88}, {"周禾", 58, 85, 60, 58, 66}, {"吴穹", 74, 66, 72, 80, 64},
			{"郑一", 68, 74, 70, 70, 72},
		}},
		{ID: "yi", Name: "乙", Players: []Player{
			{"王筝", 72, 80, 66, 74, 78}, {"冯远", 80, 68, 74, 82, 60}, {"褚霜", 62, 72, 90, 64, 72},
			{"卫珩", 66, 64, 60, 70, 90}, {"蒋曼", 55, 88, 62, 56, 62}, {"沈舟", 76, 70, 68, 78, 66},
			{"韩笛", 70, 76, 72, 68, 74},
		}},
		{ID: "bing", Name: "丙", Players: []Player{
			{"杨朔", 64, 66, 70, 76, 72}, {"朱缨", 70, 74, 64, 80, 68}, {"尤燃", 60, 62, 85, 66, 78},
			{"许岚", 72, 70, 62, 74, 84}, {"何苗", 58, 82, 60, 60, 64}, {"吕戈", 78, 64, 68, 84, 70},
			{"施音", 66, 78, 72, 66, 76},
		}},
	}
}

func repeatAction(a Action, n int) []Action {
	out := make([]Action, n)
	for i := range out {
		out[i] = a
	}
	return out
}

// demoTournament 构造题目中的甲乙丙循环赛示例。
//
//	variant "lead-4-2"（默认）：甲 5:3 乙、乙 5:0 丙已完赛，
//	                         丙对甲进行到甲 2:4（丙 4:2 领先，共 6 球）。
//	variant "nine-nine"：      前两场相同，最后一场打到甲 9:9 丙
//	                         （共 18 球，下一分即 10:9 封顶）。
//
// 每场的种子与指令序列都由真实引擎搜索得到，重放必然还原上述比分，
// 因此页面切场回来时阵容与比分始终对得上。
func demoTournament(variant string) (tournamentDoc, error) {
	teams := demoTournamentTeams()
	fJiaYi := tournamentFixtureDoc{
		ID: "f-jia-yi", HomeID: "jia", AwayID: "yi", Seed: 106,
		Actions: repeatAction(Action{Receive: "short", Attack: "wing", Block: "spread"}, 8),
	}
	fYiBing := tournamentFixtureDoc{
		ID: "f-yi-bing", HomeID: "yi", AwayID: "bing", Seed: 305,
		Actions: repeatAction(Action{Receive: "deep", Attack: "tip", Block: "read"}, 5),
	}
	var fJiaBing tournamentFixtureDoc
	switch variant {
	case "", "lead-4-2":
		fJiaBing = tournamentFixtureDoc{
			ID: "f-jia-bing", HomeID: "jia", AwayID: "bing", Seed: 107,
			Actions: repeatAction(Action{Receive: "balanced", Attack: "tip", Block: "read"}, 6),
		}
	case "nine-nine":
		fJiaBing = tournamentFixtureDoc{
			ID: "f-jia-bing", HomeID: "jia", AwayID: "bing", Seed: 102,
			Actions: repeatAction(Action{Receive: "deep", Attack: "wing", Block: "commit"}, 18),
		}
	default:
		return tournamentDoc{}, fmt.Errorf("未知示例变体：%s", variant)
	}
	return tournamentDoc{Target: 5, Teams: teams, Fixtures: []tournamentFixtureDoc{fJiaYi, fYiBing, fJiaBing}}, nil
}
