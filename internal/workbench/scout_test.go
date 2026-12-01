package workbench

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func scoutTestMatch(mode string) *match {
	return newMatch(request{Seed: 1, Target: 11, Players: demo().Players, Opponent: mode})
}

func scoutAddRally(m *match, number int, server, attack, reason, winner string) {
	m.rallies = append(m.rallies, Rally{
		Number: number, Home: number, Away: 0, Server: server, Pass: 0.5,
		Attack: attack, Reason: reason, Winner: winner,
	})
}

func scoutFindRally(rs []Rally, number int) (Rally, bool) {
	for _, r := range rs {
		if r.Number == number {
			return r, true
		}
	}
	return Rally{}, false
}

// 三次主队实际快攻都打穿客队：证据必须来自真正打出的快攻，
// 且当前 2 号位是合格拦网人时，下一球的拦防必须真正选择 commit（盯快）。
func TestScoutBlockFocusFromThreeActualQuicks(t *testing.T) {
	m := scoutTestMatch(awayModeScout)
	m.awayLine[2] = 3 // visitors[3]=望，拦网 78 -> 0.78，合格快拦人
	for i := 1; i <= 3; i++ {
		scoutAddRally(m, i, "away", "quick", rallyReasonAttack, "home")
	}

	tr := m.blockScoutTrace(4)
	if tr.Role != scoutRoleBlock || tr.DecidedBall != 4 {
		t.Fatalf("bad trace header: %+v", tr)
	}
	if tr.ObservedFocus != "quick" || tr.Focus != "quick" || tr.Tactic != "commit" || !tr.Ready {
		t.Fatalf("three actual quick breaks must set ready commit-quick, got %+v", tr)
	}
	if !reflect.DeepEqual(tr.BasedOn, []int{1, 2, 3}) {
		t.Fatalf("BasedOn must name the three prior actual balls, got %v", tr.BasedOn)
	}
	q := tr.Evidence["quick"]
	if q.Played != 3 || q.Scored != 3 || q.Stopped != 0 || q.Window != 3 {
		t.Fatalf("quick tally wrong: %+v", q)
	}

	// 盯快必须实打实抬高对快攻的拦网强度，并相对放松边攻，给边攻让出机会。
	readQuick := m.block("read", "read", "quick", false)
	commitQuick := m.block("read", "commit", "quick", false)
	if commitQuick <= readQuick {
		t.Fatalf("commit must raise quick block: read=%.4f commit=%.4f", readQuick, commitQuick)
	}
	if d := commitQuick - readQuick; scoutAbsFloat(d-0.14) > 1e-9 {
		t.Fatalf("commit-quick adjustment delta = %.3f, want 0.14", d)
	}
	if m.block("read", "commit", "wing", false) >= m.block("read", "read", "wing", false) {
		t.Fatal("commit-quick commitment must loosen wing coverage")
	}
	if m.block("read", "spread", "wing", false) <= m.block("read", "read", "wing", false) {
		t.Fatal("spread must raise wing block")
	}
	// 可比快攻的得分机会被压低，而可比边攻在盯快下的机会相对上升。
	set := 0.6
	quickEdgeRead := m.attackChance("quick", set, true) - m.block("read", "read", "quick", false)
	quickEdgeCommit := m.attackChance("quick", set, true) - m.block("read", "commit", "quick", false)
	if quickEdgeCommit >= quickEdgeRead {
		t.Fatalf("quick scoring edge must shrink under commit: %.3f -> %.3f", quickEdgeRead, quickEdgeCommit)
	}
	wingEdgeRead := m.attackChance("wing", set, true) - m.block("read", "read", "wing", false)
	wingEdgeCommit := m.attackChance("wing", set, true) - m.block("read", "commit", "wing", false)
	if wingEdgeCommit <= wingEdgeRead {
		t.Fatalf("wing edge must grow while focusing quick: %.3f -> %.3f", wingEdgeRead, wingEdgeCommit)
	}
}

// 对照段：回合记录里带着快攻指令，但发球直接得分、快攻根本没打出，
// 绝不能据此盯快。
func TestScoutIgnoresQuickInstructionsOnAces(t *testing.T) {
	m := scoutTestMatch(awayModeScout)
	m.awayLine[2] = 3
	for i := 1; i <= 3; i++ {
		// 客队发球直接得分：Rally.Attack 仍记着本球主队 action 的 quick 指令。
		scoutAddRally(m, i, "away", "quick", rallyReasonAce, "away")
	}
	tr := m.blockScoutTrace(4)
	if tr.ObservedFocus != "" || tr.Focus != "" || tr.Tactic != "read" || !tr.Ready {
		t.Fatalf("ace-only quick instructions must not trigger quick focus: %+v", tr)
	}
	if len(tr.BasedOn) != 0 {
		t.Fatalf("ace balls must not be cited as evidence: %v", tr.BasedOn)
	}
	if q := tr.Evidence["quick"]; q.Played != 0 {
		t.Fatalf("ace-recorded quick must not count as played, got %+v", q)
	}

	// 同一段里若另有真正打出的三次快攻，证据只认那三次。
	for i := 4; i <= 6; i++ {
		scoutAddRally(m, i, "away", "quick", rallyReasonAttack, "home")
	}
	tr2 := m.blockScoutTrace(7)
	if tr2.Tactic != "commit" || tr2.Focus != "quick" || !tr2.Ready {
		t.Fatalf("real quick attacks after aces must still trigger commit: %+v", tr2)
	}
	if !reflect.DeepEqual(tr2.BasedOn, []int{4, 5, 6}) {
		t.Fatalf("window must cite only real balls 4-6, got %v", tr2.BasedOn)
	}
	if q := tr2.Evidence["quick"]; q.Played != 3 || q.Scored != 3 {
		t.Fatalf("evidence must exclude ace instructions: %+v", q)
	}
}

// 主队后来连续改打边路：窗口被边路填满后重点必须切换到扩边。
func TestScoutRefocusesToWingAfterSwitch(t *testing.T) {
	m := scoutTestMatch(awayModeScout)
	m.awayLine[1] = 1 // 丘 拦网 70
	m.awayLine[2] = 3 // 望 拦网 78；边拦均值 0.74 合格
	for i := 1; i <= 3; i++ {
		scoutAddRally(m, i, "away", "quick", rallyReasonAttack, "home")
	}
	for i := 4; i <= 6; i++ {
		scoutAddRally(m, i, "away", "wing", rallyReasonAttack, "home")
	}
	tr := m.blockScoutTrace(7)
	if tr.ObservedFocus != "wing" || tr.Focus != "wing" || tr.Tactic != "spread" || !tr.Ready {
		t.Fatalf("pattern switch to wing must re-focus spread: %+v", tr)
	}
	if !reflect.DeepEqual(tr.BasedOn, []int{3, 4, 5, 6}) {
		t.Fatalf("window should be last four actual balls [3..6], got %v", tr.BasedOn)
	}
	if tr.Evidence["wing"].Window != 3 || tr.Evidence["quick"].Window != 1 {
		t.Fatalf("window tallies wrong: wing=%+v quick=%+v", tr.Evidence["wing"], tr.Evidence["quick"])
	}
}

// 轮转后 2 号位换成拦网能力不足的球员：不能硬盯快，必须重新选择（回阅读）。
func TestScoutReSelectsWhenNoSuitableBlocker(t *testing.T) {
	m := scoutTestMatch(awayModeScout)
	m.awayLine[2] = 4 // visitors[4]=青，拦网 46 < 70
	for i := 1; i <= 3; i++ {
		scoutAddRally(m, i, "away", "quick", rallyReasonAttack, "home")
	}
	tr := m.blockScoutTrace(4)
	if tr.ObservedFocus != "quick" {
		t.Fatalf("observed threat should remain quick: %+v", tr)
	}
	if tr.Ready || tr.Tactic != "read" || tr.Focus != "" {
		t.Fatalf("unsuitable blocker must force re-selection to read, got %+v", tr)
	}
	if tr.Note == "" {
		t.Fatal("trace should explain the personnel-driven re-selection")
	}

	// 边界：能力恰好 70 的拦网人视为合格，应当真正盯快。
	m2 := scoutTestMatch(awayModeScout)
	m2.awayLine[2] = 1 // visitors[1]=丘，拦网 70
	for i := 1; i <= 3; i++ {
		scoutAddRally(m2, i, "away", "quick", rallyReasonAttack, "home")
	}
	tr2 := m2.blockScoutTrace(4)
	if !tr2.Ready || tr2.Tactic != "commit" || tr2.Focus != "quick" {
		t.Fatalf("grade 0.70 should count as suitable: %+v", tr2)
	}
}

// 客队自己接发时，屡次被主队拦住的攻路要被避开。
func TestScoutAttackAvoidsRepeatedlyBlockedPath(t *testing.T) {
	m := scoutTestMatch(awayModeScout)
	for i := 1; i <= 3; i++ {
		// 主队发球，客队快攻被主队拦防终结。
		scoutAddRally(m, i, "home", "quick", rallyReasonBlock, "home")
	}
	tr := m.attackScoutTrace(4)
	if tr.Role != scoutRoleAttack || tr.Avoid != "quick" {
		t.Fatalf("quick blocked three times must be avoided: %+v", tr)
	}
	if tr.Choice == "quick" || tr.Choice == "" {
		t.Fatalf("attack choice must leave quick, got %q", tr.Choice)
	}
	if q := tr.Evidence["quick"]; q.Played != 3 || q.Stopped != 3 || q.Scored != 0 {
		t.Fatalf("away quick tally wrong: %+v", q)
	}

	// 只被拦一次不算“屡次”，不避开。
	m2 := scoutTestMatch(awayModeScout)
	scoutAddRally(m2, 1, "home", "quick", rallyReasonBlock, "home")
	tr2 := m2.attackScoutTrace(2)
	if tr2.Avoid != "" {
		t.Fatalf("one blocked ball is not repeated enough: %+v", tr2)
	}
	if tr2.Choice == "" {
		t.Fatal("should still choose an attack path")
	}
}

// 决策只能用本球之前的已完成回合：逐球校验 trace 引用的球号都更小，
// 且同一历史下本球 Action 的进攻选择不改变本球的 scout 决策。
func TestScoutDecisionHasNoLookahead(t *testing.T) {
	players := demo().Players
	drive := func(attackAtN func(prev result, ball int) string) (request, result) {
		req := request{Seed: 20261201, Target: 11, Players: players, Opponent: awayModeScout}
		var out result
		for ball := 1; ball <= 60; ball++ {
			atk := "wing"
			if ball > 1 && len(out.Rallies) > 0 {
				atk = attackAtN(out, ball)
			}
			req.Actions = append(req.Actions, Action{Receive: "balanced", Attack: atk, Block: "read"})
			var err error
			out, err = run(req)
			if err != nil {
				t.Fatalf("ball %d run: %v", ball, err)
			}
			if out.Winner != "" {
				break
			}
		}
		return req, out
	}

	req, out := drive(func(prev result, ball int) string {
		if prev.Server == "away" {
			return "quick" // 下一球客队发球、主队接发，故意反复打快
		}
		return "wing"
	})
	if out.Opponent != awayModeScout {
		t.Fatalf("result must echo scout mode, got %q", out.Opponent)
	}
	seenBlockCommit := false
	for i, r := range out.Rallies {
		if r.Scout == nil {
			t.Fatalf("ball %d missing scout trace", r.Number)
		}
		if r.Scout.DecidedBall != r.Number {
			t.Fatalf("ball %d trace decidedBall=%d", r.Number, r.Scout.DecidedBall)
		}
		for _, n := range r.Scout.BasedOn {
			if n >= r.Number {
				t.Fatalf("ball %d decision cites future/current ball %d", r.Number, n)
			}
		}
		// trace 证据必须与 r 之前的实际回合统计一致。
		if r.Scout.Role == scoutRoleBlock {
			seenBlockCommit = seenBlockCommit || r.Scout.Tactic == "commit"
			want := map[string]PathTally{}
			for _, prior := range out.Rallies[:i] {
				if prior.Server != "away" || prior.Reason == rallyReasonAce {
					continue
				}
				tt := want[prior.Attack]
				tt.Played++
				if prior.Winner != prior.Server {
					tt.Scored++
				} else {
					tt.Stopped++
				}
				want[prior.Attack] = tt
			}
			for kind, got := range r.Scout.Evidence {
				want := want[kind]
				for _, n := range r.Scout.BasedOn {
					if prior, ok := scoutFindRally(out.Rallies, n); ok && prior.Attack == kind {
						want.Window++
					}
				}
				if want != got {
					t.Fatalf("ball %d evidence %s = %+v, want %+v", r.Number, kind, got, want)
				}
			}
		}
	}
	if !seenBlockCommit {
		t.Fatal("scripted quick pattern should eventually produce a commit-quick decision")
	}

	// 同一前缀下，把第 4 球主队指令从 quick 改成 tip，第 4 球的拦防决策必须不变。
	o1, err := run(request{Seed: req.Seed, Target: req.Target, Players: players, Opponent: awayModeScout, Actions: req.Actions[:4]})
	if err != nil {
		t.Fatal(err)
	}
	alt := request{Seed: req.Seed, Target: req.Target, Players: players, Opponent: awayModeScout, Actions: append([]Action(nil), req.Actions[:4]...)}
	alt.Actions[3].Attack = "tip"
	o2, err := run(alt)
	if err != nil {
		t.Fatal(err)
	}
	if len(o1.Rallies) != 4 || len(o2.Rallies) != 4 {
		t.Fatalf("want 4 rallies each, got %d/%d", len(o1.Rallies), len(o2.Rallies))
	}
	a, _ := json.Marshal(o1.Rallies[3].Scout)
	b, _ := json.Marshal(o2.Rallies[3].Scout)
	if !bytes.Equal(a, b) {
		t.Fatalf("current-ball attack instruction changed the pre-serve scout decision:\n%s\n%s", a, b)
	}
}

// 新打法的回放必须逐球复现：重复运行、JSON 下载再载入（marshal/unmarshal 请求）
// 以及在存档上继续打一球，结果都要一致。
func TestScoutReplayRoundTrip(t *testing.T) {
	players := demo().Players
	req := request{Seed: 77123, Target: 11, Players: players, Opponent: "scout", Actions: []Action{
		{Receive: "balanced", Attack: "quick", Block: "read"},
		{Receive: "deep", Attack: "wing", Block: "commit"},
		{Receive: "balanced", Attack: "quick", Block: "spread"},
		{Receive: "short", Attack: "tip", Block: "read"},
		{Receive: "balanced", Attack: "wing", Block: "commit"},
		{Receive: "deep", Attack: "quick", Block: "read"},
	}}
	first, err := run(req)
	if err != nil {
		t.Fatal(err)
	}
	second, err := run(req)
	if err != nil {
		t.Fatal(err)
	}
	fa, _ := json.Marshal(first)
	sa, _ := json.Marshal(second)
	if !bytes.Equal(fa, sa) {
		t.Fatal("scout run is not deterministic")
	}

	saved, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	var reopened request
	if err := json.Unmarshal(saved, &reopened); err != nil {
		t.Fatal(err)
	}
	if reopened.Opponent != "scout" {
		t.Fatalf("reopen lost strategy: %+v", reopened)
	}
	fromArchive, err := run(reopened)
	if err != nil {
		t.Fatal(err)
	}
	ra, _ := json.Marshal(fromArchive)
	if !bytes.Equal(fa, ra) {
		t.Fatal("reopened scout replay diverged from original")
	}

	// 在下载的回放指令后追加一球：直接续算与“重新载入存档后续算”必须相同。
	next := Action{Receive: "balanced", Attack: "wing", Block: "read"}
	direct, err := run(request{Seed: req.Seed, Target: req.Target, Players: players, Opponent: "scout", Actions: append(append([]Action(nil), req.Actions...), next)})
	if err != nil {
		t.Fatal(err)
	}
	archiveReq := reopened
	archiveReq.Actions = append(archiveReq.Actions, next)
	viaArchive, err := run(archiveReq)
	if err != nil {
		t.Fatal(err)
	}
	da, _ := json.Marshal(direct)
	va, _ := json.Marshal(viaArchive)
	if !bytes.Equal(da, va) {
		t.Fatal("continue-from-archive diverged from direct continuation")
	}
	if direct.Winner == "" && len(direct.Rallies) != len(req.Actions)+1 {
		t.Fatalf("expected 7 rallies, got %d", len(direct.Rallies))
	}
}

// 不带打法字段的旧请求必须走 classic：没有 scout 轨迹，结果回显 classic。
func TestClassicModeRemainsLegacy(t *testing.T) {
	req := demo()
	req.Target = 5
	for i := 0; i < 12; i++ {
		out, err := run(req)
		if err != nil {
			t.Fatal(err)
		}
		if out.Winner != "" {
			if out.Opponent != "classic" {
				t.Fatalf("default mode must be classic, got %q", out.Opponent)
			}
			for _, r := range out.Rallies {
				if r.Scout != nil {
					t.Fatalf("classic rally %d must not carry scout trace", r.Number)
				}
			}
			return
		}
		req.Actions = append(req.Actions, Action{Receive: "balanced", Attack: "wing", Block: "read"})
	}
	t.Fatal("match did not finish")
}

func TestScoutHTTPEndpointAndInvalidMode(t *testing.T) {
	handler := Handler()
	req := request{Seed: 42, Target: 5, Players: demo().Players, Opponent: "scout", Actions: []Action{
		{Receive: "balanced", Attack: "quick", Block: "read"},
	}}
	body, _ := json.Marshal(req)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("scout run HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var out result
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Opponent != "scout" || len(out.Rallies) != 1 || out.Rallies[0].Scout == nil {
		t.Fatalf("scout HTTP response wrong: %+v", out)
	}

	bad := httptest.NewRecorder()
	badBody, _ := json.Marshal(request{Seed: 1, Target: 5, Players: demo().Players, Opponent: "bogus"})
	handler.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(badBody)))
	if bad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid opponent must be 422, got %d %s", bad.Code, bad.Body.String())
	}

	// 兼容别名 mode=scout 也应激活新打法；未知顶层字段仍按严格 JSON 拒绝。
	alias := httptest.NewRecorder()
	aliasBody := []byte(`{"seed":7,"target":5,"mode":"观察适应","players":` + scoutMustPlayers() + `,"actions":[{"receive":"balanced","attack":"wing","block":"read"}]}`)
	handler.ServeHTTP(alias, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(aliasBody)))
	if alias.Code != http.StatusOK {
		t.Fatalf("mode alias run HTTP %d: %s", alias.Code, alias.Body.String())
	}
	unknown := httptest.NewRecorder()
	handler.ServeHTTP(unknown, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewBufferString(`{"unexpected":true}`)))
	if unknown.Code != http.StatusBadRequest {
		t.Fatalf("unknown field must stay 400, got %d", unknown.Code)
	}
}

func scoutMustPlayers() string {
	b, err := json.Marshal(demo().Players)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func scoutAbsFloat(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
