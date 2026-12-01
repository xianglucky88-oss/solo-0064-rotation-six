package workbench_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/rotation-six/internal/workbench"
)

// --- 题目中的甲乙组合：纯规划逻辑的逐字核对 ---

func taskSpecJiaYiCandidates() []workbench.Candidate {
	return []workbench.Candidate{
		{Index: 6, Name: "甲", Roles: []string{"receive", "set"}},
		{Index: 7, Name: "乙", Roles: []string{"set"}},
	}
}

func taskSpecJiaYiVacancies() []workbench.Vacancy {
	return []workbench.Vacancy{
		{Slot: 3, Duty: "set", Player: 2, Name: "组织原任"},
		{Slot: 5, Duty: "receive", Player: 4, Name: "接发原任"},
	}
}

func taskSpecOptionIndices(p workbench.Plan, slot int) []int {
	for _, v := range p.Vacancies {
		if v.Slot == slot {
			out := []int{}
			for _, c := range v.Options {
				out = append(out, c.Index)
			}
			return out
		}
	}
	return nil
}

func TestTaskSpecJiaYiFiltering(t *testing.T) {
	vs, cs := taskSpecJiaYiVacancies(), taskSpecJiaYiCandidates()

	// 初始无选择，从组织位（slot 3）看：只应给乙（7），甲必须留给接发位。
	p := workbench.PlanGroup(vs, cs, nil, 2)
	if !p.Feasible || p.Complete {
		t.Fatalf("initial plan should be feasible and incomplete: %+v", p)
	}
	if got := taskSpecOptionIndices(p, 3); len(got) != 1 || got[0] != 7 {
		t.Fatalf("组织位初始候选应为 [乙=7]， got %v", got)
	}
	if got := taskSpecOptionIndices(p, 5); len(got) != 1 || got[0] != 6 {
		t.Fatalf("接发位初始候选应为 [甲=6]， got %v", got)
	}

	// 先选甲顶接发（draft {5:6}），组织位仍应能选乙。
	p = workbench.PlanGroup(vs, cs, []workbench.Fill{{Slot: 5, Player: 6}}, 2)
	if !p.Extendable {
		t.Fatalf("draft 甲->接发 should be extendable: %s", p.Message)
	}
	if got := taskSpecOptionIndices(p, 3); len(got) != 1 || got[0] != 7 {
		t.Fatalf("甲顶接发后组织位应只给乙， got %v", got)
	}
	if got := taskSpecOptionIndices(p, 5); len(got) != 1 || got[0] != 6 {
		t.Fatalf("接发位下拉应保留当前选择甲， got %v", got)
	}

	// 再选乙顶组织，整组合法完成。
	p = workbench.PlanGroup(vs, cs, []workbench.Fill{
		{Slot: 5, Player: 6}, {Slot: 3, Player: 7},
	}, 2)
	if !p.Complete {
		t.Fatalf("甲接发+乙组织应完成: %+v", p)
	}

	// 撤回全部选择后，仍能从组织位开始，过滤结论不变。
	p = workbench.PlanGroup(vs, cs, []workbench.Fill{}, 2)
	if got := taskSpecOptionIndices(p, 3); len(got) != 1 || got[0] != 7 {
		t.Fatalf("撤回后组织位应重新只给乙， got %v", got)
	}

	// 直接从组织位选乙固定后，接发位应给出甲。
	p = workbench.PlanGroup(vs, cs, []workbench.Fill{{Slot: 3, Player: 7}}, 2)
	if got := taskSpecOptionIndices(p, 5); len(got) != 1 || got[0] != 6 {
		t.Fatalf("组织选乙后接发应给甲， got %v", got)
	}
}

func TestTaskSpecChineseDutyAliases(t *testing.T) {
	vs := []workbench.Vacancy{{Slot: 3, Duty: "组织位"}, {Slot: 5, Duty: "接发位"}}
	cs := []workbench.Candidate{
		{Index: 6, Name: "甲", Roles: []string{"接发位", "组织位"}},
		{Index: 7, Name: "乙", Roles: []string{"组织"}},
	}
	p := workbench.PlanGroup(vs, cs, nil, 2)
	if got := taskSpecOptionIndices(p, 3); len(got) != 1 || got[0] != 7 {
		t.Fatalf("中文职责别名下组织位应只给乙， got %v", got)
	}
	if got := taskSpecOptionIndices(p, 5); len(got) != 1 || got[0] != 6 {
		t.Fatalf("中文职责别名下接发位应只给甲， got %v", got)
	}
}

func TestTaskSpecShortagePlanning(t *testing.T) {
	vs := taskSpecJiaYiVacancies()

	// 两名候补都只能顶组织：接发位无人可顶 -> coverage，所有列表为空。
	bothSet := []workbench.Candidate{
		{Index: 6, Name: "甲", Roles: []string{"set"}},
		{Index: 7, Name: "乙", Roles: []string{"set"}},
	}
	p := workbench.PlanGroup(vs, bothSet, nil, 2)
	if p.Feasible || p.Reason != workbench.PlanReasonCoverage {
		t.Fatalf("both-set should be coverage failure: %+v", p)
	}
	for _, slot := range []int{3, 5} {
		if got := taskSpecOptionIndices(p, slot); len(got) != 0 {
			t.Fatalf("coverage 失败时 slot %d 候选应为空， got %v", slot, got)
		}
	}

	// 只剩一个名额（两个缺位）-> quota，任何选择都不合法、列表为空。
	p = workbench.PlanGroup(vs, taskSpecJiaYiCandidates(), []workbench.Fill{
		{Slot: 3, Player: 7}, {Slot: 5, Player: 6},
	}, 1)
	if p.Feasible || p.Reason != workbench.PlanReasonQuota || p.Complete {
		t.Fatalf("quota=1 should fail and never complete: %+v", p)
	}
	for _, slot := range []int{3, 5} {
		if got := taskSpecOptionIndices(p, slot); len(got) != 0 {
			t.Fatalf("quota 不足时 slot %d 候选应为空， got %v", slot, got)
		}
	}
}

// --- HTTP 端到端：同一回放中刚换发球权后伤退的审计核对 ---

type taskSpecRally struct {
	Number int    `json:"number"`
	Home   int    `json:"home"`
	Away   int    `json:"away"`
	Server string `json:"server"`
	Lineup []int  `json:"lineup"`
}
type taskSpecInjured struct {
	Player int    `json:"player"`
	Name   string `json:"name"`
	Slot   int    `json:"slot"`
	Duty   string `json:"duty"`
}
type taskSpecFill struct {
	Slot          int    `json:"slot"`
	Duty          string `json:"duty"`
	InjuredPlayer int    `json:"injuredPlayer"`
	InjuredName   string `json:"injuredName"`
	Player        int    `json:"player"`
	Name          string `json:"name"`
}
type taskSpecEpisode struct {
	ID           int               `json:"id"`
	AfterRally   int               `json:"afterRally"`
	AtRally      int               `json:"atRally"`
	Home         int               `json:"home"`
	Away         int               `json:"away"`
	Server       string            `json:"server"`
	Status       string            `json:"status"`
	Reason       string            `json:"reason"`
	EndedAtRally int               `json:"endedAtRally"`
	Injured      []taskSpecInjured `json:"injured"`
	Fills        []taskSpecFill    `json:"fills"`
}
type taskSpecResult struct {
	Home           int               `json:"home"`
	Away           int               `json:"away"`
	Server         string            `json:"server"`
	Winner         string            `json:"winner"`
	Swaps          int               `json:"swaps"`
	EndReason      string            `json:"endReason"`
	RemainingSwaps int               `json:"remainingSwaps"`
	Rallies        []taskSpecRally   `json:"rallies"`
	Episodes       []taskSpecEpisode `json:"episodes"`
	Retired        []taskSpecInjured `json:"retired"`
	Lineup         []struct {
		Slot  int    `json:"slot"`
		Index int    `json:"index"`
		Name  string `json:"name"`
	} `json:"lineup"`
}

func taskSpecServeJSON(t *testing.T, h http.Handler, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	var decoded map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &decoded)
	return rec.Code, decoded
}

func taskSpecPostRecorder(t *testing.T, h http.Handler, path string, raw string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader([]byte(raw)))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: HTTP %d body=%s", path, rec.Code, rec.Body.String())
	}
	return rec
}

func taskSpecPost(t *testing.T, h http.Handler, path string, raw string) (int, taskSpecResult) {
	t.Helper()
	rec := taskSpecPostRecorder(t, h, path, raw)
	var out taskSpecResult
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return rec.Code, out
}

func taskSpecGetJSON(t *testing.T, h http.Handler, path string) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: HTTP %d", path, rec.Code)
	}
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestTaskSpecReplayAuditServeChange(t *testing.T) {
	h := workbench.Handler()
	bundle := taskSpecGetJSON(t, h, "/api/demo/injury-replay")
	raw, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	first := taskSpecPostRecorder(t, h, "/api/run", string(raw))
	var out taskSpecResult
	if err := json.Unmarshal(first.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}

	if len(out.Rallies) != 6 {
		t.Fatalf("应保留 6 个已打回合， got %d", len(out.Rallies))
	}
	// 第 2 球开始时主队发球，第 2 球客队得分换发球权；伤退死球时发球方已是客队，
	// 第 3 球（伤退补齐后）记录的发球方也是客队。
	if out.Rallies[1].Server != "home" || out.Episodes[0].Server != "away" || out.Rallies[2].Server != "away" {
		t.Fatalf("发球权切换时序不符: r2=%s episode=%s r3=%s",
			out.Rallies[1].Server, out.Episodes[0].Server, out.Rallies[2].Server)
	}
	if len(out.Episodes) != 1 {
		t.Fatalf("应有 1 条伤退记录， got %d", len(out.Episodes))
	}
	ep := out.Episodes[0]
	if ep.Status != "resolved" || ep.AfterRally != 2 || ep.Home != 1 || ep.Away != 1 || ep.EndedAtRally != 3 {
		t.Fatalf("事件时点/比分/状态错误: %+v", ep)
	}
	if len(ep.Injured) != 2 {
		t.Fatalf("应登记两人伤退")
	}
	bySlot := map[int]taskSpecInjured{}
	for _, inj := range ep.Injured {
		bySlot[inj.Slot] = inj
	}
	if bySlot[3].Player != 2 || bySlot[3].Duty != "set" || bySlot[5].Player != 4 || bySlot[5].Duty != "receive" {
		t.Fatalf("缺位解析错误: %+v", ep.Injured)
	}
	fillBySlot := map[int]taskSpecFill{}
	for _, f := range ep.Fills {
		fillBySlot[f.Slot] = f
	}
	if f := fillBySlot[3]; f.Player != 7 || f.Name != "乙" || f.InjuredPlayer != 2 {
		t.Fatalf("组织位应由乙补（替换组织原任）: %+v", f)
	}
	if f := fillBySlot[5]; f.Player != 6 || f.Name != "甲" || f.InjuredPlayer != 4 {
		t.Fatalf("接发位应由甲补（替换接发原任）: %+v", f)
	}
	// 第 3 球实际阵容：slot3(index2)=乙7，slot5(index4)=甲6。
	if got := out.Rallies[2].Lineup; !taskSpecEqualInts(got, []int{8, 1, 7, 3, 6, 5}) {
		t.Fatalf("第 3 球阵容错误: %v", got)
	}
	// 核对退场球员后来有没有上场：伤退之后的每一球阵容都不得包含 2 或 4。
	for i := 2; i < len(out.Rallies); i++ {
		for _, p := range out.Rallies[i].Lineup {
			if p == 2 || p == 4 {
				t.Fatalf("退场球员 %d 在第 %d 球再次上场: %v", p, out.Rallies[i].Number, out.Rallies[i].Lineup)
			}
		}
	}
	retired := map[int]bool{}
	for _, r := range out.Retired {
		retired[r.Player] = true
	}
	if !retired[2] || !retired[4] {
		t.Fatalf("retired 名单缺少伤退球员: %+v", out.Retired)
	}
	if out.Swaps != 3 || out.RemainingSwaps != 0 {
		t.Fatalf("应累计 3 次换人（1 早 + 2 补位），剩余 0， got swaps=%d remaining=%d", out.Swaps, out.RemainingSwaps)
	}

	// 确定性：同一回放重算结果字节一致。
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(raw))
	h.ServeHTTP(rec2, req2)
	if !bytes.Equal(first.Body.Bytes(), rec2.Body.Bytes()) {
		t.Fatal("同一回放两次结果不一致")
	}
}

func TestTaskSpecForfeitPreservesState(t *testing.T) {
	h := workbench.Handler()

	// 场景一：两名候补都只能顶组织 -> 缺员判负，保留已打各球与比分。
	bundle := taskSpecGetJSON(t, h, "/api/demo/injury-plan")
	req1 := bundle["request"].(map[string]any)
	req1["actions"] = []any{
		map[string]any{"receive": "balanced", "attack": "wing", "block": "read"},
		map[string]any{"injuries": []any{float64(2), float64(4)}},
	}
	players := req1["players"].([]any)
	for _, p := range players {
		pm := p.(map[string]any)
		if pm["name"] == "甲" {
			pm["roles"] = []any{"set"}
		}
	}
	raw, _ := json.Marshal(req1)
	_, out := taskSpecPost(t, h, "/api/run", string(raw))
	if out.Winner != "away" || out.EndReason != "shortage" {
		t.Fatalf("coverage 失败应判客队胜: winner=%q reason=%q", out.Winner, out.EndReason)
	}
	if len(out.Rallies) != 1 {
		t.Fatalf("只应保留伤退前已打的 1 球， got %d", len(out.Rallies))
	}
	if out.Home != out.Rallies[0].Home || out.Away != out.Rallies[0].Away {
		t.Fatalf("比分应停在当时: result=%d:%d rally=%d:%d", out.Home, out.Away, out.Rallies[0].Home, out.Rallies[0].Away)
	}
	ep := out.Episodes[0]
	if ep.Status != "forfeit" || ep.Reason != "coverage" || len(ep.Fills) != 0 {
		t.Fatalf("判负记录错误: %+v", ep)
	}
	// 不先换上一人：最终阵容与初始六人一致。
	gotLine := []int{}
	for _, s := range out.Lineup {
		gotLine = append(gotLine, s.Index)
	}
	if !taskSpecEqualInts(gotLine, []int{0, 1, 2, 3, 4, 5}) {
		t.Fatalf("判负时不应发生任何换人，阵容: %v", gotLine)
	}

	// 场景二：只剩一个名额（先前已用 2 次换人），两个缺位 -> 名额判负。
	bundle2 := taskSpecGetJSON(t, h, "/api/demo/injury-plan")
	req2 := bundle2["request"].(map[string]any)
	req2["actions"] = []any{
		map[string]any{"receive": "balanced", "attack": "wing", "block": "read",
			"swap": map[string]any{"slot": 1, "player": 6}},
		map[string]any{"receive": "balanced", "attack": "wing", "block": "read",
			"swap": map[string]any{"slot": 2, "player": 7}},
		map[string]any{"injuries": []any{float64(2), float64(4)}},
	}
	raw2, _ := json.Marshal(req2)
	_, out2 := taskSpecPost(t, h, "/api/run", string(raw2))
	if out2.Winner != "away" || out2.EndReason != "shortage" {
		t.Fatalf("名额不足应判客队胜: %+v", out2)
	}
	if out2.Swaps != 2 || len(out2.Rallies) != 2 {
		t.Fatalf("应保留前两次换人对应的 2 球， swaps=%d rallies=%d", out2.Swaps, len(out2.Rallies))
	}
	ep2 := out2.Episodes[0]
	if ep2.Status != "forfeit" || ep2.Reason != "quota" || len(ep2.Fills) != 0 {
		t.Fatalf("名额判负记录错误: %+v", ep2)
	}
}

func TestTaskSpecPlanEndpointContract(t *testing.T) {
	h := workbench.Handler()
	bundle := taskSpecGetJSON(t, h, "/api/demo/injury-plan")

	planBody := map[string]any{}
	for k, v := range bundle {
		if k == "request" {
			// 展开 request 字段到顶层
			req := v.(map[string]any)
			for rk, rv := range req {
				planBody[rk] = rv
			}
		} else if k == "injuries" {
			planBody["injuries"] = v
		}
	}
	code, resp := taskSpecServeJSON(t, h, http.MethodPost, "/api/plan", planBody)
	if code != http.StatusOK {
		t.Fatalf("plan HTTP %d: %v", code, resp)
	}
	vacs := resp["vacancies"].([]any)
	bySlot := map[float64][]any{}
	for _, v := range vacs {
		vm := v.(map[string]any)
		slot := vm["slot"].(float64)
		opts := vm["options"].([]any)
		indices := []any{}
		for _, o := range opts {
			indices = append(indices, o.(map[string]any)["index"])
		}
		bySlot[slot] = indices
	}
	if !taskSpecEqualAny(bySlot[3], []any{float64(7)}) {
		t.Fatalf("plan API 组织位应只给乙: %v", bySlot[3])
	}
	if !taskSpecEqualAny(bySlot[5], []any{float64(6)}) {
		t.Fatalf("plan API 接发位应只给甲: %v", bySlot[5])
	}
	if resp["remaining"].(float64) != 2 || resp["feasible"].(bool) != true {
		t.Fatalf("plan 状态错误: remaining=%v feasible=%v", resp["remaining"], resp["feasible"])
	}

	// 草稿选择甲顶接发后查询。
	planBody["draft"] = map[string]any{"5": 6}
	code, resp = taskSpecServeJSON(t, h, http.MethodPost, "/api/plan", planBody)
	if code != 200 {
		t.Fatalf("draft plan HTTP %d", code)
	}
	for _, v := range resp["vacancies"].([]any) {
		vm := v.(map[string]any)
		if vm["slot"].(float64) == 3 {
			opts := vm["options"].([]any)
			if len(opts) != 1 || opts[0].(map[string]any)["index"].(float64) != 7 {
				t.Fatalf("草稿后组织位候选错误: %v", opts)
			}
		}
	}

	// 未知字段仍应被严格拒绝（保持既有输入校验约定）。
	bad := map[string]any{"seed": 1, "target": 11, "players": bundle["request"].(map[string]any)["players"],
		"actions": []any{}, "unexpected": true}
	code, _ = taskSpecServeJSON(t, h, http.MethodPost, "/api/plan", bad)
	if code != http.StatusBadRequest {
		t.Fatalf("未知字段应 400， got %d", code)
	}
}

func TestTaskSpecRetiredPlayerCannotReturn(t *testing.T) {
	h := workbench.Handler()
	bundle := taskSpecGetJSON(t, h, "/api/demo/injury-plan")
	req := bundle["request"].(map[string]any)
	// 先用丙完成一次普通换人（swaps=1，第 1 球后 line=[8,1,2,3,4,5]）；
	// 再登记接发原任（下标 4，slot5）单人伤退，由甲（下标 6）整组补上
	// （swaps=2，还剩 1 个名额）；随后试图用普通换人把已退场的 4 换回。
	req["actions"] = []any{
		map[string]any{"receive": "balanced", "attack": "wing", "block": "read",
			"swap": map[string]any{"slot": 1, "player": 8}},
		map[string]any{"receive": "balanced", "attack": "wing", "block": "read",
			"injuries":     []any{float64(4)},
			"replacements": []any{map[string]any{"slot": 5, "player": 6}}},
		map[string]any{"receive": "balanced", "attack": "wing", "block": "read",
			"swap": map[string]any{"slot": 2, "player": 4}},
	}
	raw, _ := json.Marshal(req)
	rec := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(raw))
	reqHTTP.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, reqHTTP)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("换回伤退球员应 422， got %d body=%s", rec.Code, rec.Body.String())
	}
	var errBody map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &errBody)
	if !bytes.Contains([]byte(errBody["error"]), []byte("伤退")) {
		t.Fatalf("错误信息应说明伤退球员不能上场: %q", errBody["error"])
	}

	// 对照：同样的序列若第三步换上的是在场外的丁（下标 9），应成功完赛重算。
	req["actions"].([]any)[2] = map[string]any{
		"receive": "balanced", "attack": "wing", "block": "read",
		"swap": map[string]any{"slot": 2, "player": 9},
	}
	rawOK, _ := json.Marshal(req)
	_, out := taskSpecPost(t, h, "/api/run", string(rawOK))
	if len(out.Rallies) != 3 {
		t.Fatalf("合法序列应打出 3 球， got %d", len(out.Rallies))
	}
	for i := 1; i < len(out.Rallies); i++ {
		for _, p := range out.Rallies[i].Lineup {
			if p == 4 {
				t.Fatalf("伤退球员 4 在第 %d 球重新登场: %v", out.Rallies[i].Number, out.Rallies[i].Lineup)
			}
		}
	}
}

func taskSpecEqualInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func taskSpecEqualAny(a, b []any) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
