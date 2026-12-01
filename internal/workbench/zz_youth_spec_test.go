package workbench

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func zzSpecPlayers() []Player {
	return demo().Players
}

func zzSpecDrill() Action {
	return Action{Receive: "balanced", Attack: "wing", Block: "read"}
}

func zzSpecRun(t *testing.T, r request) result {
	t.Helper()
	out, err := run(r)
	if err != nil {
		t.Fatalf("run(%s) error: %v", r.Mode, err)
	}
	return out
}

// zzSpecReopen mimics downloading the request JSON and loading it again.
func zzSpecReopen(t *testing.T, r request) request {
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

func zzSpecMarshalResult(t *testing.T, out result) []byte {
	t.Helper()
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func zzSpecAssertResultEqual(t *testing.T, want, got result) {
	t.Helper()
	a := zzSpecMarshalResult(t, want)
	b := zzSpecMarshalResult(t, got)
	if !bytes.Equal(a, b) {
		t.Fatalf("results differ after archive reopen:\nwant %s\ngot  %s", a, b)
	}
}

// TestZZSpecYouthFirstGroupSaveReload covers the first described save/reopen
// sequence: the home team loses the group's official ball, the first feed is
// to the away receiving team; after playing that feed and reopening the
// archive the next ball must be the home serving-team feed, with positions,
// swap quota and fatigue continuing.
func TestZZSpecYouthFirstGroupSaveReload(t *testing.T) {
	players := zzSpecPlayers()
	// Seed 2 + the standard action makes the home official serve lose.
	base := request{Seed: 2, Target: 11, Mode: ModeYouth3, Players: players}

	afterOfficial := zzSpecRun(t, zzSpecWithActions(base, zzSpecDrill()))
	if afterOfficial.Rallies[0].Stage != stageOfficial ||
		afterOfficial.Rallies[0].Winner != "away" ||
		afterOfficial.Home != 0 || afterOfficial.Away != 1 {
		t.Fatalf("expected home to lose G1 official, got %+v", afterOfficial.Rallies[0])
	}
	if afterOfficial.Next.Stage != stageReceiveFeed || afterOfficial.Next.FeedTo != "away" {
		t.Fatalf("after lost official ball first feed must be away: %+v", afterOfficial.Next)
	}

	// Play the away receiving-team feed and "download the archive".
	saved := zzSpecWithActions(base, zzSpecDrill(), zzSpecDrill())
	afterAwayFeed := zzSpecRun(t, saved)
	if len(afterAwayFeed.Rallies) != 2 {
		t.Fatalf("want 2 balls, got %d", len(afterAwayFeed.Rallies))
	}
	feed := afterAwayFeed.Rallies[1]
	if feed.Stage != stageReceiveFeed || feed.FeedTo != "away" || feed.Pass != feedPass {
		t.Fatalf("ball 2 must be the fixed-0.75 away feed: %+v", feed)
	}
	if afterAwayFeed.Next.Stage != stageServeFeed || afterAwayFeed.Next.FeedTo != "home" ||
		afterAwayFeed.Next.Group != 1 || afterAwayFeed.Next.SwapAllowed {
		t.Fatalf("reopen point must offer the home server feed: %+v", afterAwayFeed.Next)
	}
	if afterAwayFeed.Server != "home" || afterAwayFeed.Swaps != 0 {
		t.Fatalf("group server/swap quota must still be G1 home / 0: server=%q swaps=%d",
			afterAwayFeed.Server, afterAwayFeed.Swaps)
	}

	// Reopen the downloaded archive in a fresh run and continue with the same
	// drill choice; it must match the page that kept playing directly.
	reopened := zzSpecReopen(t, saved)
	reopenedState := zzSpecRun(t, reopened)
	zzSpecAssertResultEqual(t, afterAwayFeed, reopenedState)

	nextAction := zzSpecDrill()
	direct := zzSpecRun(t, zzSpecWithActions(saved, nextAction))
	fromArchive := zzSpecRun(t, zzSpecWithActions(reopened, nextAction))
	zzSpecAssertResultEqual(t, direct, fromArchive)

	homeFeed := direct.Rallies[2]
	if homeFeed.Stage != stageServeFeed || homeFeed.FeedTo != "home" || homeFeed.Pass != feedPass {
		t.Fatalf("third ball must be the home serving-team feed: %+v", homeFeed)
	}
	if direct.Next.Stage != stageOfficial || direct.Next.Group != 2 ||
		direct.Next.FeedTo != "" || direct.Server != "away" || !direct.Next.SwapAllowed {
		t.Fatalf("after completing G1 the away team must rotate and serve G2: %+v server=%q",
			direct.Next, direct.Server)
	}
	// Fatigue and both lineups are carried by the recomputed archive state.
	if direct.Lineup[0].Fatigue != fromArchive.Lineup[0].Fatigue ||
		len(direct.Bench) != len(fromArchive.Bench) {
		t.Fatal("fatigue/bench did not continue from archive")
	}
}

// TestZZSpecYouthRejectedInGroupSwapContinuesBall verifies that a swap attached to a
// feed ball is refused (no quota consumed, lineup unchanged, flag/note set)
// while the current ball is still simulated, and that the refusal does not
// perturb any official-ball sample.
func TestZZSpecYouthRejectedInGroupSwapContinuesBall(t *testing.T) {
	players := zzSpecPlayers()
	clean := request{Seed: 2, Target: 11, Mode: ModeYouth3, Players: players,
		Actions: []Action{zzSpecDrill(), zzSpecDrill()}}
	cleanOut := zzSpecRun(t, clean)

	withBadSwap := clean
	withBadSwap.Actions = []Action{
		zzSpecDrill(),
		{Receive: "balanced", Attack: "wing", Block: "read", Swap: &Swap{Slot: 1, Player: 6}},
	}
	out := zzSpecRun(t, withBadSwap)
	if len(out.Rallies) != 2 {
		t.Fatalf("rejected swap must not drop the current ball: %d rallies", len(out.Rallies))
	}
	if out.Swaps != 0 {
		t.Fatalf("rejected in-group swap must not consume quota, swaps=%d", out.Swaps)
	}
	if out.Lineup[0].Index != 0 || out.Lineup[0].Name != players[0].Name {
		t.Fatalf("lineup must stay unchanged after rejected swap: %+v", out.Lineup[0])
	}
	if !out.Rallies[1].SwapRejected || len(out.Notes) == 0 {
		t.Fatalf("expected rejection marker and note: rally=%+v notes=%v", out.Rallies[1], out.Notes)
	}
	// The rejected swap is deterministic across archive reopen.
	reopened := zzSpecReopen(t, withBadSwap)
	reopenedOut := zzSpecRun(t, reopened)
	zzSpecAssertResultEqual(t, out, reopenedOut)

	// Official ball #1 and the feed result are identical to the clean run:
	// the rejected swap neither changes state nor draws samples.
	if !bytes.Equal(zzSpecMarshalRally(t, out.Rallies[0]), zzSpecMarshalRally(t, cleanOut.Rallies[0])) {
		t.Fatal("rejected feed swap changed official ball 1")
	}
	core := func(r Rally) Rally {
		r.Stage, r.FeedTo, r.Group, r.SwapRejected = "", "", 0, false
		return r
	}
	if !bytes.Equal(zzSpecMarshalRally(t, core(out.Rallies[1])), zzSpecMarshalRally(t, core(cleanOut.Rallies[1]))) {
		t.Fatalf("rejected swap changed the feed result:\n%+v\n%+v", out.Rallies[1], cleanOut.Rallies[1])
	}

	// By contrast, a swap on the group's official ball is the legal group-front
	// window and is applied before that official rally.
	legal := request{Seed: 2, Target: 11, Mode: ModeYouth3, Players: players,
		Actions: []Action{{Receive: "balanced", Attack: "wing", Block: "read",
			Swap: &Swap{Slot: 1, Player: 6}}}}
	legalOut := zzSpecRun(t, legal)
	if legalOut.Swaps != 1 || legalOut.Lineup[0].Index != 6 || legalOut.Lineup[0].Name != players[6].Name {
		t.Fatalf("group-front swap must apply: swaps=%d slot1=%+v", legalOut.Swaps, legalOut.Lineup[0])
	}
}

// TestZZSpecYouthCompactFeedActions ensures feed balls accept actions that only
// carry the coach's attack choice (receive/block default), and that an
// invalid tactic enum is still rejected.
func TestZZSpecYouthCompactFeedActions(t *testing.T) {
	players := zzSpecPlayers()
	r := request{Seed: 5, Target: 11, Mode: ModeYouth3, Players: players, Actions: []Action{
		zzSpecDrill(),     // official: full action
		{Attack: "quick"}, // away receive-feed: compact
		{Attack: "tip"},   // home serve-feed: compact
	}}
	out := zzSpecRun(t, r)
	if len(out.Rallies) != 3 {
		t.Fatalf("want 3 rallies, got %d", len(out.Rallies))
	}
	if out.Rallies[1].Attack != "quick" || out.Rallies[1].Stage != stageReceiveFeed {
		t.Fatalf("compact away feed not played with quick: %+v", out.Rallies[1])
	}
	if out.Rallies[2].Attack != "tip" || out.Rallies[2].Stage != stageServeFeed {
		t.Fatalf("compact home feed not played with tip: %+v", out.Rallies[2])
	}
	if _, err := run(request{Seed: 1, Target: 5, Mode: ModeYouth3, Players: players, Actions: []Action{
		zzSpecDrill(), {Attack: "bogus"},
	}}); err == nil || !strings.Contains(err.Error(), "进攻方案无效") {
		t.Fatalf("invalid feed attack must be rejected, got %v", err)
	}
}

// TestZZSpecYouthTargetFiveDecisiveGroup encodes the two target-5 endings from the
// spec: at 4:2 before G3's official ball, a home win ends 5:2 with exactly
// seven records and no further feed/rotation after reopen; an away win leaves
// 4:3 and the reopened archive's next ball is the away receiving feed.
func TestZZSpecYouthTargetFiveDecisiveGroup(t *testing.T) {
	players := zzSpecPlayers()
	sixDrills := func() []Action {
		actions := make([]Action, 6)
		for i := range actions {
			actions[i] = zzSpecDrill()
		}
		return actions
	}

	// Branch 1: seed 5, seven standard balls -> G3 official is won by home.
	winReq := request{Seed: 5, Target: 5, Mode: ModeYouth3, Players: players,
		Actions: append(sixDrills(), zzSpecDrill())}
	win := zzSpecRun(t, winReq)
	if win.Home != 5 || win.Away != 2 || win.Winner != "home" {
		t.Fatalf("expected 5:2 home win, got %d:%d winner=%q", win.Home, win.Away, win.Winner)
	}
	if len(win.Rallies) != 7 {
		t.Fatalf("spec requires exactly seven records, got %d", len(win.Rallies))
	}
	if r7 := win.Rallies[6]; r7.Stage != stageOfficial || r7.Group != 3 {
		t.Fatalf("ball 7 must be G3 official: %+v", r7)
	}
	if win.Next.Stage != stageOver || win.Server != "home" {
		t.Fatalf("after ending there must be no feed/rotation: next=%+v server=%q", win.Next, win.Server)
	}
	winReopened := zzSpecRun(t, zzSpecReopen(t, winReq))
	zzSpecAssertResultEqual(t, win, winReopened)
	if winReopened.Next.Stage != stageOver || len(winReopened.Rallies) != 7 {
		t.Fatal("reopened decisive archive must stay finished at seven balls")
	}
	if _, err := run(zzSpecWithActions(winReq, zzSpecDrill())); err == nil ||
		!strings.Contains(err.Error(), "比赛已结束") {
		t.Fatalf("an eighth ball after the 5:2 ending must be rejected, got err=%v", err)
	}

	// Branch 2: seed 11, same script -> G3 official won by away: 4:3 alive.
	liveReq := request{Seed: 11, Target: 5, Mode: ModeYouth3, Players: players,
		Actions: append(sixDrills(), zzSpecDrill())}
	live := zzSpecRun(t, liveReq)
	if live.Home != 4 || live.Away != 3 || live.Winner != "" {
		t.Fatalf("expected 4:3 ongoing, got %d:%d winner=%q", live.Home, live.Away, live.Winner)
	}
	if len(live.Rallies) != 7 || live.Rallies[6].Stage != stageOfficial || live.Rallies[6].Winner != "away" {
		t.Fatalf("ball 7 must be the G3 official won by away: %+v", live.Rallies)
	}
	if live.Next.Stage != stageReceiveFeed || live.Next.FeedTo != "away" || live.Next.Group != 3 {
		t.Fatalf("after 4:3 the reopened next ball must feed away: %+v", live.Next)
	}
	liveReopenedReq := zzSpecReopen(t, liveReq)
	liveReopened := zzSpecRun(t, liveReopenedReq)
	zzSpecAssertResultEqual(t, live, liveReopened)

	// Continuing the reopened archive with the same chosen drill tactic must
	// equal continuing the original page directly. This away feed happens to
	// end the target-5 match at 5:3 for this seed, which also proves a feed
	// can itself trigger the win condition and cancel the remaining feed.
	a8 := zzSpecDrill()
	directContinue := zzSpecRun(t, zzSpecWithActions(liveReq, a8))
	archiveContinue := zzSpecRun(t, zzSpecWithActions(liveReopenedReq, a8))
	zzSpecAssertResultEqual(t, directContinue, archiveContinue)
	if directContinue.Rallies[7].Stage != stageReceiveFeed || directContinue.Rallies[7].FeedTo != "away" {
		t.Fatalf("ball 8 must be the away feed: %+v", directContinue.Rallies[7])
	}
	if directContinue.Winner != "home" || directContinue.Home != 5 || directContinue.Away != 3 ||
		directContinue.Next.Stage != stageOver || len(directContinue.Rallies) != 8 {
		t.Fatalf("the decisive feed must end the match and cancel ball 9: %+v next=%+v",
			directContinue, directContinue.Next)
	}
	if _, err := run(zzSpecWithActions(liveReq, a8, zzSpecDrill())); err == nil ||
		!strings.Contains(err.Error(), "比赛已结束") {
		t.Fatalf("the cancelled server feed after the feed-ending must error, got %v", err)
	}
}

// TestZZSpecYouthGroupRotationAlternatesServer checks the structural schedule over
// three full groups: the official server alternates home/away at each group
// boundary and the incoming receiving team rotates one position.
func TestZZSpecYouthGroupRotationAlternatesServer(t *testing.T) {
	players := zzSpecPlayers()
	actions := make([]Action, 9)
	for i := range actions {
		actions[i] = zzSpecDrill()
	}
	out := zzSpecRun(t, request{Seed: 5, Target: 11, Mode: ModeYouth3, Players: players, Actions: actions})
	if out.Winner != "" {
		t.Fatalf("seed-5 script should stay alive at 7:2 target 11, winner=%q", out.Winner)
	}
	wantStages := []string{
		stageOfficial, stageReceiveFeed, stageServeFeed,
		stageOfficial, stageReceiveFeed, stageServeFeed,
		stageOfficial, stageReceiveFeed, stageServeFeed,
	}
	wantFeedTo := []string{"", "away", "home", "", "home", "away", "", "away", "home"}
	wantOfficialServer := []string{"home", "", "", "away", "", "", "home", "", ""}
	for i, r := range out.Rallies {
		if r.Stage != wantStages[i] {
			t.Fatalf("ball %d stage=%q want %q", i+1, r.Stage, wantStages[i])
		}
		if r.FeedTo != wantFeedTo[i] {
			t.Fatalf("ball %d feedTo=%q want %q", i+1, r.FeedTo, wantFeedTo[i])
		}
		if wantOfficialServer[i] != "" && r.Server != wantOfficialServer[i] {
			t.Fatalf("ball %d official server=%q want %q", i+1, r.Server, wantOfficialServer[i])
		}
	}
	if out.Next.Stage != stageOfficial || out.Next.Group != 4 || out.Server != "away" {
		t.Fatalf("after G3 the away team should serve G4 after rotating: next=%+v server=%q", out.Next, out.Server)
	}
	// Home line rotated once at the G2 boundary (home received G2's official).
	if out.Lineup[0].Index != 1 || out.Lineup[5].Index != 0 {
		t.Fatalf("home rotation not advanced: %+v", out.Lineup)
	}
}

// TestZZSpecYouthTwinArchivesKeepTheirSubstitute is the two-archive comparison:
// two identical matches differ only in which equal-ability bench twin is
// brought on before a group; reopening each archive must keep its own player.
func TestZZSpecYouthTwinArchivesKeepTheirSubstitute(t *testing.T) {
	starters := zzSpecPlayers()[:6]
	twinStats := Player{Name: "同能甲", Serve: 71, Receive: 72, Set: 73, Hit: 74, Block: 75}
	twinB := twinStats
	twinB.Name = "同能乙"
	players := append(append([]Player{}, starters...), twinStats, twinB)

	script := func(subIndex int) request {
		actions := []Action{
			{Receive: "balanced", Attack: "wing", Block: "read", Swap: &Swap{Slot: 1, Player: subIndex}},
			zzSpecDrill(), zzSpecDrill(), // G1 feeds
			zzSpecDrill(), // G2 official
		}
		return request{Seed: 4242, Target: 11, Mode: "youth3", Players: players, Actions: actions}
	}
	reqA := script(6)
	reqB := script(7)
	outA := zzSpecRun(t, reqA)
	outB := zzSpecRun(t, reqB)

	if outA.Home != outB.Home || outA.Away != outB.Away || outA.Winner != outB.Winner ||
		outA.Next.Stage != outB.Next.Stage || outA.Next.Group != outB.Next.Group ||
		len(outA.Rallies) != len(outB.Rallies) {
		t.Fatalf("equal-ability twins must reach the same score/phase:\nA=%d:%d %+v\nB=%d:%d %+v",
			outA.Home, outA.Away, outA.Next, outB.Home, outB.Away, outB.Next)
	}
	for i := range outA.Rallies {
		ra, rb := outA.Rallies[i], outB.Rallies[i]
		if ra.Pass != rb.Pass || ra.Winner != rb.Winner || ra.Reason != rb.Reason ||
			ra.Attack != rb.Attack || ra.Home != rb.Home || ra.Away != rb.Away {
			t.Fatalf("rally %d diverged between twin archives:\nA=%+v\nB=%+v", i+1, ra, rb)
		}
	}
	if outA.Lineup[0].Index != 6 || outA.Lineup[0].Name != "同能甲" {
		t.Fatalf("archive A must keep twin 甲 at slot 1: %+v", outA.Lineup[0])
	}
	if outB.Lineup[0].Index != 7 || outB.Lineup[0].Name != "同能乙" {
		t.Fatalf("archive B must keep twin 乙 at slot 1: %+v", outB.Lineup[0])
	}
	if outA.Lineup[0].Fatigue != outB.Lineup[0].Fatigue {
		t.Fatal("identical loads must produce identical fatigue for the twins")
	}

	// Each downloaded archive, reopened and continued with the same tactic,
	// matches its own direct page continuation and retains its substitute.
	for _, tc := range []struct {
		req  request
		want string
		idx  int
	}{{reqA, "同能甲", 6}, {reqB, "同能乙", 7}} {
		reopened := zzSpecReopen(t, tc.req)
		reopenedOut := zzSpecRun(t, reopened)
		if reopenedOut.Lineup[0].Index != tc.idx || reopenedOut.Lineup[0].Name != tc.want {
			t.Fatalf("reopen lost substitute %s: %+v", tc.want, reopenedOut.Lineup[0])
		}
		direct := zzSpecRun(t, zzSpecWithActions(tc.req, zzSpecDrill()))
		fromArchive := zzSpecRun(t, zzSpecWithActions(reopened, zzSpecDrill()))
		zzSpecAssertResultEqual(t, direct, fromArchive)
		if fromArchive.Lineup[0].Name != tc.want {
			t.Fatalf("continued archive must still use %s, got %s", tc.want, fromArchive.Lineup[0].Name)
		}
	}
}

// TestZZSpecYouthOfficialSamplesAlignWithNormal guarantees the official balls draw
// from the same primary stream in the same order as ordinary rallies: feeds
// use a separate stream and never advance the official RNG.
func TestZZSpecYouthOfficialSamplesAlignWithNormal(t *testing.T) {
	players := zzSpecPlayers()
	seed := int64(20261201)
	a1 := zzSpecDrill()
	a2 := Action{Receive: "deep", Attack: "quick", Block: "commit"}

	normal := newMatch(request{Seed: seed, Target: 11, Players: players})
	nr1 := normal.play(a1)

	youthReq := request{Seed: seed, Target: 11, Mode: ModeYouth3, Players: players}
	youth := newMatch(youthReq)
	youth.mode = ModeYouth3
	yr1 := youth.playOfficial(a1)
	if nr1.Pass != yr1.Pass || nr1.Winner != yr1.Winner || nr1.Reason != yr1.Reason ||
		nr1.Attack != yr1.Attack || nr1.Server != yr1.Server {
		t.Fatalf("official #1 must match normal rally #1 samples/result:\nnormal=%+v\nyouth =%+v", nr1, yr1)
	}

	// Two feed balls interleaved between official balls must not touch the
	// primary rand. Both primary streams have consumed exactly two draws.
	youth.playFeed(zzSpecDrill(), "away")
	youth.playFeed(zzSpecDrill(), "home")
	nextNormal := normal.random.Float64()
	nextYouth := youth.random.Float64()
	if nextNormal != nextYouth {
		t.Fatalf("feed balls consumed official samples: next draws %v vs %v", nextNormal, nextYouth)
	}

	// The second official ball then consumes the same next pair of primary
	// draws in both engines (the surrounding state differs, so only the
	// stream position is compared here).
	normal.play(a2)
	youth.playOfficial(a2)
	if normal.random.Float64() != youth.random.Float64() {
		t.Fatal("official stream lockstep broke after the second official ball")
	}

	// End-to-end: for many seeds the very first official youth ball is exactly
	// the same rally as the first ordinary rally with the same seed/action.
	for seed := int64(1); seed <= 64; seed++ {
		nOut := zzSpecRun(t, request{Seed: seed, Target: 11, Players: players, Actions: []Action{a1}})
		yOut := zzSpecRun(t, request{Seed: seed, Target: 11, Mode: ModeYouth3, Players: players, Actions: []Action{a1}})
		nr, yr := nOut.Rallies[0], yOut.Rallies[0]
		if nr.Pass != yr.Pass || nr.Winner != yr.Winner || nr.Reason != yr.Reason ||
			nr.Home != yr.Home || nr.Away != yr.Away || nr.Attack != yr.Attack {
			t.Fatalf("seed %d official #1 diverged: normal=%+v youth=%+v", seed, nr, yr)
		}
	}
}

// TestZZSpecModeAliasesAndLegacyReplay checks format name tolerance and that a
// request without a mode keeps the exact ordinary result shape.
func TestZZSpecModeAliasesAndLegacyReplay(t *testing.T) {
	players := zzSpecPlayers()
	action := zzSpecDrill()
	legacy := request{Seed: 3821, Target: 11, Players: players,
		Actions: []Action{action, {Receive: "deep", Attack: "quick", Block: "commit"}}}
	legacyOut := zzSpecRun(t, legacy)
	if legacyOut.Mode != ModeNormal || legacyOut.Next != nil || legacyOut.Notes != nil {
		t.Fatalf("legacy request must be normal without youth extras: %+v", legacyOut)
	}
	for _, raw := range []string{"youth3", "youth", "youth-three", "youth_three", "three", "three-ball", "青训三球制", "青训", "3"} {
		r := legacy
		r.Mode = raw
		out, err := run(r)
		if err != nil {
			t.Fatalf("mode alias %q rejected: %v", raw, err)
		}
		if out.Mode != ModeYouth3 || len(out.Rallies) != 2 || out.Rallies[0].Stage != stageOfficial {
			t.Fatalf("alias %q did not activate youth format: mode=%q rallies=%d", raw, out.Mode, len(out.Rallies))
		}
	}
	r := legacy
	r.Format = "普通赛制"
	if out, err := run(r); err != nil || out.Mode != ModeNormal {
		t.Fatalf("normal alias failed: %+v err=%v", out, err)
	}
	if _, err := run(request{Seed: 1, Target: 5, Mode: "bogus-format", Players: players}); err == nil ||
		!strings.Contains(err.Error(), "赛制无效") {
		t.Fatalf("unknown mode must be rejected, got %v", err)
	}

	// The legacy HTTP archive shape must not gain youth-only JSON keys.
	body := zzSpecMarshalResult(t, legacyOut)
	var asMap map[string]any
	if err := json.Unmarshal(body, &asMap); err != nil {
		t.Fatal(err)
	}
	if _, ok := asMap["next"]; ok {
		t.Fatal("normal result must omit next")
	}
	rallyBody, _ := json.Marshal(legacyOut.Rallies[0])
	var rallyMap map[string]any
	_ = json.Unmarshal(rallyBody, &rallyMap)
	for _, key := range []string{"stage", "group", "feedTo", "swapRejected"} {
		if _, ok := rallyMap[key]; ok {
			t.Fatalf("normal rally must omit %s, got %s", key, rallyBody)
		}
	}
}

// TestZZSpecYouthHTTPWorkflow exercises the embedded handler end to end, including
// posting a downloaded archive back to /api/run.
func TestZZSpecYouthHTTPWorkflow(t *testing.T) {
	handler := Handler()
	req := request{Seed: 2, Target: 11, Mode: "youth3", Players: zzSpecPlayers(),
		Actions: []Action{zzSpecDrill(), zzSpecDrill()}}
	raw, _ := json.Marshal(req)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(raw)))
	if rec.Code != http.StatusOK {
		t.Fatalf("youth run HTTP %d: %s", rec.Code, rec.Body.String())
	}
	firstBody := rec.Body.Bytes()
	var out result
	if err := json.NewDecoder(bytes.NewReader(firstBody)).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Mode != "youth3" || out.Next == nil || out.Next.Stage != stageServeFeed || out.Next.FeedTo != "home" {
		t.Fatalf("unexpected HTTP youth result: %+v next=%+v", out.Mode, out.Next)
	}

	// Reopen the exact archive bytes (the download is the request JSON).
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(raw)))
	if rec2.Code != http.StatusOK || !bytes.Equal(firstBody, rec2.Body.Bytes()) {
		t.Fatalf("archive reopen must reproduce the same response: %d", rec2.Code)
	}

	// Unknown fields remain rejected (the old strict contract).
	bad := httptest.NewRecorder()
	handler.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/api/run",
		bytes.NewBufferString(`{"unexpected":true}`)))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("unknown field: HTTP %d", bad.Code)
	}
}

func zzSpecWithActions(r request, extra ...Action) request {
	r.Actions = append(append([]Action{}, r.Actions...), extra...)
	return r
}

func zzSpecMarshalRally(t *testing.T, r Rally) []byte {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
