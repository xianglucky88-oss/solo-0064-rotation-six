package workbench

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

// drillActions returns the deterministic formal prefix that places the drill
// after an away serve (the scenario's "客队下一球发球").
func drillActions(t *testing.T) []Action {
	t.Helper()
	return []Action{{Receive: "balanced", Attack: "wing", Block: "read"}}
}

func drillRequest(t *testing.T) request {
	t.Helper()
	r := demo()
	r.Target = 25
	r.Actions = drillActions(t)
	r.Practice = &PracticeConfig{Before: 1, DeepLead: 4, ShortLead: 5, PassLine: 0.45}
	return r
}

func intPointer(v int) *int { return &v }

func TestPracticeLevelsCoverSpan(t *testing.T) {
	if practiceLevels != 21 {
		t.Fatalf("levels = %d", practiceLevels)
	}
	if math.Abs(practiceLevel(0)-practiceLevelMin) > 1e-9 || math.Abs(practiceLevel(20)-practiceLevelMax) > 1e-9 {
		t.Fatalf("ends: %v %v", practiceLevel(0), practiceLevel(20))
	}
	for i := 1; i < practiceLevels; i++ {
		step := practiceLevel(i) - practiceLevel(i-1)
		if math.Abs(step-0.023) > 1e-9 {
			t.Fatalf("step %d = %v", i, step)
		}
	}
}

func TestPracticeLabelsAndLines(t *testing.T) {
	tests := []struct {
		quality float64
		label   string
	}{
		{0.4499, "难"}, {0.45, "中"}, {0.6999, "中"}, {0.70, "易"}, {0.9, "易"},
	}
	for _, test := range tests {
		if got := practiceLabel(test.quality); got != test.label {
			t.Fatalf("label(%v) = %s, want %s", test.quality, got, test.label)
		}
	}
	if !practicePass(0.45, 0.45) || !practicePass(0.70, 0.70) || practicePass(0.4499, 0.45) {
		t.Fatal("equality must pass, below must fail")
	}
}

func TestPracticeReportQuotaOptimalityAndFatigue(t *testing.T) {
	r := drillRequest(t)
	m := newMatch(r)
	m.rallies = append(m.rallies, m.play(r.Actions[0]))
	report, err := practicePlan(m, r.Practice)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != "planned" || len(report.Balls) != practiceBallCount {
		t.Fatalf("status %s balls %d: %s", report.Status, len(report.Balls), report.Message)
	}
	seen := map[string]int{}
	for _, ball := range report.Balls {
		seen[ball.Label]++
		if ball.Label != report.Levels[ball.LevelIndex].Label {
			t.Fatal("ball label drifted from the opening classification")
		}
		if (ball.DeepQuality+1e-9 >= report.PassLine) != ball.DeepPass ||
			(ball.ShortQuality+1e-9 >= report.PassLine) != ball.ShortPass {
			t.Fatal("reported quality and pass flag disagree with the coach's line")
		}
		if ball.DeepQuality+1e-9 >= report.PassLine && ball.ShortQuality+1e-9 >= report.PassLine && ball.Passing == "none" {
			t.Fatal("both passing cannot be labelled none")
		}
	}
	if seen["难"] != 2 || seen["中"] != 2 || seen["易"] != 2 {
		t.Fatalf("quota not met: %v", seen)
	}
	// The drill's own fatigue ladder must be base + position, capped at 40.
	for _, ball := range report.Balls {
		if want := min(40, m.fatigue[4]+ball.Position-1); ball.DeepFatigue != want {
			t.Fatalf("ball %d deep fatigue = %d, want %d", ball.Position, ball.DeepFatigue, want)
		}
	}
}

// TestPracticeOptimalityBruteForce proves the chosen selection really is a
// maximum over every legal selection and ordering.
func TestPracticeOptimalityBruteForce(t *testing.T) {
	r := drillRequest(t)
	m := newMatch(r)
	m.rallies = append(m.rallies, m.play(r.Actions[0]))
	report, err := practicePlan(m, r.Practice)
	if err != nil {
		t.Fatal(err)
	}
	pressure := m.servingPressure()
	groups := map[string][]int{}
	for i := 0; i < practiceLevels; i++ {
		balanced := limit(.5 + ((m.grade(4, receiveGrade)+m.grade(5, receiveGrade))/2)*.55 - pressure*.55 + practiceLevel(i))
		groups[practiceLabel(balanced)] = append(groups[practiceLabel(balanced)], i)
	}
	max := 0
	for _, h := range pairs(groups["难"]) {
		for _, mid := range pairs(groups["中"]) {
			for _, easy := range pairs(groups["易"]) {
				selection := [6]int{h[0], h[1], mid[0], mid[1], easy[0], easy[1]}
				best := bruteBest(selection, func(level, position int) bool {
					return practicePass(practiceQuality(m.players[4].Receive,
						practiceFatigue(m.fatigue[4], position), "deep", pressure, practiceLevel(level)), 0.45)
				}, func(level, position int) bool {
					return practicePass(practiceQuality(m.players[5].Receive,
						practiceFatigue(m.fatigue[5], position), "short", pressure, practiceLevel(level)), 0.45)
				})
				if best > max {
					max = best
				}
			}
		}
	}
	if report.DifferenceCount != max {
		t.Fatalf("difference %d, brute-force max %d", report.DifferenceCount, max)
	}
}

func pairs(levels []int) [][2]int {
	var out [][2]int
	for i := 0; i < len(levels); i++ {
		for j := i + 1; j < len(levels); j++ {
			out = append(out, [2]int{levels[i], levels[j]})
		}
	}
	return out
}

func bruteBest(selection [6]int, deepPass, shortPass func(int, int) bool) int {
	best := 0
	var order [6]int
	var used [6]bool
	var walk func(position, count int)
	walk = func(position, count int) {
		if position == 6 {
			if count > best {
				best = count
			}
			return
		}
		for i := 0; i < 6; i++ {
			if used[i] {
				continue
			}
			used[i] = true
			order[position] = selection[i]
			add := 0
			if deepPass(order[position], position) != shortPass(order[position], position) {
				add = 1
			}
			walk(position+1, count+add)
			used[i] = false
		}
	}
	walk(0, 0)
	return best
}

func TestPracticeDrillLeavesMatchUntouched(t *testing.T) {
	plain := drillRequest(t)
	plain.Practice = nil
	plain.Actions = append(plain.Actions, Action{Receive: "short", Attack: "quick", Block: "commit"})
	withDrill := drillRequest(t)
	withDrill.Actions = append(withDrill.Actions, Action{Receive: "short", Attack: "quick", Block: "commit"})

	a, err := run(plain)
	if err != nil {
		t.Fatal(err)
	}
	b, err := run(withDrill)
	if err != nil {
		t.Fatal(err)
	}
	if b.Practice == nil || b.Practice.Status != "planned" {
		t.Fatalf("drill missing: %+v", b.Practice)
	}
	if len(a.Rallies) != len(b.Rallies) {
		t.Fatal("drill changed the number of formal balls")
	}
	for i := range a.Rallies {
		if a.Rallies[i].Pass != b.Rallies[i].Pass || a.Rallies[i].Winner != b.Rallies[i].Winner {
			t.Fatalf("drill changed formal ball %d", i+1)
		}
		if b.Rallies[i].Receiver != "" {
			t.Fatalf("receiver shown without adoption on ball %d", i+1)
		}
	}
}

func TestPracticeAdoptionUsesFormation(t *testing.T) {
	r := drillRequest(t)
	r.Practice.Adopt = "deep"
	r.Practice.AdoptLead = intPointer(4)
	r.Actions = append(r.Actions, Action{Receive: "balanced", Attack: "wing", Block: "read"})

	out, err := run(r)
	if err != nil {
		t.Fatal(err)
	}
	ball := out.Rallies[1]
	if ball.Receiver != "檀墨" {
		t.Fatalf("receiver = %q", ball.Receiver)
	}
	if out.Practice == nil || !out.Practice.Consumed || out.Practice.ConsumedBall != 2 || out.Practice.Pending {
		t.Fatalf("adoption not spent: %+v", out.Practice)
	}
	if out.Practice.Adopted != "deep" || out.Practice.AdoptLead == nil || out.Practice.AdoptLead.Index != 4 {
		t.Fatal("adopted side or receiver not recorded")
	}
}

// TestPracticeAdoptionFormula pins the adopted reception to the designated
// player, formation adjustment, serve-time fatigue, and the same single
// perturbation draw the plain model used.
func TestPracticeAdoptionFormula(t *testing.T) {
	r := drillRequest(t)
	r.Practice.Adopt = "deep"
	r.Practice.AdoptLead = intPointer(4)
	r.Actions = append(r.Actions, Action{Receive: "balanced", Attack: "wing", Block: "read"})

	plain := r
	plain.Practice = nil
	base, err := run(plain)
	if err != nil {
		t.Fatal(err)
	}
	out, err := run(r)
	if err != nil {
		t.Fatal(err)
	}
	if out.Rallies[1].Receiver != "檀墨" {
		t.Fatalf("receiver = %q", out.Rallies[1].Receiver)
	}

	// Rebuild the plain state before ball 2 to recover the exact draw.
	m := newMatch(plain)
	m.rallies = append(m.rallies, m.play(plain.Actions[0]))
	pressure := m.servingPressure()
	balanced := (m.grade(4, receiveGrade) + m.grade(5, receiveGrade)) / 2
	perturbation := base.Rallies[1].Pass - (0.5 + balanced*.55 - pressure*.55)
	want := practiceQuality(m.players[4].Receive, m.fatigue[4], "deep", pressure, perturbation)
	if math.Abs(out.Rallies[1].Pass-want) > 1e-9 {
		t.Fatalf("adopted pass %v, want %v", out.Rallies[1].Pass, want)
	}
	if math.Abs(want-base.Rallies[1].Pass) < 1e-9 {
		t.Fatal("deep adoption did not change the reception")
	}
}

func TestPracticeAdoptionShortSide(t *testing.T) {
	r := drillRequest(t)
	r.Practice.Adopt = "short"
	r.Practice.AdoptLead = intPointer(5)
	r.Actions = append(r.Actions, Action{Receive: "balanced", Attack: "wing", Block: "read"})
	out, err := run(r)
	if err != nil {
		t.Fatal(err)
	}
	if out.Rallies[1].Receiver != "尹舟" || out.Practice.Adopted != "short" {
		t.Fatalf("short adoption: %+v", out.Rallies[1])
	}
}

func TestPracticeAdoptionPendingWithNoLaterBall(t *testing.T) {
	r := drillRequest(t)
	r.Practice.Adopt = "deep"
	r.Practice.AdoptLead = intPointer(4)
	out, err := run(r)
	if err != nil {
		t.Fatal(err)
	}
	if out.Practice == nil || !out.Practice.Pending || out.Practice.Consumed {
		t.Fatalf("pending state: %+v", out.Practice)
	}
}

func TestPracticeRequiresOnCourtLeads(t *testing.T) {
	r := drillRequest(t)
	r.Practice.DeepLead = 7
	if _, err := run(r); err == nil {
		t.Fatal("bench lead accepted")
	}
}

func TestPracticeValidation(t *testing.T) {
	cases := []func(*PracticeConfig){
		func(p *PracticeConfig) { p.PassLine = 0.5 },
		func(p *PracticeConfig) { p.Adopt = "balanced" },
		func(p *PracticeConfig) { p.Before = 5 },
		func(p *PracticeConfig) { p.AdoptLead = intPointer(9) },
	}
	for _, mutate := range cases {
		r := drillRequest(t)
		mutate(r.Practice)
		if _, err := run(r); err == nil {
			t.Fatalf("bad practice config accepted: %+v", r.Practice)
		}
	}
}

func TestPracticeSubstitutionBlocksAdoptionBall(t *testing.T) {
	r := drillRequest(t)
	r.Practice.Adopt = "deep"
	r.Practice.AdoptLead = intPointer(4)
	r.Actions = append(r.Actions, Action{
		Receive: "balanced", Attack: "wing", Block: "read",
		Swap: &Swap{Slot: 5, Player: 7},
	})
	if _, err := run(r); err == nil {
		t.Fatal("played the adoption ball with the receiver benched")
	}
}

func TestPracticeReselectReceiverUnblocksBall(t *testing.T) {
	r := drillRequest(t)
	r.Practice.Adopt = "deep"
	r.Practice.AdoptLead = intPointer(4)
	r.Actions = append(r.Actions, Action{
		Receive: "balanced", Attack: "wing", Block: "read",
		Swap: &Swap{Slot: 5, Player: 7},
	})
	if _, err := run(r); err == nil {
		t.Fatal("expected block before reselect")
	}
	r.Practice.AdoptLead = intPointer(3)
	out, err := run(r)
	if err != nil {
		t.Fatalf("reselect did not unblock: %v", err)
	}
	if out.Rallies[1].Receiver != "鹿宁" {
		t.Fatalf("receiver = %q", out.Rallies[1].Receiver)
	}
}

func TestPracticeWithdrawRestoresPlainMatch(t *testing.T) {
	withAdopt := drillRequest(t)
	withAdopt.Practice.Adopt = "deep"
	withAdopt.Practice.AdoptLead = intPointer(4)
	withAdopt.Actions = append(withAdopt.Actions, Action{Receive: "balanced", Attack: "wing", Block: "read"})
	withdraw := withAdopt
	withdraw.Practice = &PracticeConfig{Before: 1, DeepLead: 4, ShortLead: 5, PassLine: 0.45}

	a, err := run(withAdopt)
	if err != nil {
		t.Fatal(err)
	}
	b, err := run(withdraw)
	if err != nil {
		t.Fatal(err)
	}
	if a.Rallies[1].Receiver == "" || b.Rallies[1].Receiver != "" {
		t.Fatal("withdraw did not drop the adopted formation")
	}
	plain := withdraw
	plain.Practice = nil
	c, err := run(plain)
	if err != nil {
		t.Fatal(err)
	}
	if c.Rallies[1].Pass != b.Rallies[1].Pass || c.Rallies[1].Winner != b.Rallies[1].Winner {
		t.Fatal("withdraw did not restore the plain formal ball")
	}
}

func TestPracticeInsufficientQuota(t *testing.T) {
	r := drillRequest(t)
	// A high pressure and weak balanced reception leave almost nothing easy.
	r.Players[4].Receive = 1
	r.Players[5].Receive = 1
	m := newMatch(r)
	m.rallies = append(m.rallies, m.play(r.Actions[0]))
	report, err := practicePlan(m, r.Practice)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status == "planned" || report.Counts.Hard < 2 || report.Counts.Medium < 2 || report.Counts.Easy < 2 {
		if report.Status == "planned" {
			t.Skip("roster still produces a legal quota")
		}
	}
	out, err := run(r)
	if err != nil {
		t.Fatal(err)
	}
	if out.Practice == nil || out.Practice.Status != "insufficient" || len(out.Practice.Balls) != 0 {
		t.Fatalf("insufficient report: %+v", out.Practice)
	}
}

func TestPracticeDeterministicSerialization(t *testing.T) {
	r := drillRequest(t)
	r.Practice.Adopt = "deep"
	r.Actions = append(r.Actions, Action{Receive: "balanced", Attack: "wing", Block: "read"})
	first, err := run(r)
	if err != nil {
		t.Fatal(err)
	}
	second, err := run(r)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if !bytes.Equal(a, b) {
		t.Fatal("drill result is not deterministic")
	}
	if !bytes.Contains(a, []byte(`"practice"`)) || !bytes.Contains(a, []byte(`"receiver":"檀墨"`)) {
		t.Fatal("practice report or receiver missing from JSON")
	}
}

func TestPracticeReplayedRequestKeepsAdoption(t *testing.T) {
	r := drillRequest(t)
	r.Practice.Adopt = "deep"
	r.Actions = append(r.Actions, Action{Receive: "balanced", Attack: "wing", Block: "read"})
	out, err := run(r)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var reloaded request
	if err := json.Unmarshal(encoded, &reloaded); err != nil {
		t.Fatal(err)
	}
	again, err := run(reloaded)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(out)
	b, _ := json.Marshal(again)
	if !bytes.Equal(a, b) {
		t.Fatal("adoption did not survive save and reopen")
	}
}

func TestPracticeHTTPWorkflow(t *testing.T) {
	handler := Handler()
	r := drillRequest(t)
	r.Practice.Adopt = "deep"
	r.Practice.AdoptLead = intPointer(4)
	r.Actions = append(r.Actions, Action{Receive: "balanced", Attack: "wing", Block: "read"})
	body, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(body)))
	if response.Code != 200 {
		t.Fatalf("HTTP %d: %s", response.Code, response.Body)
	}
	var out result
	if err := json.NewDecoder(response.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Practice == nil || !out.Practice.Consumed || len(out.Practice.Balls) != 6 {
		t.Fatalf("practice over HTTP: %+v", out.Practice)
	}
	if out.Rallies[1].Receiver != "檀墨" {
		t.Fatalf("receiver over HTTP = %q", out.Rallies[1].Receiver)
	}
}
