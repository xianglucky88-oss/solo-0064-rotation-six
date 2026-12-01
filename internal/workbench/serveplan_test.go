package workbench

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func textbookOffsets() []OffsetDraw {
	return []OffsetDraw{{DX: -1, DY: 0}, {DX: 0, DY: 0}, {DX: 1, DY: 0}}
}

func textbookReceivers() []ReceiverZone {
	return []ReceiverZone{
		{ID: "a", Name: "主接", Slot: 4, Primary: true, Rects: []Box{{MinX: 0, MinY: 0, MaxX: 2, MaxY: 6}}},
		{ID: "b", Name: "邻接", Slot: 5, Rects: []Box{{MinX: 4, MinY: 0, MaxX: 6, MaxY: 6}}},
	}
}

// TestTextbookMainExample reproduces the brief's numbers exactly: aim segment
// 1..5, offsets -1/0/+1, zero allowed outs. The canonical tie-break returns
// 2.5 m with two missed balls.
func TestTextbookMainExample(t *testing.T) {
	req := TextbookServeRequest("main")
	out, err := SolveServePlan(req)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Feasible || out.Best == nil {
		t.Fatalf("expected feasible plan: %s", out.Message)
	}
	c := out.Best.Counts
	if c.Total != 3 || c.Out != 0 || c.Missed != 2 || c.Received != 1 {
		t.Fatalf("counts = %+v, want total3 out0 missed2 received1", c)
	}
	if absFloat(out.Best.Aim.X-2.5) > 1e-9 || absFloat(out.Best.Aim.Y-3) > 1e-9 {
		t.Fatalf("chosen aim = %+v, want (2.5, 3)", out.Best.Aim)
	}
	// The two missed landings must be the gap points 2.5 and 3.5.
	var misses []float64
	for _, b := range out.Best.Balls {
		if b.Outcome == ServeResultMissed {
			misses = append(misses, b.Landing.X)
		}
	}
	if len(misses) != 2 || misses[0] != 2.5 || misses[1] != 3.5 {
		t.Fatalf("missed landings = %v", misses)
	}
}

// TestTextbookAimThreeEdgeContrast checks the brief's contrast: aiming at
// exactly 3 m gives one miss; the other two balls touch receiver-zone edges.
func TestTextbookAimThreeEdgeContrast(t *testing.T) {
	ev := EvaluateServeAim(
		Box{MinX: 0, MinY: 0, MaxX: 6, MaxY: 6},
		textbookReceivers(), textbookOffsets(), Vec2{X: 3, Y: 3})
	if ev.Counts.Missed != 1 || ev.Counts.Received != 2 || ev.Counts.Out != 0 {
		t.Fatalf("aim 3 counts = %+v", ev.Counts)
	}
	byLanding := map[float64]ServeBallResult{}
	for _, b := range ev.Balls {
		byLanding[b.Landing.X] = b
	}
	left := byLanding[2]
	right := byLanding[4]
	middle := byLanding[3]
	if left.Outcome != ServeResultAttack || left.Receiver == nil ||
		left.Receiver.Role != "primary" || !left.Receiver.OnEdge {
		t.Fatalf("landing 2 must touch primary edge: %+v", left)
	}
	if right.Outcome != ServeResultAttack || right.Receiver == nil ||
		right.Receiver.Role != "backup" || !right.Receiver.OnEdge {
		t.Fatalf("landing 4 must touch backup edge: %+v", right)
	}
	if middle.Outcome != ServeResultMissed {
		t.Fatalf("landing 3 must be the single miss: %+v", middle)
	}
}

// TestTextbookSidelineZeroCapNoAim covers the brief's left-sideline variant:
// with zero tolerated outs no aim qualifies; allowing one out makes it
// selectable with exactly one out and zero misses.
func TestTextbookSidelineZeroCapNoAim(t *testing.T) {
	req := TextbookServeRequest("sideline")
	out, err := SolveServePlan(req)
	if err != nil {
		t.Fatal(err)
	}
	if out.Feasible {
		t.Fatalf("cap 0 on left sideline must be infeasible: %+v", out.Best.Counts)
	}
	if out.MinimumOutOfBounds != 1 {
		t.Fatalf("minimum out = %d, want 1", out.MinimumOutOfBounds)
	}
	if out.Closest == nil || out.Closest.Counts.Out != 1 {
		t.Fatalf("closest evaluation = %+v", out.Closest)
	}

	req.MaxOut = 1
	out, err = SolveServePlan(req)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Feasible || out.Best == nil {
		t.Fatalf("cap 1 should make the sideline selectable: %s", out.Message)
	}
	if out.Best.Counts.Out != 1 || out.Best.Counts.Missed != 0 {
		t.Fatalf("sideline cap1 counts = %+v", out.Best.Counts)
	}
	if absFloat(out.Best.Aim.X) > 1e-9 {
		t.Fatalf("sideline aim x = %v, want 0", out.Best.Aim.X)
	}
}

// TestLineAndEdgeInclusion verifies court lines and rectangle edges count.
func TestLineAndEdgeInclusion(t *testing.T) {
	court := Box{MinX: 0, MinY: 0, MaxX: 9, MaxY: 18}
	rz := []ReceiverZone{{ID: "p", Name: "主接", Primary: true, Rects: []Box{
		{MinX: 1, MinY: 1, MaxX: 4, MaxY: 4},
	}}}
	// Landing exactly on the court baseline y=0, outside the zone: in bounds
	// and nobody reaches -> missed, but OnCourtLine is true.
	b := classifyLanding(court, rz, Vec2{X: 5, Y: 0})
	if b.Outcome != ServeResultMissed || !b.InBounds || !b.OnCourtLine {
		t.Fatalf("court line handling: %+v", b)
	}
	// Landing exactly on the zone's MaxX edge -> reachable (edge counts).
	b = classifyLanding(court, rz, Vec2{X: 4, Y: 2})
	if b.Outcome != ServeResultAttack || b.Receiver == nil || !b.Receiver.OnEdge {
		t.Fatalf("zone edge handling: %+v", b)
	}
	// Just outside the court -> out.
	b = classifyLanding(court, rz, Vec2{X: 9.0001, Y: 9})
	if b.Outcome != ServeResultOut || b.InBounds {
		t.Fatalf("outside handling: %+v", b)
	}
}

// TestMultiplicityCountsDuplicates verifies equal offsets count per occurrence
// (compressed via Count or repeated entries).
func TestMultiplicityCountsDuplicates(t *testing.T) {
	court := Box{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10}
	rz := []ReceiverZone{{ID: "p", Name: "主接", Primary: true, Rects: []Box{
		{MinX: 0, MinY: 0, MaxX: 2, MaxY: 10},
	}}}
	// Aim x=5 with three compressed entries each occurring twice -> six draws.
	offsets := []OffsetDraw{{DX: 0, DY: 0, Count: 2}, {DX: 0, DY: 0, Count: 2}, {DX: 0, DY: 0, Count: 2}}
	ev := EvaluateServeAim(court, rz, offsets, Vec2{X: 5, Y: 5})
	if ev.Counts.Total != 6 || ev.Counts.Missed != 6 {
		t.Fatalf("weighted counts = %+v, want total6 missed6", ev.Counts)
	}
	// The same multiset expressed as six repeated entries must agree.
	six := []OffsetDraw{{DX: 0, DY: 0}, {DX: 0, DY: 0}, {DX: 0, DY: 0},
		{DX: 0, DY: 0}, {DX: 0, DY: 0}, {DX: 0, DY: 0}}
	ev2 := EvaluateServeAim(court, rz, six, Vec2{X: 5, Y: 5})
	if ev2.Counts != ev.Counts {
		t.Fatalf("multiset representations differ: %+v vs %+v", ev2.Counts, ev.Counts)
	}
}

// TestFormationAssignmentAndBackup covers both-reach -> primary assignment and
// primary-miss/backup-cover -> neighbouring teammate takes it.
func TestFormationAssignmentAndBackup(t *testing.T) {
	court := Box{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10}
	primary := ReceiverZone{ID: "p", Name: "主接", Slot: 4, Primary: true, Rects: []Box{
		{MinX: 0, MinY: 0, MaxX: 5, MaxY: 10}}}
	backup := ReceiverZone{ID: "b", Name: "邻接", Slot: 5, Rects: []Box{
		{MinX: 3, MinY: 0, MaxX: 10, MaxY: 10}}}
	// (4,5) lies in both rectangles: formation sends the primary only.
	both := classifyLanding(court, []ReceiverZone{primary, backup}, Vec2{X: 4, Y: 5})
	if both.Outcome != ServeResultAttack || both.Receiver.Name != "主接" ||
		both.Receiver.Role != "primary" || !both.Receiver.BothCovered || both.Receiver.BackupCover {
		t.Fatalf("overlap assignment: %+v", both.Receiver)
	}
	// (8,5) is outside the primary rect but inside the backup rect.
	onlyBackup := classifyLanding(court, []ReceiverZone{primary, backup}, Vec2{X: 8, Y: 5})
	if onlyBackup.Outcome != ServeResultAttack || onlyBackup.Receiver.Name != "邻接" ||
		onlyBackup.Receiver.Role != "backup" || !onlyBackup.Receiver.BackupCover ||
		onlyBackup.Receiver.BothCovered {
		t.Fatalf("backup fallback: %+v", onlyBackup.Receiver)
	}
}

// TestPointAimEvaluationAndInfeasible reports the manual point even when the
// cap is violated.
func TestPointAimEvaluationAndInfeasible(t *testing.T) {
	req := ServePlanRequest{
		Court:     Box{MinX: 0, MinY: 0, MaxX: 6, MaxY: 6},
		Aim:       AimArea{Kind: "point", Point: &Vec2{X: -1, Y: 3}},
		MaxOut:    0,
		Offsets:   textbookOffsets(),
		Receivers: textbookReceivers(),
	}
	out, err := SolveServePlan(req)
	if err != nil {
		t.Fatal(err)
	}
	if out.Feasible || out.Manual == nil || out.Best != nil {
		t.Fatalf("expected infeasible manual evaluation, got %+v", out)
	}
	// Aim (-1,3) with offsets -1/0/+1 lands at -2/-1/0: two balls are out,
	// the zero-offset ball reaches the left line and the primary strip edge.
	if out.Manual.Counts.Out != 2 || out.Manual.Counts.Received != 1 {
		t.Fatalf("manual aim counts = %+v", out.Manual.Counts)
	}
}

// TestRectAimFindsGapCell verifies a rectangular aim area is searched across
// both axes and returns a feasible maximum-miss aim inside the rectangle.
func TestRectAimFindsGapCell(t *testing.T) {
	req := ServePlanRequest{
		Court:     Box{MinX: 0, MinY: 0, MaxX: 6, MaxY: 6},
		Aim:       AimArea{Kind: "rect", Rect: &Box{MinX: 1, MinY: 0, MaxX: 5, MaxY: 6}},
		MaxOut:    0,
		Offsets:   textbookOffsets(),
		Receivers: textbookReceivers(),
	}
	out, err := SolveServePlan(req)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Feasible || out.Best == nil {
		t.Fatalf("rect plan infeasible: %s", out.Message)
	}
	if out.Best.Counts.Missed != 2 || out.Best.Counts.Out != 0 {
		t.Fatalf("rect best counts = %+v", out.Best.Counts)
	}
	a := out.Best.Aim
	if a.X < 1-1e-9 || a.X > 5+1e-9 || a.Y < 0-1e-9 || a.Y > 6+1e-9 {
		t.Fatalf("aim %+v outside aim rect", a)
	}
}

// TestInvalidRequests covers validation and the strict HTTP 422 path.
func TestInvalidRequests(t *testing.T) {
	bad := []ServePlanRequest{
		{Court: Box{MinX: 0, MinY: 0, MaxX: 1, MaxY: 1}, Aim: AimArea{Kind: "point", Point: &Vec2{}}, MaxOut: 0, Receivers: textbookReceivers()},
		{Court: Box{MinX: 0, MinY: 0, MaxX: 1, MaxY: 1}, Aim: AimArea{Kind: "segment", From: &Vec2{0, 0}, To: &Vec2{1, 1}}, MaxOut: 0, Offsets: textbookOffsets(), Receivers: textbookReceivers()},
		{Court: Box{MinX: 0, MinY: 0, MaxX: 1, MaxY: 1}, Aim: AimArea{Kind: "point", Point: &Vec2{1, 1}}, MaxOut: -1, Offsets: textbookOffsets(), Receivers: textbookReceivers()},
		{Court: Box{MinX: 0, MinY: 0, MaxX: 1, MaxY: 1}, Aim: AimArea{Kind: "point", Point: &Vec2{1, 1}}, MaxOut: 0, Receivers: textbookReceivers()},
		{Court: Box{MinX: 0, MinY: 0, MaxX: 0, MaxY: 1}, Aim: AimArea{Kind: "point", Point: &Vec2{1, 1}}, MaxOut: 0, Offsets: textbookOffsets(), Receivers: textbookReceivers()},
	}
	for i, req := range bad {
		if _, err := SolveServePlan(req); err == nil {
			t.Fatalf("case %d: expected validation error", i)
		}
	}
}

// TestOffsetGenerationDeterministicAndReceiverIndependent checks the advisor
// sample stream is seed/server-keyed and that receiver swaps leave landings
// unchanged at the same aim.
func TestOffsetGenerationDeterministicAndReceiverIndependent(t *testing.T) {
	ctx := &ServerContext{Side: "home", Index: 0, Name: "程越", Slot: 1, Fatigue: 3, Serve: 83}
	a := generateServeOffsets(42, ctx, 24, Vec2{X: 2, Y: 3})
	b := generateServeOffsets(42, ctx, 24, Vec2{X: 2, Y: 3})
	if !bytes.Equal(mustJSON(t, a), mustJSON(t, b)) {
		t.Fatal("offset generation not deterministic")
	}
	c := generateServeOffsets(43, ctx, 24, Vec2{X: 2, Y: 3})
	if bytes.Equal(mustJSON(t, a), mustJSON(t, c)) {
		t.Fatal("different seed produced same offsets")
	}
	landings := func(rz []ReceiverZone) []Vec2 {
		ev := EvaluateServeAim(Box{0, 0, 10, 10}, rz, a, Vec2{X: 5, Y: 5})
		out := make([]Vec2, len(ev.Balls))
		for i, ball := range ev.Balls {
			out[i] = ball.Landing
		}
		return out
	}
	first := landings(textbookReceivers())
	swapped := []ReceiverZone{
		{ID: "x", Name: "替补甲", Primary: true, Rects: []Box{{MinX: 8, MinY: 0, MaxX: 10, MaxY: 10}}},
		{ID: "y", Name: "替补乙", Rects: []Box{{MinX: 0, MinY: 0, MaxX: 2, MaxY: 10}}},
	}
	second := landings(swapped)
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("receiver change altered landing %d: %+v vs %+v", i, first[i], second[i])
		}
	}
}

// TestServeVerificationBothSides checks the two-ball cross-check, including the
// line-touch ball only the neighbouring teammate can receive.
func TestServeVerificationBothSides(t *testing.T) {
	report, err := BuildServeVerification(20261201)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Cases) != 2 {
		t.Fatalf("cases = %d, want 2", len(report.Cases))
	}
	c1, c2 := report.Cases[0], report.Cases[1]
	if c1.ServerSide != "home" || c1.ReceiveSide != "away" {
		t.Fatalf("case1 sides = %s->%s", c1.ServerSide, c1.ReceiveSide)
	}
	b1 := c1.Ball
	if b1.Outcome != ServeResultAttack || !b1.OnCourtLine {
		t.Fatalf("case1 ball = %+v", b1)
	}
	if b1.Receiver == nil || b1.Receiver.Name != "青" || b1.Receiver.Role != "backup" ||
		!b1.Receiver.BackupCover || !b1.Receiver.OnEdge {
		t.Fatalf("case1 receiver = %+v", b1.Receiver)
	}
	if absFloat(b1.Landing.X) > 1e-9 || absFloat(b1.Landing.Y-3) > 1e-9 {
		t.Fatalf("special landing = %+v, want (0,3)", b1.Landing)
	}
	if c1.Pass == nil || c1.Pass.Pass < .03 || c1.Pass.Pass > .97 {
		t.Fatalf("case1 pass detail = %+v", c1.Pass)
	}
	if c2.ServerSide != "away" || c2.ReceiveSide != "home" || c2.Ball.Outcome != ServeResultMissed {
		t.Fatalf("case2 = %+v", c2.Ball)
	}
	// Reproducibility.
	again, err := BuildServeVerification(20261201)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(mustJSON(t, report), mustJSON(t, again)) {
		t.Fatal("verification report not deterministic")
	}
}

// TestServePlanHTTP exercises the new endpoints through the embedded handler.
func TestServePlanHTTP(t *testing.T) {
	handler := Handler()
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	if rec := get("/serve-plan.js"); rec.Code != http.StatusOK || rec.Body.Len() == 0 {
		t.Fatalf("serve-plan.js asset: HTTP %d", rec.Code)
	}
	rec := get("/api/serve-plan/example?variant=sideline")
	if rec.Code != http.StatusOK {
		t.Fatalf("example sideline: HTTP %d %s", rec.Code, rec.Body.String())
	}
	var example ServePlanRequest
	if err := json.Unmarshal(rec.Body.Bytes(), &example); err != nil {
		t.Fatal(err)
	}
	if example.MaxOut != 0 || example.Aim.Kind != "segment" {
		t.Fatalf("example payload = %+v", example)
	}

	body := mustJSON(t, TextbookServeRequest("main"))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/serve-plan", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("serve-plan: HTTP %d %s", rec.Code, rec.Body.String())
	}
	var plan ServePlanResult
	if err := json.Unmarshal(rec.Body.Bytes(), &plan); err != nil {
		t.Fatal(err)
	}
	if !plan.Feasible || plan.Best.Counts.Missed != 2 || plan.Best.Counts.Out != 0 {
		t.Fatalf("HTTP plan = %+v", plan)
	}

	// Unknown fields are rejected like the other JSON endpoints.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/serve-plan",
		bytes.NewBufferString(`{"court":{},"bogus":true}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown field: HTTP %d", rec.Code)
	}

	// Semantic validation failures become 422 (here: negative out cap).
	bad := `{"court":{"minX":0,"minY":0,"maxX":1,"maxY":1},"aim":{"kind":"point","point":{"x":0,"y":0}},"maxOutOfBounds":-1,"offsets":[{"dx":0,"dy":0}],"receivers":[{"name":"a","rects":[{"minX":0,"minY":0,"maxX":1,"maxY":1}]},{"name":"b","rects":[{"minX":0,"minY":0,"maxX":1,"maxY":1}]}]}`
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/serve-plan", bytes.NewBufferString(bad)))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad plan: HTTP %d %s", rec.Code, rec.Body.String())
	}

	rec = get("/api/serve-verify?seed=7")
	if rec.Code != http.StatusOK {
		t.Fatalf("serve-verify: HTTP %d %s", rec.Code, rec.Body.String())
	}
	var report ServeVerifyReport
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Cases) != 2 || report.Cases[0].Ball.Receiver == nil || report.Cases[0].Ball.Receiver.Name != "青" {
		t.Fatalf("verify report = %+v", report)
	}
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// TestBoundaryCriticalPointIsCandidate proves exact critical aims are
// evaluated: with cap 0 the only feasible optimum is the domain endpoint
// where the -1 offset lands exactly on the court line (in bounds).
func TestBoundaryCriticalPointIsCandidate(t *testing.T) {
	req := ServePlanRequest{
		Court:   Box{MinX: 0, MinY: 0, MaxX: 6, MaxY: 6},
		Aim:     AimArea{Kind: "segment", From: &Vec2{X: 0, Y: 3}, To: &Vec2{X: 1, Y: 3}},
		MaxOut:  0,
		Offsets: []OffsetDraw{{DX: -1, DY: 0}, {DX: 0, DY: 0}},
		Receivers: []ReceiverZone{
			{ID: "a", Name: "接发甲", Primary: true, Rects: []Box{{MinX: 0, MinY: 4, MaxX: 2, MaxY: 6}}},
			{ID: "b", Name: "接发乙", Rects: []Box{{MinX: 4, MinY: 4, MaxX: 6, MaxY: 6}}},
		},
	}
	out, err := SolveServePlan(req)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Feasible || out.Best == nil {
		t.Fatalf("boundary aim should be feasible: %s", out.Message)
	}
	if out.Best.Counts.Out != 0 || out.Best.Counts.Missed != 2 {
		t.Fatalf("boundary optimum counts = %+v", out.Best.Counts)
	}
	if absFloat(out.Best.Aim.X-1) > 1e-9 || absFloat(out.Best.Aim.Y-3) > 1e-9 {
		t.Fatalf("chosen aim = %+v, want (1,3)", out.Best.Aim)
	}
}

// TestOptimizerMatchesDenseGrid cross-checks the arrangement solver against an
// independent dense grid scan on fixed scenes.
func TestOptimizerMatchesDenseGrid(t *testing.T) {
	// Textbook segment scene.
	main := TextbookServeRequest("main")
	solved, err := SolveServePlan(main)
	if err != nil {
		t.Fatal(err)
	}
	denseBest := 0
	for i := 0; i <= 4000; i++ {
		a := Vec2{X: 1 + 4*float64(i)/4000, Y: 3}
		ev := EvaluateServeAim(main.Court, main.Receivers, main.Offsets, a)
		if ev.Counts.Out <= main.MaxOut && ev.Counts.Missed > denseBest {
			denseBest = ev.Counts.Missed
		}
	}
	if solved.Best.Counts.Missed != denseBest || denseBest != 2 {
		t.Fatalf("segment: solver %d vs dense %d", solved.Best.Counts.Missed, denseBest)
	}

	// Rect scene with a different geometry: court 18x9 style coordinates.
	rectReq := ServePlanRequest{
		Court:  Box{MinX: 0, MinY: 0, MaxX: 9, MaxY: 18},
		Aim:    AimArea{Kind: "rect", Rect: &Box{MinX: 1, MinY: 2, MaxX: 8, MaxY: 16}},
		MaxOut: 2,
		Offsets: []OffsetDraw{
			{DX: -1.5, DY: -0.5}, {DX: -0.5, DY: 0.8}, {DX: 0.2, DY: -0.3},
			{DX: 0.9, DY: 0.4}, {DX: 1.6, DY: -0.9}, {DX: 0, DY: 0},
		},
		Receivers: []ReceiverZone{
			{ID: "p", Name: "主接", Primary: true, Rects: []Box{
				{MinX: 0, MinY: 9, MaxX: 3.2, MaxY: 18},
				{MinX: 2.5, MinY: 0, MaxX: 5, MaxY: 6},
			}},
			{ID: "b", Name: "邻接", Rects: []Box{
				{MinX: 5.8, MinY: 9, MaxX: 9, MaxY: 18},
				{MinX: 4, MinY: 0, MaxX: 7.5, MaxY: 6},
			}},
		},
	}
	solved2, err := SolveServePlan(rectReq)
	if err != nil {
		t.Fatal(err)
	}
	if !solved2.Feasible {
		t.Fatalf("rect scene should be feasible: %s", solved2.Message)
	}
	denseBest2 := -1
	for ix := 0; ix <= 140; ix++ {
		for iy := 0; iy <= 280; iy++ {
			a := Vec2{X: 1 + 7*float64(ix)/140, Y: 2 + 14*float64(iy)/280}
			ev := EvaluateServeAim(rectReq.Court, rectReq.Receivers, rectReq.Offsets, a)
			if ev.Counts.Out <= rectReq.MaxOut && ev.Counts.Missed > denseBest2 {
				denseBest2 = ev.Counts.Missed
			}
		}
	}
	if solved2.Best.Counts.Missed < denseBest2 {
		t.Fatalf("rect: solver misses %d below dense grid %d", solved2.Best.Counts.Missed, denseBest2)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
