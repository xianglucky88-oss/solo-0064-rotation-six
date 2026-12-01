package workbench

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPWorkflow(t *testing.T) {
	handler := Handler()
	for _, path := range []string{"/", "/app.js", "/api/demo"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != 200 || response.Body.Len() == 0 {
			t.Fatalf("%s: HTTP %d", path, response.Code)
		}
	}
	sample, err := json.Marshal(demo())
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(sample)))
	if response.Code != 200 {
		t.Fatalf("run: HTTP %d %s", response.Code, response.Body)
	}
	var out result
	if err := json.NewDecoder(response.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Lineup) != 6 || len(out.Bench) != 2 || out.Server != "home" || out.State != "playing" {
		t.Fatalf("bad setup: %+v", out)
	}
	bad := httptest.NewRecorder()
	handler.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewBufferString(`{"unexpected":true}`)))
	if bad.Code != 400 {
		t.Fatalf("invalid input: HTTP %d", bad.Code)
	}
}

func defaultAction() Action {
	return Action{Receive: "balanced", Attack: "wing", Block: "read"}
}

// playUntilSetEnd 不断追加指令直到一局结束，返回带完整指令的请求。
func playUntilSetEnd(t *testing.T, input request) request {
	t.Helper()
	for i := 0; i < 40; i++ {
		out, err := run(input)
		if err != nil {
			t.Fatal(err)
		}
		if out.State == "intermission" || out.State == "finished" {
			return input
		}
		input.Actions = append(input.Actions, defaultAction())
	}
	t.Fatal("一局始终打不完")
	return input
}

func TestSetTargetsAndServingRotation(t *testing.T) {
	input := demo()
	input = playUntilSetEnd(t, input)
	out, err := run(input)
	if err != nil {
		t.Fatal(err)
	}
	if out.State != "intermission" || len(out.Sets) != 1 || out.Sets[0].Target != 9 {
		t.Fatalf("首局未按 9 分目标结束: %+v", out)
	}
	firstWinner := out.Sets[0].Winner
	if firstWinner == "home" && (out.HomeWins != 1 || out.AwayWins != 0) {
		t.Fatal("局分统计错误")
	}

	inter := draftIntermission(len(input.Players), [6]int{0, 1, 2, 3, 4, 5})
	inter.Confirmed = true
	input.Intermissions = append(input.Intermissions, inter)
	out, err = run(input)
	if err != nil {
		t.Fatal(err)
	}
	if out.State != "playing" || out.Home != 0 || out.Away != 0 || out.Swaps != 0 {
		t.Fatalf("第二局未重新计比分和换人名额: %+v", out)
	}
	if out.Server != "away" {
		t.Fatalf("第二局应由客队开球，实际 %s", out.Server)
	}

	input = playUntilSetEnd(t, input)
	out, _ = run(input)
	if out.State != "intermission" || len(out.Sets) != 2 {
		t.Fatalf("应进入决胜局前的局间: %+v", out)
	}
	// 一胜一负才会有决胜局；若连胜两局应已结束。
	if out.HomeWins == 2 || out.AwayWins == 2 {
		if out.State != "finished" {
			t.Fatal("已赢两局应立即结束整场")
		}
		return
	}
	decider := draftIntermission(len(input.Players), [6]int{0, 1, 2, 3, 4, 5})
	decider.Confirmed = true
	input.Intermissions = append(input.Intermissions, decider)
	out, err = run(input)
	if err != nil {
		t.Fatal(err)
	}
	if out.Server != "home" || out.State != "playing" {
		t.Fatalf("决胜局应由主队开球并立即开赛: %+v", out)
	}
	input = playUntilSetEnd(t, input)
	out, _ = run(input)
	if out.State != "finished" || len(out.Sets) != 3 || out.Sets[2].Target != 5 {
		t.Fatalf("决胜局未按 5 分目标收尾: %+v", out)
	}
	if out.HomeWins+out.AwayWins != 3 || max(out.HomeWins, out.AwayWins) != 2 {
		t.Fatal("三局两胜局分不对")
	}
	// 整场结束后多余指令必须报错。
	input.Actions = append(input.Actions, defaultAction())
	if _, err := run(input); err == nil {
		t.Fatal("结束后多余指令未被拒绝")
	}
}

func TestDeterministicReplayAcrossSets(t *testing.T) {
	input := demo()
	input = playUntilSetEnd(t, input)
	inter := draftIntermission(len(input.Players), [6]int{0, 1, 2, 3, 4, 5})
	inter.Confirmed = true
	input.Intermissions = append(input.Intermissions, inter)
	for {
		input = playUntilSetEnd(t, input)
		out, _ := run(input)
		if out.State == "finished" {
			break
		}
		next := draftIntermission(len(input.Players), [6]int{0, 1, 2, 3, 4, 5})
		next.Confirmed = true
		input.Intermissions = append(input.Intermissions, next)
	}
	first, err := run(input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := run(input)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if !bytes.Equal(a, b) {
		t.Fatal("相同输入重放结果不一致")
	}
	total := 0
	for _, s := range first.Sets {
		total += s.Home + s.Away
	}
	if total != len(first.Rallies) {
		t.Fatal("各局球数之和与回放记录不符")
	}
}

func TestReplayBeyondSixtyBalls(t *testing.T) {
	// 种子 11551 确定性地打满三局共 61 球（首局 14:13、次局 9:11、决胜局 8:6）。
	input := demo()
	input.Seed = 11551
	for {
		input = playUntilSetEnd(t, input)
		out, _ := run(input)
		if out.State == "finished" {
			if len(out.Rallies) <= 60 || len(out.Sets) != 3 {
				t.Fatalf("期望超过 60 球的三局整场，实际 %d 球", len(out.Rallies))
			}
			again, err := run(input)
			if err != nil {
				t.Fatal(err)
			}
			a, _ := json.Marshal(out)
			b, _ := json.Marshal(again)
			if !bytes.Equal(a, b) {
				t.Fatal("超过 60 球的整场无法复现")
			}
			break
		}
		next := draftIntermission(len(input.Players), [6]int{0, 1, 2, 3, 4, 5})
		next.Confirmed = true
		input.Intermissions = append(input.Intermissions, next)
	}

	// 旧版 60 球上限已取消：61 球请求本身不再因数量被拒。
	large := demo()
	for i := 0; i < 61; i++ {
		large.Actions = append(large.Actions, defaultAction())
	}
	if _, err := run(large); err != nil && strings.Contains(err.Error(), "回放最多") {
		t.Fatalf("61 球请求不应再撞 60 球上限: %v", err)
	}
}

func TestTherapySolverExample(t *testing.T) {
	// 复刻需求示例：甲、乙局末疲劳 12、13，目标不超过 8、5。
	players := demo().Players
	n := len(players)
	fatigue := make([]int, n)
	fatigue[0], fatigue[1] = 12, 13
	goals := make([]int, n)
	goals[0], goals[1] = 8, 5
	available := make([][]int, n)
	for i := range available {
		available[i] = []int{1, 2, 3, 4}
	}
	available[0] = []int{1, 2, 4} // 甲能用第 1、2、4 段
	available[1] = []int{1, 2}    // 乙只能用第 1、2 段

	// 乙首发、甲替补：乙前两段、甲第四段。
	lineup := [6]int{1, 2, 3, 4, 5, 6}
	in := Intermission{Lineup: lineup, Available: available, Goals: goals}
	view := planIntermission(fatigue, in, players)
	if !view.Feasible {
		t.Fatal("乙首发甲替补时原目标应可同时达标")
	}
	got := map[int][]int{}
	for _, th := range view.Therapy {
		got[th.Player] = append(got[th.Player], th.Segment)
	}
	if fmt.Sprint(got[1]) != "[1 2]" || fmt.Sprint(got[0]) != "[4]" {
		t.Fatalf("安排不符合示例: %v", got)
	}

	// 甲也首发：第四段要集合热身，甲只剩 1、2 段，原目标排不出。
	lineupStarter := [6]int{0, 1, 2, 3, 4, 5}
	in.Lineup = lineupStarter
	view = planIntermission(fatigue, in, players)
	if view.Feasible {
		t.Fatal("甲首发时原目标应排不出")
	}
	// 只允许放宽甲：最少放宽到 12，乙仍达到 5。
	relax := 0
	in.Relax = &relax
	view = planIntermission(fatigue, in, players)
	if view.Feasible || view.Relax == nil {
		t.Fatal("应返回放宽方案而不是原目标方案")
	}
	if view.Relax.RelaxedTo != 12 || view.Relax.Player != 0 {
		t.Fatalf("甲最少应放宽到 12，实际 %+v", view.Relax)
	}
	for _, row := range view.Rows {
		if row.Player == 1 && !row.Achieved {
			t.Fatal("放宽甲不能影响乙达到目标 5")
		}
	}
}

func TestUnconfirmedIntermissionChangesNothing(t *testing.T) {
	input := demo()
	input = playUntilSetEnd(t, input)
	before, _ := run(input)
	inter := draftIntermission(len(input.Players), [6]int{5, 4, 3, 2, 1, 0})
	input.Intermissions = append(input.Intermissions, inter)
	after, err := run(input)
	if err != nil {
		t.Fatal(err)
	}
	if after.State != "intermission" || after.Intermission == nil || after.Intermission.Confirmed {
		t.Fatal("未确认的局间应停在局间规划")
	}
	if !bytes.Equal(jsonFatigue(before), jsonFatigue(after)) {
		t.Fatal("确认前不应扣减疲劳")
	}
	if fmt.Sprint(after.Lineup) != fmt.Sprint(before.Lineup) {
		t.Fatal("确认前不应启用新首发")
	}
}

func TestConfirmedTherapyAppliesRecoveryAndLineup(t *testing.T) {
	input := demo()
	input = playUntilSetEnd(t, input)
	out, _ := run(input)
	endFatigue := map[string]int{}
	for _, spot := range append(out.Lineup, out.Bench...) {
		endFatigue[spot.Name] = spot.Fatigue
	}
	inter := draftIntermission(len(input.Players), [6]int{5, 4, 3, 2, 1, 0})
	// 给 0 号球员登记第一段理疗并确认。
	inter.Therapy = []Therapy{{Segment: 1, Player: 0}}
	inter.Goals[0] = max(0, endFatigue[input.Players[0].Name]-4)
	inter.Confirmed = true
	input.Intermissions = append(input.Intermissions, inter)
	next, err := run(input)
	if err != nil {
		t.Fatal(err)
	}
	if next.State != "playing" {
		t.Fatalf("确认后应开启下一局: %+v", next)
	}
	if next.Lineup[0].Index != 5 {
		t.Fatal("教练重排的六个首发位置未生效")
	}
	want := max(0, endFatigue[input.Players[0].Name]-4)
	if next.Lineup[playerIndex(next, 0)].Fatigue != want {
		t.Fatalf("理疗后疲劳应为 %d", want)
	}
}

func TestConfirmedPlanRejectsInvalidTherapy(t *testing.T) {
	input := demo()
	input = playUntilSetEnd(t, input)
	inter := draftIntermission(len(input.Players), [6]int{0, 1, 2, 3, 4, 5})
	inter.Therapy = []Therapy{{Segment: 4, Player: 0}} // 0 号首发，第四段要热身
	inter.Confirmed = true
	input.Intermissions = append(input.Intermissions, inter)
	if _, err := run(input); err == nil {
		t.Fatal("首发占用第四段理疗应被拒绝")
	}
}

func TestRelaxedGoalConfirm(t *testing.T) {
	input := demo()
	input = playUntilSetEnd(t, input)
	out, _ := run(input)
	fatigue := make([]int, len(input.Players))
	for _, spot := range append(out.Lineup, out.Bench...) {
		fatigue[spot.Index] = spot.Fatigue
	}
	if fatigue[0] < 8 {
		t.Skip("0 号局末疲劳不足 8，无法构造需两段理疗的场景")
	}
	n := len(input.Players)
	inter := draftIntermission(n, [6]int{0, 1, 2, 3, 4, 5})
	// 0 号只能来第 1 段，却要求恢复 8 点（需两段），原目标不可行。
	inter.Available[0] = []int{1}
	inter.Goals[0] = fatigue[0] - 8
	relax := 0
	inter.Relax = &relax
	view := planIntermission(fatigue, inter, input.Players)
	if view.Feasible || view.Relax == nil {
		t.Fatalf("应给出只放宽 0 号的方案: %+v", view)
	}
	// 不带放宽目标直接确认应被拒绝。
	inter.Therapy = view.Therapy
	inter.Confirmed = true
	bad := append([]Intermission(nil), inter)
	input.Intermissions = bad
	if _, err := run(input); err == nil {
		t.Fatal("按原始目标确认放宽方案应被拒绝")
	}
	// 带上放宽后的目标再确认，应开赛并只恢复 4 点。
	inter.Confirmed = false
	relaxedGoal := view.Relax.RelaxedGoal
	inter.RelaxedGoal = &relaxedGoal
	inter.Confirmed = true
	input.Intermissions = []Intermission{inter}
	next, err := run(input)
	if err != nil {
		t.Fatalf("带放宽目标的确认应被接受: %v", err)
	}
	if next.State != "playing" {
		t.Fatalf("确认后应开赛: %+v", next)
	}
	want := max(0, fatigue[0]-4)
	if got := next.Lineup[playerIndex(next, 0)].Fatigue; got != want {
		t.Fatalf("放宽球员恢复后疲劳应为 %d，实际 %d", want, got)
	}
}

func TestInfeasibleEvenAfterRelaxStaysAtIntermission(t *testing.T) {
	players := demo().Players
	n := len(players)
	fatigue := make([]int, n)
	fatigue[0], fatigue[1] = 40, 40
	goals := make([]int, n) // 全员目标 0
	available := make([][]int, n)
	for i := range available {
		available[i] = []int{1} // 所有人都只能来第 1 段
	}
	in := Intermission{Lineup: [6]int{0, 1, 2, 3, 4, 5}, Available: available, Goals: goals}
	view := planIntermission(fatigue, in, players)
	if view.Feasible {
		t.Fatal("两人都需十段理疗却只能来同一段，应不可行")
	}
	// 只放宽 0 号：1 号仍需十段，照样排不出，应留在局间。
	relax := 0
	in.Relax = &relax
	view = planIntermission(fatigue, in, players)
	if view.Relax != nil {
		t.Fatal("放宽一人后仍排不出，应留在局间，不应给出方案")
	}
}

func draftIntermission(n int, lineup [6]int) Intermission {
	available := make([][]int, n)
	goals := make([]int, n)
	for i := range available {
		available[i] = []int{1, 2, 3, 4}
		goals[i] = 40 // 默认不设恢复要求，无需理疗即可确认
	}
	return Intermission{
		Lineup:    lineup,
		Available: available,
		Goals:     goals,
		Therapy:   []Therapy{},
	}
}

func jsonFatigue(out result) []byte {
	values := map[int]int{}
	for _, spot := range append(append([]Spot{}, out.Lineup...), out.Bench...) {
		values[spot.Index] = spot.Fatigue
	}
	b, _ := json.Marshal(values)
	return b
}

func playerIndex(out result, index int) int {
	for i, spot := range out.Lineup {
		if spot.Index == index {
			return i
		}
	}
	return -1
}
