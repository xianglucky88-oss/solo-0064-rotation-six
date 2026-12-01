package workbench

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func recTestExampleInput() RecoverInput {
	in := recoverDemo()
	return in
}

func TestRecoveryExampleThreeThreeAmbiguous(t *testing.T) {
	rep, err := AnalyzeRecovery(recTestExampleInput())
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if rep.Ready || rep.Status != recoverStatusAmbiguous {
		t.Fatalf("3:3 home-serving must stay ambiguous: %+v", rep)
	}
	if rep.RallyCount != 6 || rep.WorldCount != 10 {
		t.Fatalf("want 6 rallies / 10 sequences, got %d / %d", rep.RallyCount, rep.WorldCount)
	}
	got := map[[2]int]int64{}
	for _, p := range rep.Placements {
		got[[2]int{p.OffsetHome, p.OffsetAway}] = p.Worlds
	}
	want := map[[2]int]int64{{1, 1}: 3, {2, 2}: 6, {3, 3}: 1}
	if len(got) != len(want) {
		t.Fatalf("placements = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("placement %v count = %d, want %d (all=%v)", k, got[k], v, got)
		}
	}
	// 每组站位里双方轮位都必须是赛前顺序的循环移位。
	for _, p := range rep.Placements {
		if p.HomeLine != rotationLine(p.OffsetHome) || p.AwayLine != rotationLine(p.OffsetAway) {
			t.Fatalf("bad lines for %+v", p)
		}
		if p.Home[0].Name == "" || p.Away[0].Name == "" {
			t.Fatalf("placement spots missing names: %+v", p)
		}
	}
	if rep.Hint == nil || rep.Hint.Kind != recoverHintSighting || rep.Hint.Side != sideHome || rep.Hint.Slot != 1 {
		t.Fatalf("expected home slot-1 sighting hint, got %+v", rep.Hint)
	}
	if len(rep.Hint.Answers) != 3 {
		t.Fatalf("hint answers = %d, want 3", len(rep.Hint.Answers))
	}
	narrowing := 0
	for _, a := range rep.Hint.Answers {
		if a.Narrowing && a.Placements < len(rep.Placements) {
			narrowing++
		}
	}
	if narrowing == 0 {
		t.Fatal("hint must offer at least one answer that excludes placements")
	}
}

func TestRecoveryHintIsActionable(t *testing.T) {
	in := recTestExampleInput()
	rep, err := AnalyzeRecovery(in)
	if err != nil {
		t.Fatal(err)
	}
	// 采纳提示的每个“收窄型”答案后，站位组合必须减少或唯一。
	for _, ans := range rep.Hint.Answers {
		if !ans.Narrowing {
			continue
		}
		next := in
		next.Sightings = append([]SightingClue(nil), in.Sightings...)
		next.Sightings = append(next.Sightings, SightingClue{Side: rep.Hint.Side, Slot: rep.Hint.Slot, Player: ans.Player})
		after, err := AnalyzeRecovery(next)
		if err != nil {
			t.Fatalf("apply hint answer player=%d: %v", ans.Player, err)
		}
		if len(after.Placements) >= len(rep.Placements) {
			t.Fatalf("hint answer %d did not narrow: before %d after %d", ans.Player, len(rep.Placements), len(after.Placements))
		}
	}

	// 先补录一条“第 1 球主队得分”，仍不止一种站位；此时提示仍须存在且可收窄。
	in.RallyClues = []RallyClue{{Number: 1, Winner: sideHome}}
	rep2, err := AnalyzeRecovery(in)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Ready || rep2.Hint == nil {
		t.Fatalf("after rally clue should remain ambiguous with hint: ready=%v hint=%+v", rep2.Ready, rep2.Hint)
	}
	foundRallySuggestion := false
	for _, h := range rep2.Suggestions {
		if h.Kind == recoverHintRally {
			foundRallySuggestion = true
			for _, a := range h.Answers {
				if a.Narrowing && a.Placements < len(rep2.Placements) {
					break
				}
			}
		}
	}
	if !foundRallySuggestion {
		t.Fatal("suggestions should include a rally clue candidate")
	}
}

func TestRecoverySightingByIndexOrNameResolves(t *testing.T) {
	for _, clue := range []SightingClue{
		{Side: sideHome, Slot: 1, Player: 1}, // 偏移 1 → 1 号位是方蕾
		{Side: sideHome, Slot: 1, Name: "方蕾"},
	} {
		in := recTestExampleInput()
		in.Sightings = []SightingClue{clue}
		rep, err := AnalyzeRecovery(in)
		if err != nil {
			t.Fatalf("clue %+v: %v", clue, err)
		}
		if !rep.Ready || rep.Verified == nil {
			t.Fatalf("clue %+v should make both sides unique: %+v", clue, rep.Placements)
		}
		if rep.Verified.HomeLine != [6]int{1, 2, 3, 4, 5, 0} || rep.Verified.AwayLine != [6]int{1, 2, 3, 4, 5, 0} {
			t.Fatalf("unexpected verified lines: home=%v away=%v", rep.Verified.HomeLine, rep.Verified.AwayLine)
		}
		if rep.Verified.HomeSpots[0].Name != "方蕾" || rep.Verified.AwaySpots[0].Name != "丘" {
			t.Fatalf("verified names wrong: %+v / %+v", rep.Verified.HomeSpots[0], rep.Verified.AwaySpots[0])
		}
	}

	// 客队补认同样可以锁定：偏移 1 时 1 号位（发球位）是“丘”（下标 1）。
	in := recTestExampleInput()
	in.Sightings = []SightingClue{{Side: sideAway, Slot: 1, Name: "丘"}}
	rep, err := AnalyzeRecovery(in)
	if err != nil {
		t.Fatal(err)
	}
	// 本示例中双方偏移始终相同，锁定客队偏移 1 即同时锁定主队。
	if !rep.Ready || rep.Verified.AwayLine != [6]int{1, 2, 3, 4, 5, 0} || rep.Verified.AwaySpots[0].Name != "丘" {
		t.Fatalf("away sighting did not resolve correlation: ready=%v %+v", rep.Ready, rep.Placements)
	}
}

func TestRecoveryRallyCluesCrossResolve(t *testing.T) {
	in := recTestExampleInput()
	// 前两球都是主队得分，唯一相容序列是 H H A A A H → 双方各轮转一次。
	in.RallyClues = []RallyClue{
		{Number: 1, Winner: sideHome},
		{Number: 2, Winner: sideHome},
	}
	rep, err := AnalyzeRecovery(in)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Ready || rep.WorldCount != 1 {
		t.Fatalf("two rally clues should pin one sequence: ready=%v worlds=%d placements=%+v", rep.Ready, rep.WorldCount, rep.Placements)
	}
	if rep.Verified.HomeLine[0] != 1 || rep.Verified.AwayLine[0] != 1 {
		t.Fatalf("expected offset pair (1,1), got %v %v", rep.Verified.HomeLine, rep.Verified.AwayLine)
	}

	// 两类线索交叉使用：一条球线索 + 一条位线索。
	in2 := recTestExampleInput()
	in2.RallyClues = []RallyClue{{Number: 1, Winner: sideHome}}
	in2.Sightings = []SightingClue{{Side: sideHome, Slot: 1, Player: 2}} // 偏移 2
	rep2, err := AnalyzeRecovery(in2)
	if err != nil {
		t.Fatal(err)
	}
	if !rep2.Ready || rep2.Verified.HomeLine[0] != 2 {
		t.Fatalf("cross clues should resolve to offset 2: ready=%v placements=%+v", rep2.Ready, rep2.Placements)
	}
}

func TestRecoveryContradictions(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*RecoverInput)
		code string
	}{
		{"conflicting sightings", func(in *RecoverInput) {
			in.Sightings = []SightingClue{
				{Side: sideHome, Slot: 1, Player: 0},
				{Side: sideHome, Slot: 1, Player: 1},
			}
		}, recoverCodeContradiction},
		{"rally clues contradict score", func(in *RecoverInput) {
			in.RallyClues = []RallyClue{}
			for n := 1; n <= 6; n++ {
				in.RallyClues = append(in.RallyClues, RallyClue{Number: n, Winner: sideHome})
			}
		}, recoverCodeContradiction},
		{"duplicate rally conflict", func(in *RecoverInput) {
			in.RallyClues = []RallyClue{
				{Number: 1, Winner: sideHome},
				{Number: 1, Winner: sideAway},
			}
		}, recoverCodeContradiction},
		{"bench player sighted", func(in *RecoverInput) {
			in.Sightings = []SightingClue{{Side: sideHome, Slot: 1, Name: "陆木"}} // demo players[6] 替补
		}, recoverCodeContradiction},
		{"unknown name", func(in *RecoverInput) {
			in.Sightings = []SightingClue{{Side: sideAway, Slot: 1, Name: "不存在"}}
		}, recoverCodeContradiction},
		{"rally number out of range", func(in *RecoverInput) {
			in.RallyClues = []RallyClue{{Number: 7, Winner: sideHome}}
		}, recoverCodeInvalid},
		{"bad side", func(in *RecoverInput) {
			in.Server = "banana"
		}, recoverCodeInvalid},
		{"bad target", func(in *RecoverInput) {
			in.Target = 3
		}, recoverCodeInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := recTestExampleInput()
			tc.mut(&in)
			_, err := AnalyzeRecovery(in)
			if err == nil {
				t.Fatalf("expected error code %s", tc.code)
			}
			re, ok := err.(*RecoveryError)
			if !ok || re.Code != tc.code {
				t.Fatalf("error = %v, want *RecoveryError code %s", err, tc.code)
			}
		})
	}
}

func TestRecoveryUnreachableAndEnded(t *testing.T) {
	unreachable := []RecoverInput{
		{Target: 5, Home: 1, Away: 0, Server: sideAway, FirstServer: sideHome, Players: demo().Players},
		{Target: 5, Home: 0, Away: 1, Server: sideHome, FirstServer: sideHome, Players: demo().Players},
	}
	for _, in := range unreachable {
		_, err := AnalyzeRecovery(in)
		if !recTestIsCode(err, recoverCodeUnreachable) {
			t.Fatalf("score %d:%d server=%s: want unreachable, got %v", in.Home, in.Away, in.Server, err)
		}
	}

	ended := []RecoverInput{
		{Target: 5, Home: 5, Away: 3, Server: sideHome, FirstServer: sideHome, Players: demo().Players},
		{Target: 5, Home: 10, Away: 9, Server: sideAway, FirstServer: sideHome, Players: demo().Players},
		{Target: 11, Home: 11, Away: 9, Server: sideHome, FirstServer: sideHome, Players: demo().Players},
	}
	for _, in := range ended {
		_, err := AnalyzeRecovery(in)
		if !recTestIsCode(err, recoverCodeEnded) {
			t.Fatalf("score %d:%d: want ended, got %v", in.Home, in.Away, err)
		}
	}

	// 3:3 与 9:9 这类未达判胜的比分可以分析。
	for _, in := range []RecoverInput{
		{Target: 5, Home: 3, Away: 3, Server: sideHome, FirstServer: sideHome, Players: demo().Players},
		{Target: 5, Home: 9, Away: 9, Server: sideAway, FirstServer: sideHome, Players: demo().Players},
	} {
		if _, err := AnalyzeRecovery(in); err != nil {
			t.Fatalf("ongoing score should analyze: %+v: %v", in, err)
		}
	}
}

func recTestIsCode(err error, code string) bool {
	re, ok := err.(*RecoveryError)
	return ok && re.Code == code
}

func TestTakeoverRunSaveReopen(t *testing.T) {
	in := recTestExampleInput()
	in.Sightings = []SightingClue{{Side: sideHome, Slot: 1, Player: 1}}
	in.Seed = 4242
	in.Fatigue = []int{5, 10, 15, 20, 25, 30, 0, 0} // demo 名单 8 人

	req, rep, err := BuildTakeover(in)
	if err != nil {
		t.Fatalf("takeover: %v", err)
	}
	if !rep.Ready || req.Resume == nil {
		t.Fatalf("takeover report not ready: %+v", rep)
	}
	if req.Seed != 4242 || req.Target != 5 || len(req.Players) != 8 || len(req.Actions) != 0 {
		t.Fatalf("bad takeover request: %+v", req)
	}
	rs := req.Resume
	if rs.Home != 3 || rs.Away != 3 || rs.Server != sideHome || rs.RallyBase != 6 {
		t.Fatalf("bad resume facts: %+v", rs)
	}
	if rs.HomeLine != [6]int{1, 2, 3, 4, 5, 0} || rs.AwayLine != [6]int{1, 2, 3, 4, 5, 0} {
		t.Fatalf("bad resume lines: %v %v", rs.HomeLine, rs.AwayLine)
	}

	// 零动作重算：核实的比分、球权、轮位与体力直接生效。
	initial, err := run(*req)
	if err != nil {
		t.Fatalf("run resume: %v", err)
	}
	if initial.Home != 3 || initial.Away != 3 || initial.Server != "home" || initial.Winner != "" {
		t.Fatalf("resume initial state wrong: %+v", initial)
	}
	if len(initial.Lineup) != 6 || initial.Lineup[0].Name != "方蕾" || initial.Lineup[0].Fatigue != 10 {
		t.Fatalf("resume lineup/fatigue wrong: %+v", initial.Lineup[0])
	}

	drill := Action{Receive: "balanced", Attack: "wing", Block: "read"}
	req.Actions = append(req.Actions, drill)
	afterOne, err := run(*req)
	if err != nil {
		t.Fatalf("play one: %v", err)
	}
	if len(afterOne.Rallies) != 1 || afterOne.Rallies[0].Number != 7 {
		t.Fatalf("post-takeover rally should be numbered 7, got %+v", afterOne.Rallies)
	}
	if afterOne.Home+afterOne.Away != 7 {
		t.Fatalf("score total should be 7 after one ball: %d:%d", afterOne.Home, afterOne.Away)
	}

	// 保存（请求 JSON）→ 重开 → 重算，结果必须逐字节一致。
	saved := recTestReopenRequest(t, *req)
	reopened, err := run(saved)
	if err != nil {
		t.Fatalf("reopen run: %v", err)
	}
	recTestAssertResultEqual(t, afterOne, reopened)

	// 再打一球：直接继续与从存档重开后继续必须一致。
	req2 := *req
	req2.Actions = append(append([]Action(nil), req.Actions...), drill)
	saved2 := recTestReopenRequest(t, req2)
	direct, err := run(req2)
	if err != nil {
		t.Fatal(err)
	}
	fromArchive, err := run(saved2)
	if err != nil {
		t.Fatal(err)
	}
	recTestAssertResultEqual(t, direct, fromArchive)
	if len(direct.Rallies) != 2 || direct.Rallies[1].Number != 8 {
		t.Fatalf("second post-takeover rally numbering wrong: %+v", direct.Rallies)
	}

	// 接管后可以照常换人：把 1 号位方蕾换下、替补陆木（下标 6）换上。
	swapReq := *req
	swapReq.Actions = []Action{{Receive: "deep", Attack: "quick", Block: "commit", Swap: &Swap{Slot: 1, Player: 6}}}
	swapped, err := run(swapReq)
	if err != nil {
		t.Fatalf("swap after takeover: %v", err)
	}
	if swapped.Swaps != 1 || swapped.Lineup[0].Index != 6 || swapped.Lineup[0].Name != "陆木" {
		t.Fatalf("post-takeover swap failed: swaps=%d slot1=%+v", swapped.Swaps, swapped.Lineup[0])
	}
}

func TestResumeRejectsEndedAndBadLines(t *testing.T) {
	bad := request{Seed: 1, Target: 5, Players: demo().Players, Actions: []Action{},
		Resume: &Resume{Home: 5, Away: 3, Server: "home", HomeLine: [6]int{0, 1, 2, 3, 4, 5}, AwayLine: [6]int{0, 1, 2, 3, 4, 5}}}
	if _, err := run(bad); err == nil {
		t.Fatal("terminal resume must be rejected")
	}
	badLine := bad
	badLine.Resume = &Resume{Home: 3, Away: 3, Server: "home", HomeLine: [6]int{0, 1, 2, 3, 4, 6}, AwayLine: [6]int{0, 1, 2, 3, 4, 5}}
	if _, err := run(badLine); err == nil {
		t.Fatal("non-starting-six home line must be rejected")
	}
	badFatigue := bad
	badFatigue.Resume = &Resume{Home: 3, Away: 3, Server: "home", HomeLine: [6]int{0, 1, 2, 3, 4, 5}, AwayLine: [6]int{0, 1, 2, 3, 4, 5}, Fatigue: []int{1, 2}}
	if _, err := run(badFatigue); err == nil {
		t.Fatal("fatigue length mismatch must be rejected")
	}
}

func TestRecoveryHTTPWorkflow(t *testing.T) {
	h := Handler()

	// 示例分析。
	body, _ := json.Marshal(recoverDemo())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/recover", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("recover: %d %s", rec.Code, rec.Body.String())
	}
	var rep RecoverReport
	if err := json.NewDecoder(rec.Body).Decode(&rep); err != nil {
		t.Fatal(err)
	}
	if rep.Ready || len(rep.Placements) != 3 || rep.Hint == nil {
		t.Fatalf("bad example report: ready=%v placements=%d hint=%v", rep.Ready, len(rep.Placements), rep.Hint)
	}

	// 别名路由同样可用。
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/api/recovery", bytes.NewReader(body)))
	if rec2.Code != http.StatusOK {
		t.Fatalf("alias route: %d %s", rec2.Code, rec2.Body.String())
	}

	// 补认后唯一，再走接管接口，最后用 /api/run 打一球并验证存档复现。
	takeBody := map[string]any{
		"target": 5, "home": 3, "away": 3, "server": "home", "firstServer": "home",
		"players":   demo().Players,
		"seed":      99,
		"fatigue":   []int{0, 0, 0, 0, 0, 0, 0, 0},
		"sightings": []map[string]any{{"side": "home", "slot": 1, "player": 1}},
	}
	tb, _ := json.Marshal(takeBody)
	treq := httptest.NewRecorder()
	h.ServeHTTP(treq, httptest.NewRequest(http.MethodPost, "/api/takeover", bytes.NewReader(tb)))
	if treq.Code != http.StatusOK {
		t.Fatalf("takeover: %d %s", treq.Code, treq.Body.String())
	}
	var req request
	if err := json.NewDecoder(treq.Body).Decode(&req); err != nil {
		t.Fatal(err)
	}
	if req.Resume == nil || req.Seed != 99 {
		t.Fatalf("takeover response is not a resume request: %+v", req)
	}
	req.Actions = []Action{{Receive: "balanced", Attack: "wing", Block: "read"}}
	rb, _ := json.Marshal(req)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(rb)))
	if rr.Code != http.StatusOK {
		t.Fatalf("run after takeover: %d %s", rr.Code, rr.Body.String())
	}
	var out result
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Rallies) != 1 || out.Rallies[0].Number != 7 {
		t.Fatalf("HTTP continuation rally number wrong: %+v", out.Rallies)
	}
	saved := recTestReopenRequest(t, req)
	sb, _ := json.Marshal(saved)
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(sb)))
	if rr2.Code != http.StatusOK {
		t.Fatalf("reopen run: %d %s", rr2.Code, rr2.Body.String())
	}
	var out2 result
	if err := json.NewDecoder(rr2.Body).Decode(&out2); err != nil {
		t.Fatal(err)
	}
	recTestAssertResultEqual(t, out, out2)

	// 宽容别名 + 中文取值。
	aliasBody := `{"target":5,"homeScore":3,"awayScore":3,"currentServer":"主队","firstServer":"主队",
		"players":` + recTestMustJSON(t, demo().Players) + `,
		"spotClues":[{"team":"home","position":1,"playerIndex":1}]}`
	ar := httptest.NewRecorder()
	h.ServeHTTP(ar, httptest.NewRequest(http.MethodPost, "/api/recover", bytes.NewBufferString(aliasBody)))
	if ar.Code != http.StatusOK {
		t.Fatalf("alias decode: %d %s", ar.Code, ar.Body.String())
	}
	var arep RecoverReport
	if err := json.NewDecoder(ar.Body).Decode(&arep); err != nil {
		t.Fatal(err)
	}
	if !arep.Ready {
		t.Fatalf("alias clues should resolve: %+v", arep.Placements)
	}

	// 错误码映射。
	for _, tc := range []struct {
		body string
		code string
	}{
		{`{"target":5,"home":1,"away":0,"server":"away","firstServer":"home","players":` + recTestMustJSON(t, demo().Players) + `}`, "unreachable"},
		{`{"target":5,"home":5,"away":3,"server":"home","firstServer":"home","players":` + recTestMustJSON(t, demo().Players) + `}`, "ended"},
		{`{"target":5,"home":3,"away":3,"server":"home","firstServer":"home","players":` + recTestMustJSON(t, demo().Players) + `,"sightings":[{"side":"home","slot":1,"player":0},{"side":"home","slot":1,"player":1}]}`, "contradiction"},
	} {
		er := httptest.NewRecorder()
		h.ServeHTTP(er, httptest.NewRequest(http.MethodPost, "/api/recover", bytes.NewBufferString(tc.body)))
		if er.Code != http.StatusUnprocessableEntity {
			t.Fatalf("want 422 for %s, got %d body=%s", tc.code, er.Code, er.Body.String())
		}
		var payload map[string]string
		if err := json.NewDecoder(er.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload["code"] != tc.code {
			t.Fatalf("code = %q, want %q (body=%s)", payload["code"], tc.code, er.Body.String())
		}
	}

	// 示例包端点。
	demoRec := httptest.NewRecorder()
	h.ServeHTTP(demoRec, httptest.NewRequest(http.MethodGet, "/api/recover/demo", nil))
	if demoRec.Code != http.StatusOK || !bytes.Contains(demoRec.Body.Bytes(), []byte(`"target":5`)) {
		t.Fatalf("recover demo: %d %s", demoRec.Code, demoRec.Body.String())
	}
}

func recTestReopenRequest(t *testing.T, r request) request {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var back request
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	return back
}

func recTestAssertResultEqual(t *testing.T, want, got result) {
	t.Helper()
	a, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("results differ after save/reopen:\nwant %s\ngot  %s", a, b)
	}
}

func recTestMustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRecoveryUIAssetsEmbedded(t *testing.T) {
	h := Handler()
	get := func(path string) string {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: HTTP %d", path, rec.Code)
		}
		return rec.Body.String()
	}
	index := get("/")
	for _, marker := range []string{`id="recovery-panel"`, `id="goto-recovery"`, `纸质记分卡`} {
		if !bytes.Contains([]byte(index), []byte(marker)) {
			t.Fatalf("index.html missing marker %q", marker)
		}
	}
	recoverJS := get("/recover.js")
	for _, marker := range []string{"mountRecovery", "/api/recover", "/api/takeover", "rec-answer", "rec-seed"} {
		if !bytes.Contains([]byte(recoverJS), []byte(marker)) {
			t.Fatalf("recover.js missing marker %q", marker)
		}
	}
	appJS := get("/app.js")
	if !bytes.Contains([]byte(appJS), []byte("./recover.js")) || !bytes.Contains([]byte(appJS), []byte("mountRecovery(")) {
		t.Fatal("app.js must import and mount the recovery panel")
	}
}
