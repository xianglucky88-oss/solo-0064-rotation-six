package workbench

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// scoutLoadRequest reads a saved replay request from testdata (the same JSON
// the browser would download via “下载可重放指令” and later load again).
func scoutLoadRequest(t *testing.T, name string) request {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	var req request
	if err := json.Unmarshal(b, &req); err != nil {
		t.Fatal(err)
	}
	return req
}

func scoutLoadGolden(t *testing.T, name string) result {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	var golden result
	if err := json.Unmarshal(b, &golden); err != nil {
		t.Fatal(err)
	}
	return golden
}

// TestScoutFixturesReplayOriginalResults verifies that each saved new-style
// replay request re-simulates to exactly the originally captured ball-by-ball
// result (including every scout decision trace), and that JSON download /
// reopen round-trips keep the same result.
func TestScoutFixturesReplayOriginalResults(t *testing.T) {
	cases := []struct {
		request string
		golden  string
	}{
		{"scout_quick_commit_request.json", "scout_quick_commit_result.golden.json"},
		{"scout_ace_counter_request.json", "scout_ace_counter_result.golden.json"},
		{"scout_wing_switch_request.json", "scout_wing_switch_result.golden.json"},
	}
	for _, tc := range cases {
		t.Run(tc.request, func(t *testing.T) {
			req := scoutLoadRequest(t, tc.request)
			golden := scoutLoadGolden(t, tc.golden)
			if req.Opponent != awayModeScout {
				t.Fatalf("fixture must select scout mode, got %q", req.Opponent)
			}
			got, err := run(req)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, golden) {
				ga, _ := json.Marshal(golden)
				wa, _ := json.Marshal(got)
				t.Fatalf("replay diverged from original golden\n golden: %s\n got:    %s", ga, wa)
			}
			again, err := run(req)
			if err != nil {
				t.Fatal(err)
			}
			a, _ := json.Marshal(got)
			b, _ := json.Marshal(again)
			if !bytes.Equal(a, b) {
				t.Fatal("repeated replay not byte-identical")
			}
			// Simulate downloading the request JSON and loading it in a fresh run.
			saved, err := json.Marshal(req)
			if err != nil {
				t.Fatal(err)
			}
			var reopened request
			if err := json.Unmarshal(saved, &reopened); err != nil {
				t.Fatal(err)
			}
			fromArchive, err := run(reopened)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(fromArchive, golden) {
				t.Fatal("archive reopen replay diverged from original result")
			}
		})
	}
}

// TestScoutQuickCommitFixtureNarrative checks the headline scenario in the
// the away team (with 望, block 78, in the slot-2 blocking position) commits
// to quick based exactly on balls 4,5,6; after rotation puts 青 (block 46) in
// that slot, balls 11–12 fall back to reading. The offense loop is visible too:
// away tips at balls 1–2 were stopped, so ball 3's away attack avoids tip.
func TestScoutQuickCommitFixtureNarrative(t *testing.T) {
	req := scoutLoadRequest(t, "scout_quick_commit_request.json")
	out, err := run(req)
	if err != nil {
		t.Fatal(err)
	}
	byNumber := map[int]Rally{}
	for _, r := range out.Rallies {
		byNumber[r.Number] = r
	}
	r7 := byNumber[7]
	if r7.Reason != rallyReasonAttack || r7.Attack != "quick" || r7.Server != "away" {
		t.Fatalf("ball 7 setup wrong: %+v", r7)
	}
	s7 := r7.Scout
	if s7 == nil || s7.Role != scoutRoleBlock || s7.Tactic != "commit" || s7.Focus != "quick" || !s7.Ready {
		t.Fatalf("ball 7 must be ready commit-quick: %+v", s7)
	}
	if !reflect.DeepEqual(s7.BasedOn, []int{4, 5, 6}) {
		t.Fatalf("ball 7 must base on exactly real balls 4,5,6, got %v", s7.BasedOn)
	}
	if s7.BlockerGrade < 0.70 || !strings.Contains(s7.BlockerName, "望") {
		t.Fatalf("ball 7 blocker descriptor wrong: %s %.2f", s7.BlockerName, s7.BlockerGrade)
	}
	for _, n := range []int{4, 5, 6} {
		prior := byNumber[n]
		if prior.Reason == rallyReasonAce || prior.Attack != "quick" {
			t.Fatalf("evidence ball %d must be a real quick attack: %+v", n, prior)
		}
	}
	// Rotation moved an unqualified blocker into the quick-block slot.
	for _, n := range []int{11, 12} {
		s := byNumber[n].Scout
		if s == nil || s.Tactic != "read" || s.Ready || s.ObservedFocus != "quick" {
			t.Fatalf("ball %d must re-select to read with unqualified blocker: %+v", n, s)
		}
	}
	// Offense adaptation: tip stopped twice at balls 1–2 -> ball 3 avoids tip.
	s3 := byNumber[3].Scout
	if s3 == nil || s3.Role != scoutRoleAttack || s3.Avoid != "tip" || s3.Choice == "tip" {
		t.Fatalf("ball 3 attack plan must avoid blocked tip: %+v", s3)
	}
}

// TestScoutAceCounterFixtureNarrative verifies the counterexample segment:
// ball 45 records a quick instruction but is a serve ace, so no quick attack
// was played; the scout never cites ball 45 as evidence and the ace does not
// create or change the quick focus. The same long match also shows the blocker
// rotation arc (unqualified slots -> read; 丘/望 in slot 2 -> commit).
func TestScoutAceCounterFixtureNarrative(t *testing.T) {
	req := scoutLoadRequest(t, "scout_ace_counter_request.json")
	out, err := run(req)
	if err != nil {
		t.Fatal(err)
	}
	byNumber := map[int]Rally{}
	for _, r := range out.Rallies {
		byNumber[r.Number] = r
	}
	r45 := byNumber[45]
	if r45.Reason != rallyReasonAce || r45.Attack != "quick" || r45.Winner != "away" {
		t.Fatalf("ball 45 must be the away serve ace with recorded quick instruction: %+v", r45)
	}
	for _, r := range out.Rallies {
		if r.Scout == nil {
			continue
		}
		for _, n := range r.Scout.BasedOn {
			if n == 45 {
				t.Fatalf("ace ball 45 must never be cited as scout evidence at ball %d", r.Number)
			}
			if n >= r.Number {
				t.Fatalf("trace at ball %d cites future ball %d", r.Number, n)
			}
		}
	}
	s45 := r45.Scout
	if s45 == nil || s45.Role != scoutRoleBlock || s45.Tactic != "commit" || s45.Focus != "quick" {
		t.Fatalf("ball 45 decision was fixed before the serve from prior real balls: %+v", s45)
	}
	if !reflect.DeepEqual(s45.BasedOn, []int{38, 41, 43, 44}) {
		t.Fatalf("ball 45 basis wrong: %v", s45.BasedOn)
	}
	// Ball 9: three real quicks observed but slot-2 blocker 青 (46) unqualified.
	s9 := byNumber[9].Scout
	if s9 == nil || s9.Tactic != "read" || s9.Ready || s9.ObservedFocus != "quick" {
		t.Fatalf("ball 9 personnel fallback wrong: %+v", s9)
	}
	// Ball 27: rotation brings 丘 (70) into slot 2 -> genuine commit.
	s27 := byNumber[27].Scout
	if s27 == nil || s27.Tactic != "commit" || !s27.Ready || s27.Focus != "quick" {
		t.Fatalf("ball 27 ready commit expected: %+v", s27)
	}
}

// TestScoutWingSwitchFixtureNarrative verifies re-focus after the home team
// switches to sustained wing attacks: ball 13 sees wing repeated but the
// current slot-2 blocker (岚, 60) is unqualified -> read; ball 15 with 丘 (70)
// in slot 2 switches the emphasis to wing and calls spread (扩边).
func TestScoutWingSwitchFixtureNarrative(t *testing.T) {
	req := scoutLoadRequest(t, "scout_wing_switch_request.json")
	out, err := run(req)
	if err != nil {
		t.Fatal(err)
	}
	byNumber := map[int]Rally{}
	for _, r := range out.Rallies {
		byNumber[r.Number] = r
	}
	s13 := byNumber[13].Scout
	if s13 == nil || s13.ObservedFocus != "wing" || s13.Tactic != "read" || s13.Ready {
		t.Fatalf("ball 13 wing pattern with weak blocker should re-select read: %+v", s13)
	}
	s15 := byNumber[15].Scout
	if s15 == nil || s15.Role != scoutRoleBlock || s15.ObservedFocus != "wing" || s15.Focus != "wing" ||
		s15.Tactic != "spread" || !s15.Ready {
		t.Fatalf("ball 15 must re-focus to ready spread-wing: %+v", s15)
	}
	if !reflect.DeepEqual(s15.BasedOn, []int{7, 10, 12, 13}) {
		t.Fatalf("ball 15 window basis wrong: %v", s15.BasedOn)
	}
	if s15.BlockerGrade < 0.70 || !strings.Contains(s15.BlockerName, "丘") {
		t.Fatalf("ball 15 blocker descriptor wrong: %s %.2f", s15.BlockerName, s15.BlockerGrade)
	}
	// The spread tactic must actually raise wing block relative to read in the
	// scout formula, while the committed-quick world keeps wing looser.
	if m := newMatch(req); m.block("read", "spread", "wing", false) <= m.block("read", "read", "wing", false) {
		t.Fatal("spread must strengthen away wing block")
	}
}
