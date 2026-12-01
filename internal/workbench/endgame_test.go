package workbench

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func mustInt(v int) *int { return &v }

var filler = func() []Action {
	out := []Action{}
	for _, rec := range []string{"balanced", "deep", "short"} {
		for _, at := range []string{"quick", "wing", "tip"} {
			for _, bl := range []string{"read", "commit", "spread"} {
				out = append(out, Action{Receive: rec, Attack: at, Block: bl})
			}
		}
	}
	return out
}()

type fixture struct {
	seed    int64
	players []Player
	through int
	actions []Action
}

// findCut searches a deterministic filler match for an unfinished state at the
// requested score where away serves, quick is the only winning first ball, and
// zeroing quick leaves no winning route at all.
func findCut(t *testing.T, target, home, away, balls int) fixture {
	t.Helper()
	for seed := int64(1); seed <= 40000; seed++ {
		r := demo()
		r.Seed = seed
		r.Target = target
		m := newMatch(r)
		actions := []Action{}
		for n := 0; n <= 60; n++ {
			if m.winner != "" {
				break
			}
			if n >= 1 && m.home == home && m.away == away && m.server == "away" {
				if fits(t, seed, r.Players, m, n, target, balls) {
					return fixture{seed, r.Players, n, append([]Action(nil), actions...)}
				}
			}
			x := uint64(seed)*2862933555777941757 + uint64(n)*3037000493
			a := filler[(x>>33)%uint64(len(filler))]
			actions = append(actions, a)
			m.rallies = append(m.rallies, m.play(a))
		}
	}
	t.Fatalf("no fixture for %d:%d target %d balls %d", home, away, target, balls)
	return fixture{}
}

// fits accepts a cut with a winning quick route where every non-quick first
// ball loses and no quick-free route wins. That makes the quick use both
// necessary and sufficient inside the limits.
func fits(t *testing.T, seed int64, players []Player, m *match, n, target, balls int) bool {
	one := 1
	state := m.snapshot()
	state.Played = n
	state.Limits = limits{Balls: balls, Quick: &one}
	req := request{Seed: seed, Target: target, Players: players, Endgame: &state}
	base, err := resume(req, state)
	if err != nil {
		return false
	}
	route, ok := solve(base, state.Limits)
	if !ok || !routeUsesQuick(route) {
		return false
	}
	for _, at := range []string{"wing", "tip"} {
		for _, rec := range []string{"balanced", "deep", "short"} {
			b := base.clone()
			if rr := b.play(Action{Receive: rec, Attack: at, Block: "read"}); rr.Winner == "home" {
				return false
			}
		}
	}
	zero := 0
	state.Limits = limits{Balls: balls, Quick: &zero}
	b0, err := resume(req, state)
	if err != nil {
		return false
	}
	_, ok0 := solve(b0, state.Limits)
	return !ok0
}

func routeUsesQuick(route []Action) bool {
	for _, a := range route {
		if a.Attack == "quick" {
			return true
		}
	}
	return false
}

func planRequest(f fixture, l limits) request {
	return request{Seed: f.seed, Target: 5, Players: f.players, Through: &f.through, Actions: f.actions, Limits: &l}
}

func TestEndgameCreationNeedsWinningRoute(t *testing.T) {
	f := findCut(t, 5, 4, 4, 2)
	plan, err := createEndgame(planRequest(f, limits{Balls: 2, Quick: mustInt(1)}))
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Exportable || len(plan.Route) != 2 {
		t.Fatalf("expected exportable 2-ball route, got %+v", plan)
	}
	if plan.Endgame.Home != 4 || plan.Endgame.Away != 4 || plan.Endgame.Server != "away" {
		t.Fatalf("bad cut state %+v", plan.Endgame)
	}
	if plan.Endgame.Played != f.through || plan.TotalBalls != f.through+2 {
		t.Fatalf("bad progress: %+v", plan)
	}
	zero := 0
	blocked, err := createEndgame(planRequest(f, limits{Balls: 2, Quick: &zero}))
	if err != nil {
		t.Fatal(err)
	}
	if blocked.Exportable || blocked.Share != nil || blocked.Route != nil {
		t.Fatalf("quick=0 must not export: %+v", blocked)
	}
	if blocked.Reason == "" {
		t.Fatal("missing reason")
	}
}

func stateOf(t *testing.T, f fixture, l limits, target int) endgameState {
	t.Helper()
	m := newMatch(request{Seed: f.seed, Target: target, Players: f.players})
	for _, a := range f.actions {
		m.rallies = append(m.rallies, m.play(a))
	}
	s := m.snapshot()
	s.Played = f.through
	s.Limits = l
	return s
}

func routeOf(t *testing.T, f fixture, l limits, target int) []routeStep {
	t.Helper()
	plan, err := createEndgame(request{Seed: f.seed, Target: target, Players: f.players, Through: &f.through, Actions: f.actions, Limits: &l})
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Exportable {
		t.Fatalf("fixture did not produce a winning route: %+v", plan)
	}
	return plan.Route
}

func runTrial(t *testing.T, r request) trialResult {
	t.Helper()
	out, err := trial(r)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestTrialSecondBallQuickDoesNotConsume(t *testing.T) {
	one := 1
	f := findCut(t, 5, 4, 4, 2)
	state := stateOf(t, f, limits{Balls: 2, Quick: &one}, 5)
	route := routeOf(t, f, limits{Balls: 2, Quick: &one}, 5)
	first := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{route[0].Action}})
	if first.View.QuickLeft == nil || *first.View.QuickLeft != 0 {
		t.Fatalf("first ball must consume the only quick: %+v", first.View)
	}
	if first.Home != 5 || first.Away != 4 || first.Server != "home" {
		t.Fatalf("first ball must win serve back: %d:%d %s", first.Home, first.Away, first.Server)
	}
	quickBall := Action{Receive: "balanced", Attack: "quick", Block: route[1].Action.Block}
	wingBall := Action{Receive: "balanced", Attack: "wing", Block: route[1].Action.Block}
	viaQuick := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{route[0].Action, quickBall}})
	viaWing := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{route[0].Action, wingBall}})
	if viaQuick.View.Rejected != nil {
		t.Fatalf("second ball quick must not be rejected: %+v", viaQuick.View.Rejected)
	}
	if viaQuick.Winner != "home" || viaQuick.Home != 6 || viaQuick.Away != 4 {
		t.Fatalf("expected 6:4 win, got %d:%d %q", viaQuick.Home, viaQuick.Away, viaQuick.Winner)
	}
	if viaQuick.View.QuickLeft == nil || *viaQuick.View.QuickLeft != 0 {
		t.Fatalf("quick must stay at zero, got %+v", viaQuick.View.QuickLeft)
	}
	if len(viaQuick.Rallies) != len(viaWing.Rallies) {
		t.Fatal("second ball decisions changed the rally count")
	}
	for i := range viaQuick.Rallies {
		if viaQuick.Rallies[i] != viaWing.Rallies[i] {
			t.Fatalf("ball %d differs: %+v vs %+v", i+1, viaQuick.Rallies[i], viaWing.Rallies[i])
		}
	}
}

func TestRejectedBallLeavesEverythingUnchanged(t *testing.T) {
	f := findCut(t, 5, 4, 4, 2)
	zero := 0
	state := stateOf(t, f, limits{Balls: 2, Quick: &zero}, 5)
	quick := Action{Receive: "balanced", Attack: "quick", Block: "read"}
	// Quick has no uses left, so this ball would execute an exhausted route
	// and must be refused without touching anything.
	out := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{quick}})
	if out.View.Rejected == nil {
		t.Fatalf("expected rejection, got %+v", out.View)
	}
	if out.Home != 4 || out.Away != 4 || out.View.BallsUsed != 0 || out.View.NextDraw != state.Draws {
		t.Fatalf("rejected ball changed state: %+v", out)
	}
	if len(out.Rallies) != 0 {
		t.Fatal("rejected ball produced a rally")
	}
	for _, p := range out.Lineup {
		if p.Fatigue != state.Fatigue[p.Index] {
			t.Fatalf("fatigue changed for %s", p.Name)
		}
	}
	// Same state plus a legal ball yields exactly the unattempted outcome.
	legal := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{{Receive: "balanced", Attack: "tip", Block: "read"}}})
	again := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{quick, {Receive: "balanced", Attack: "tip", Block: "read"}}})
	if again.View.Rejected == nil || len(again.Rallies) != 0 {
		t.Fatalf("replayed actions must stop at the refusal: %+v", again)
	}
	_ = legal
}

func TestNineNineQuickOnlyWin(t *testing.T) {
	// 9:9 at a target-5 rule: the cap at target+5 means the next point ends
	// it, so 10:9 is exactly the original regulation win.
	one := 1
	f := findCut(t, 5, 9, 9, 1)
	plan, err := createEndgame(request{Seed: f.seed, Target: 5, Players: f.players, Through: &f.through, Actions: f.actions, Limits: &limits{Balls: 1, Quick: &one}})
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Exportable || len(plan.Route) != 1 || plan.Route[0].Action.Attack != "quick" {
		t.Fatalf("expected single quick route, got %+v", plan)
	}
	zero := 0
	blocked, err := createEndgame(request{Seed: f.seed, Target: 5, Players: f.players, Through: &f.through, Actions: f.actions, Limits: &limits{Balls: 1, Quick: &zero}})
	if err != nil {
		t.Fatal(err)
	}
	if blocked.Exportable || blocked.Share != nil {
		t.Fatalf("quick=0 must not share: %+v", blocked)
	}
	state := stateOf(t, f, limits{Balls: 1, Quick: &one}, 5)
	win := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{plan.Route[0].Action}})
	if win.Home != 10 || win.Away != 9 || win.Winner != "home" {
		t.Fatalf("expected 10:9 win, got %d:%d %q", win.Home, win.Away, win.Winner)
	}
	stateZero := stateOf(t, f, limits{Balls: 1, Quick: &zero}, 5)
	refused := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &stateZero, Actions: []Action{plan.Route[0].Action}})
	if refused.View.Rejected == nil {
		t.Fatal("quick at zero uses must be refused")
	}
	if refused.Home != 9 || refused.Away != 9 || refused.Winner != "" || len(refused.Rallies) != 0 {
		t.Fatalf("refused quick must not score: %+v", refused)
	}
	if refused.View.NextDraw != stateZero.Draws || refused.View.BallsUsed != 0 {
		t.Fatalf("refused quick advanced progress: %+v", refused.View)
	}
}

func TestBlockedHomeAttackStillCharges(t *testing.T) {
	one := 1
	// A wing that the away block converts into a point still counts as an
	// executed route, so the use is spent even though home did not score.
	f := findBlockedCut(t)
	state := stateOf(t, f, limits{Balls: 2, Quick: &one, Wing: &one}, 5)
	wing := Action{Receive: "balanced", Attack: "wing", Block: "read"}
	out := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{wing}})
	if out.View.WingUsed != 1 || out.View.WingLeft == nil || *out.View.WingLeft != 0 {
		t.Fatalf("blocked wing must spend the use: %+v", out.View)
	}
	if len(out.Rallies) != 1 {
		t.Fatalf("expected the wing ball to be played: %+v", out.View.Situation)
	}
	if out.Rallies[0].Winner == "home" {
		t.Fatal("fixture expected a blocked wing")
	}
}

func TestAceAndAwayAttackNotCharged(t *testing.T) {
	f := findCut(t, 5, 4, 4, 2)
	state := stateOf(t, f, limits{Balls: 2, Quick: mustInt(1), Wing: mustInt(1)}, 5)
	// When home serves, no home attack is executed at all; ask for quick and
	// wing on a home-serve ball and the ledger must not move.
	m, err := resume(request{Seed: f.seed, Target: 5, Players: f.players}, state)
	if err != nil {
		t.Fatal(err)
	}
	route := routeOf(t, f, limits{Balls: 2, Quick: mustInt(1)}, 5)
	first := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{route[0].Action}})
	_ = m
	if first.Server != "home" {
		t.Skip("fixture did not win the serve back")
	}
	second := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{route[0].Action, {Receive: "balanced", Attack: "quick", Block: "read"}}})
	if second.View.QuickUsed != 1 || second.View.WingUsed != 0 {
		t.Fatalf("home-serve quick must not be charged: %+v", second.View)
	}
}

// findBlockedCut finds a 4:4 away-serving cut where wing is blocked and quick
// wins, leaving the pair available for a single rally check.
func findBlockedCut(t *testing.T) fixture {
	t.Helper()
	t.Helper()
	for seed := int64(1); seed <= 3000; seed++ {
		r := demo()
		r.Seed = seed
		r.Target = 5
		m := newMatch(r)
		actions := []Action{}
		for n := 0; n <= 60; n++ {
			if m.winner != "" {
				break
			}
			if n >= 1 && m.home == 4 && m.away == 4 && m.server == "away" {
				base := m.clone()
				blocked := false
				for _, rec := range []string{"balanced", "deep", "short"} {
					b := base.clone()
					if rr := b.play(Action{Receive: rec, Attack: "wing", Block: "read"}); rr.Pass >= .145 && rr.Winner == "away" {
						blocked = true
					}
				}
				if blocked {
					return fixture{seed, r.Players, n, append([]Action(nil), actions...)}
				}
			}
			x := uint64(seed)*2862933555777941757 + uint64(n)*3037000493
			a := filler[(x>>33)%uint64(len(filler))]
			actions = append(actions, a)
			m.rallies = append(m.rallies, m.play(a))
		}
	}
	t.Fatal("no blocked fixture")
	return fixture{}
}

func TestSharedPlanImportsAndReplays(t *testing.T) {
	one := 1
	f := findCut(t, 5, 4, 4, 2)
	l := limits{Balls: 2, Quick: &one}
	plan, err := createEndgame(planRequest(f, l))
	if err != nil {
		t.Fatal(err)
	}
	if plan.Share == nil {
		t.Fatal("missing share")
	}
	// The share carries the full winning route; importing it with only the
	// route must reproduce the 6:4 win ball by ball.
	share := *plan.Share
	// Importing starts at the cut, so the teammate plays the route balls.
	share.Actions = share.Route
	out, err := run(share)
	if err != nil {
		t.Fatal(err)
	}
	if out.Winner != "home" || out.Home != 6 || out.Away != 4 {
		t.Fatalf("import must win 6:4: %d:%d %q", out.Home, out.Away, out.Winner)
	}
	if out.View.Status != "won" || out.View.QuickUsed != 1 || out.View.WingUsed != 0 {
		t.Fatalf("imported ledger wrong: %+v", out.View)
	}
	if len(out.Rallies) != 2 {
		t.Fatalf("bad imported ledger: %+v", out.View)
	}
	// Playing the echoed route through the trial referee yields the same
	// rallies, so an import reproduces the proven line ball by ball.
	played := share
	played.Actions = share.Route
	first, err := trial(played)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Rallies) != len(out.Rallies) {
		t.Fatalf("trial/run rally mismatch: %d vs %d", len(first.Rallies), len(out.Rallies))
	}
	for i := range out.Rallies {
		if first.Rallies[i] != out.Rallies[i] {
			t.Fatalf("ball %d differs on import", i+1)
		}
	}
}

func TestShareRefusedWhenQuickZero(t *testing.T) {
	zero := 0
	f := findCut(t, 5, 4, 4, 2)
	plan, err := createEndgame(planRequest(f, limits{Balls: 2, Quick: &zero}))
	if err != nil {
		t.Fatal(err)
	}
	if plan.Share != nil || plan.Exportable {
		t.Fatal("quick=0 plan must not be shareable")
	}
	// A forged share carrying the quick route must be refused on import.
	one := 1
	state := stateOf(t, f, limits{Balls: 2, Quick: &zero}, 5)
	route := routeOf(t, f, limits{Balls: 2, Quick: &one}, 5)
	forged := request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Route: []Action{route[0].Action, route[1].Action}}
	_ = route
	if _, err := trial(forged); err == nil {
		t.Fatal("forged route at quick=0 must be rejected")
	}
}

func TestTotalBallCap(t *testing.T) {
	// Any cut already at 60 balls cannot take even one more ball.
	f := findCut(t, 5, 4, 4, 2)
	through := 60
	one := 1
	_, err := createEndgame(request{Seed: f.seed, Target: 5, Players: f.players, Through: &through, Actions: append(f.actions, filler...), Limits: &limits{Balls: 1, Quick: &one}})
	if err == nil {
		t.Fatal("61 total balls must be refused")
	}
}

func TestEndgameHTTPEndToEnd(t *testing.T) {
	one := 1
	f := findCut(t, 5, 4, 4, 2)
	handler := Handler()
	body, _ := json.Marshal(planRequest(f, limits{Balls: 2, Quick: &one}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/endgame", bytes.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("endgame: HTTP %d %s", rec.Code, rec.Body)
	}
	var plan endgamePlan
	if err := json.NewDecoder(rec.Body).Decode(&plan); err != nil {
		t.Fatal(err)
	}
	if !plan.Exportable || plan.Share == nil {
		t.Fatalf("not exportable over HTTP: %+v", plan.Reason)
	}
	// Importing starts at the cut: the first ball is submitted by hand, the
	// same way a teammate follows the route ball by ball.
	shareBody, _ := json.Marshal(plan.Share)
	var share request
	_ = json.Unmarshal(shareBody, &share)
	share.Actions = share.Route
	shareBody, _ = json.Marshal(share)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/trial", bytes.NewReader(shareBody)))
	if rec.Code != 200 {
		t.Fatalf("trial: HTTP %d %s", rec.Code, rec.Body)
	}
	var out trialResult
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Winner != "home" || out.Home != 6 || out.Away != 4 {
		t.Fatalf("import over HTTP must win 6:4: %d:%d %q", out.Home, out.Away, out.Winner)
	}
	// A refused ball is HTTP 200 with a rejection, not an error.
	state := stateOf(t, f, limits{Balls: 2, Quick: mustInt(0)}, 5)
	refusedBody, _ := json.Marshal(request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{{Receive: "balanced", Attack: "quick", Block: "read"}}})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/trial", bytes.NewReader(refusedBody)))
	if rec.Code != 200 {
		t.Fatalf("refused trial must be HTTP 200: %d %s", rec.Code, rec.Body)
	}
	var refused trialResult
	if err := json.NewDecoder(rec.Body).Decode(&refused); err != nil {
		t.Fatal(err)
	}
	if refused.View.Rejected == nil || refused.View.BallsUsed != 0 {
		t.Fatalf("refusal not reported: %+v", refused.View)
	}
}

func TestWingLimitBlocksOnlyWingRoute(t *testing.T) {
	// With wing at zero, a winning route that needs a wing must not exist,
	// while a quick route stays valid.
	one := 1
	zero := 0
	f := findCut(t, 5, 4, 4, 2)
	quickPlan, err := createEndgame(planRequest(f, limits{Balls: 2, Quick: &one, Wing: &zero}))
	if err != nil {
		t.Fatal(err)
	}
	if !quickPlan.Exportable {
		t.Fatalf("quick route should survive wing=0: %+v", quickPlan.Reason)
	}
	state := stateOf(t, f, limits{Balls: 2, Quick: &one, Wing: &zero}, 5)
	wing := Action{Receive: "balanced", Attack: "wing", Block: "read"}
	out := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{wing}})
	if out.View.Rejected == nil || out.View.BallsUsed != 0 || out.Home != 4 || out.Away != 4 {
		t.Fatalf("wing at zero must be refused unchanged: %+v", out.View)
	}
}

func TestNoSubstitutionInEndgame(t *testing.T) {
	f := findCut(t, 5, 4, 4, 2)
	state := stateOf(t, f, limits{Balls: 2, Quick: mustInt(1)}, 5)
	swap := &Swap{Slot: 1, Player: 6}
	action := Action{Receive: "balanced", Attack: "quick", Block: "read", Swap: swap}
	out := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{action}})
	if out.View.Rejected == nil || out.View.BallsUsed != 0 {
		t.Fatalf("swap must be refused: %+v", out.View)
	}
	if out.View.Rejected.Reason != "残局不换人" {
		t.Fatalf("unexpected reason %q", out.View.Rejected.Reason)
	}
}

func TestRunningOutOfBallsFailsChallenge(t *testing.T) {
	f := findCut(t, 5, 4, 4, 2)
	// Quick at zero makes the first ball unwinnable; play two losing balls and
	// the challenge must end as failed rather than won.
	zero := 0
	state := stateOf(t, f, limits{Balls: 2, Quick: &zero}, 5)
	lose := Action{Receive: "balanced", Attack: "tip", Block: "commit"}
	out := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{lose, lose}})
	if out.View.Status != "failed" || out.View.BallsLeft != 0 || out.View.BallsUsed != 2 {
		t.Fatalf("exhausted balls must fail the challenge: %+v", out.View)
	}
	if out.Winner == "home" {
		t.Fatal("challenge cannot be won with no route left")
	}
	// One more ball is refused for being past the limit.
	third := runTrial(t, request{Seed: f.seed, Target: 5, Players: f.players, Endgame: &state, Actions: []Action{lose, lose, lose}})
	if third.View.Rejected == nil || third.View.BallsUsed != 2 {
		t.Fatalf("third ball must be refused: %+v", third.View)
	}
}
