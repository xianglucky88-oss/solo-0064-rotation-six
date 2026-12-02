package workbench

import "encoding/json"

// cloneContestInput 通过 JSON 往返深拷贝情景，使 normalize 填充默认值时
// 不会改动调用方（或 HTTP 解码对象之外）的原球路与比赛状态。
func cloneContestInput(in ContestInput) ContestInput {
	data, err := json.Marshal(in)
	if err != nil {
		// 所有字段均为可 JSON 序列化的基础类型与指针，理论上不会失败。
		panic(err)
	}
	var out ContestInput
	if err := json.Unmarshal(data, &out); err != nil {
		panic(err)
	}
	return out
}
