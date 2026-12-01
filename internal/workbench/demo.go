package workbench

func demo() request {
	return request{Seed: 3821, Target: 11, Players: []Player{
		{Name: "程越", Serve: 83, Receive: 57, Set: 56, Hit: 72, Block: 75, Roles: []string{DutyServe, DutyAttack}},
		{Name: "方蕾", Serve: 74, Receive: 65, Set: 53, Hit: 88, Block: 70, Roles: []string{DutyAttack, DutyBlock}},
		{Name: "徐然", Serve: 63, Receive: 65, Set: 90, Hit: 75, Block: 79, Roles: []string{DutySet}},
		{Name: "鹿宁", Serve: 61, Receive: 70, Set: 62, Hit: 78, Block: 85, Roles: []string{DutyBlock, DutyAttack}},
		{Name: "檀墨", Serve: 59, Receive: 89, Set: 62, Hit: 62, Block: 53, Roles: []string{DutyReceive}},
		{Name: "尹舟", Serve: 74, Receive: 72, Set: 67, Hit: 76, Block: 64, Roles: []string{DutyReceive, DutyBlock}},
		{Name: "陆木", Serve: 70, Receive: 93, Set: 55, Hit: 54, Block: 48, Roles: []string{DutyReceive}},
		{Name: "元锦", Serve: 78, Receive: 62, Set: 57, Hit: 91, Block: 80, Roles: []string{DutyAttack, DutyBlock}},
	}, Actions: []Action{}}
}
