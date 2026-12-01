package workbench

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// serveGeomEps is the metre tolerance used for line/edge inclusion. Court
// lines and reach-rectangle edges always count as reached/in bounds; the
// tolerance only absorbs floating point noise from decimal inputs.
const serveGeomEps = 1e-9

// finiteFloat reports whether v is neither NaN nor infinity.
func finiteFloat(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Vec2 is a point or offset in the serve plane, measured in metres. X runs
// along one pair of court edges, Y along the other; every rectangle used by
// the planner has edges parallel to the court sidelines/baselines.
type Vec2 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func (v Vec2) add(o Vec2) Vec2 { return Vec2{X: v.X + o.X, Y: v.Y + o.Y} }

func (v Vec2) finite() bool { return finiteFloat(v.X) && finiteFloat(v.Y) }

// Box is an axis-aligned rectangle. Boundaries belong to the rectangle: a
// landing on a court line is in bounds and a point on a reach rectangle edge
// is reachable.
type Box struct {
	MinX float64 `json:"minX"`
	MinY float64 `json:"minY"`
	MaxX float64 `json:"maxX"`
	MaxY float64 `json:"maxY"`
}

func (b Box) normalized() Box {
	return Box{
		MinX: math.Min(b.MinX, b.MaxX),
		MinY: math.Min(b.MinY, b.MaxY),
		MaxX: math.Max(b.MinX, b.MaxX),
		MaxY: math.Max(b.MinY, b.MaxY),
	}
}

func (b Box) valid() bool {
	b = b.normalized()
	return b.MaxX-b.MinX > serveGeomEps && b.MaxY-b.MinY > serveGeomEps &&
		finiteFloat(b.MinX) && finiteFloat(b.MinY) &&
		finiteFloat(b.MaxX) && finiteFloat(b.MaxY)
}

// contains reports whether p is inside or exactly on the edge of b.
func (b Box) contains(p Vec2) bool {
	b = b.normalized()
	return p.X >= b.MinX-serveGeomEps && p.X <= b.MaxX+serveGeomEps &&
		p.Y >= b.MinY-serveGeomEps && p.Y <= b.MaxY+serveGeomEps
}

// onEdge reports whether p lies on one of b's four edges.
func (b Box) onEdge(p Vec2) bool {
	b = b.normalized()
	if !b.contains(p) {
		return false
	}
	return math.Abs(p.X-b.MinX) <= serveGeomEps || math.Abs(p.X-b.MaxX) <= serveGeomEps ||
		math.Abs(p.Y-b.MinY) <= serveGeomEps || math.Abs(p.Y-b.MaxY) <= serveGeomEps
}

// AimArea is the coach's allowed aiming region. Exactly one of Point,
// Segment or Rect is used according to Kind.
type AimArea struct {
	Kind  string `json:"kind"`            // "point" | "segment" | "rect"
	Point *Vec2  `json:"point,omitempty"` // manual exact aim / single point
	From  *Vec2  `json:"from,omitempty"`  // segment start
	To    *Vec2  `json:"to,omitempty"`    // segment end
	Rect  *Box   `json:"rect,omitempty"`  // aim rectangle
}

const (
	aimKindPoint   = "point"
	aimKindSegment = "segment"
	aimKindRect    = "rect"
)

func (a AimArea) validate() error {
	switch a.Kind {
	case aimKindPoint:
		if a.Point == nil || !a.Point.finite() {
			return fmt.Errorf("瞄点区域需要一个有效 point")
		}
	case aimKindSegment:
		if a.From == nil || a.To == nil || !a.From.finite() || !a.To.finite() {
			return fmt.Errorf("线段瞄区需要 from 与 to")
		}
		if math.Abs(a.From.X-a.To.X) > serveGeomEps && math.Abs(a.From.Y-a.To.Y) > serveGeomEps {
			return fmt.Errorf("线段瞄区必须平行于场地边线或底线（两端 x 相同或 y 相同）")
		}
	case aimKindRect:
		if a.Rect == nil || !a.Rect.valid() {
			return fmt.Errorf("矩形瞄区需要有效 rect（边沿平行于场线）")
		}
	default:
		return fmt.Errorf("瞄区 kind 必须是 point、segment 或 rect")
	}
	return nil
}

// OffsetDraw is one equiprobable two-dimensional landing offset. Equal
// offsets may appear as separate entries (they then count repeatedly) or be
// compressed with Count. Count defaults to one occurrence.
type OffsetDraw struct {
	DX    float64 `json:"dx"`
	DY    float64 `json:"dy"`
	Count int     `json:"count,omitempty"`
}

func (o OffsetDraw) vec() Vec2 { return Vec2{X: o.DX, Y: o.DY} }

func (o OffsetDraw) multiplicity() int {
	if o.Count <= 0 {
		return 1
	}
	return o.Count
}

func (o OffsetDraw) validate() error {
	if !finiteFloat(o.DX) || !finiteFloat(o.DY) {
		return fmt.Errorf("偏移必须是有限坐标")
	}
	if o.Count < 0 || o.Count > 1_000_000 {
		return fmt.Errorf("偏移出现次数 count 必须在 1–1000000 之间")
	}
	return nil
}

// ReceiverZone is the collection of reachable rectangles drawn for one of the
// two receivers currently on court. Primary marks the formation's designated
// main receiver (原主接); the other player is the neighbouring teammate.
type ReceiverZone struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Slot    int    `json:"slot,omitempty"` // court slot number 1–6 when known
	Primary bool   `json:"primary,omitempty"`
	Rects   []Box  `json:"rects"`
}

func (z ReceiverZone) validate(index int) error {
	if len(z.Rects) == 0 {
		return fmt.Errorf("接发人 %d（%s）至少需要一块接发矩形", index+1, z.displayName())
	}
	for j, r := range z.Rects {
		if !r.valid() {
			return fmt.Errorf("接发人 %s 的第 %d 块矩形无效", z.displayName(), j+1)
		}
	}
	return nil
}

func (z ReceiverZone) displayName() string {
	if z.Name != "" {
		return z.Name
	}
	if z.ID != "" {
		return z.ID
	}
	return "接发人"
}

// ServerContext identifies the current server for deterministic offset
// generation and roster-aware verification. The planning geometry itself
// never depends on receiver identity.
type ServerContext struct {
	Side     string  `json:"side"` // "home" or "away"
	Index    int     `json:"index"`
	Name     string  `json:"name"`
	Slot     int     `json:"slot"`
	Fatigue  int     `json:"fatigue"`
	Serve    int     `json:"serve"`
	Pressure float64 `json:"pressure,omitempty"`
}

// ServePlanRequest is the coach's aim-analysis request. Offsets is the listed
// equiprobable sample set for the current server; when empty, OffsetCount
// deterministic offsets are generated from Seed/Server with a dedicated RNG
// that never touches the formal match sampling stream.
type ServePlanRequest struct {
	Seed         int64          `json:"seed,omitempty"`
	Server       *ServerContext `json:"server,omitempty"`
	Court        Box            `json:"court"`
	Aim          AimArea        `json:"aim"`
	MaxOut       int            `json:"maxOutOfBounds"`
	Offsets      []OffsetDraw   `json:"offsets,omitempty"`
	OffsetCount  int            `json:"offsetCount,omitempty"`
	OffsetSpread *Vec2          `json:"offsetSpread,omitempty"`
	Receivers    []ReceiverZone `json:"receivers"`
}

const (
	serveMaxOffsetEntries = 500
	serveMaxRectsTotal    = 60
	serveMaxCandidates    = 200_000
)

func (r ServePlanRequest) validate() ([]OffsetDraw, []ReceiverZone, error) {
	if !r.Court.valid() {
		return nil, nil, fmt.Errorf("球场矩形 court 无效（坐标需为有限值且宽高为正）")
	}
	if err := r.Aim.validate(); err != nil {
		return nil, nil, err
	}
	if r.MaxOut < 0 {
		return nil, nil, fmt.Errorf("容许出界颗数 maxOutOfBounds 不能为负")
	}
	if len(r.Receivers) == 0 || len(r.Receivers) > 2 {
		return nil, nil, fmt.Errorf("接发方需要当时在场的两名接发队员（receivers 长度为 1 或 2）")
	}
	rectTotal := 0
	for i, z := range r.Receivers {
		if err := z.validate(i); err != nil {
			return nil, nil, err
		}
		rectTotal += len(z.Rects)
	}
	if rectTotal > serveMaxRectsTotal {
		return nil, nil, fmt.Errorf("接发矩形总数最多 %d 块", serveMaxRectsTotal)
	}
	receivers := normalizeReceivers(r.Receivers)

	offsets := r.Offsets
	if len(offsets) == 0 {
		if r.OffsetCount <= 0 || r.OffsetCount > serveMaxOffsetEntries {
			return nil, nil, fmt.Errorf("请提供 offsets 列表，或用 offsetCount（1–%d）生成等可能偏移", serveMaxOffsetEntries)
		}
		spread := Vec2{X: 1, Y: 1}
		if r.OffsetSpread != nil {
			spread = *r.OffsetSpread
			if !spread.finite() || spread.X < 0 || spread.Y < 0 {
				return nil, nil, fmt.Errorf("offsetSpread 必须是非负有限坐标")
			}
		}
		offsets = generateServeOffsets(r.Seed, r.Server, r.OffsetCount, spread)
	}
	if len(offsets) > serveMaxOffsetEntries {
		return nil, nil, fmt.Errorf("偏移列表最多 %d 项（相同偏移请用 count 合并）", serveMaxOffsetEntries)
	}
	for _, o := range offsets {
		if err := o.validate(); err != nil {
			return nil, nil, err
		}
	}
	return offsets, receivers, nil
}

func normalizeReceivers(in []ReceiverZone) []ReceiverZone {
	out := make([]ReceiverZone, len(in))
	copy(out, in)
	primarySet := false
	for i := range out {
		if out[i].ID == "" {
			out[i].ID = fmt.Sprintf("receiver-%d", i)
		}
		if out[i].Name == "" {
			out[i].Name = fmt.Sprintf("接发人%d", i+1)
		}
		if out[i].Primary {
			if primarySet {
				out[i].Primary = false
			} else {
				primarySet = true
			}
		}
	}
	if !primarySet && len(out) > 0 {
		out[0].Primary = true
	}
	return out
}

func primaryReceiverIndex(receivers []ReceiverZone) int {
	for i, z := range receivers {
		if z.Primary {
			return i
		}
	}
	return 0
}

// Serve outcome categories used in replay records.
const (
	ServeResultOut    = "out"    // 出界：直接给接发方一分
	ServeResultMissed = "missed" // 界内无人可接：漏接
	ServeResultAttack = "attack" // 被接起：进入一攻
)

// ReceiverAssignment records who actually took a ball and under which rule.
type ReceiverAssignment struct {
	ReceiverIndex int    `json:"receiverIndex"`
	ID            string `json:"id"`
	Name          string `json:"name"`
	Slot          int    `json:"slot,omitempty"`
	Role          string `json:"role"` // "primary" 原主接 | "backup" 邻近队友
	RectIndex     int    `json:"rectIndex"`
	OnEdge        bool   `json:"onEdge"`
	BothCovered   bool   `json:"bothCovered"`
	BackupCover   bool   `json:"backupCover"`
}

// ServeBallResult is the settlement of one offset draw at a chosen aim.
type ServeBallResult struct {
	Index       int                 `json:"index"`
	Count       int                 `json:"count"`
	Offset      Vec2                `json:"offset"`
	Aim         Vec2                `json:"aim"`
	Landing     Vec2                `json:"landing"`
	InBounds    bool                `json:"inBounds"`
	OnCourtLine bool                `json:"onCourtLine"`
	Outcome     string              `json:"outcome"`
	Receiver    *ReceiverAssignment `json:"receiver,omitempty"`
}

// ServeCounts are multiplicity-weighted totals for one aim evaluation.
type ServeCounts struct {
	Total    int `json:"total"`
	Out      int `json:"out"`
	Missed   int `json:"missed"`
	Received int `json:"received"`
}

// AimEvaluation is the full per-ball settlement for one concrete aim point.
type AimEvaluation struct {
	Aim    Vec2              `json:"aim"`
	Counts ServeCounts       `json:"counts"`
	Balls  []ServeBallResult `json:"balls"`
}

// classifyLanding applies the court/line/receiver rules to one landing.
func classifyLanding(court Box, receivers []ReceiverZone, landing Vec2) ServeBallResult {
	ball := ServeBallResult{Landing: landing}
	if !court.contains(landing) {
		ball.InBounds = false
		ball.OnCourtLine = false
		ball.Outcome = ServeResultOut
		return ball
	}
	ball.InBounds = true
	ball.OnCourtLine = court.onEdge(landing)

	type coverHit struct {
		receiver int
		rect     int
		onEdge   bool
	}
	var covers []coverHit
	for ri, rz := range receivers {
		for k, rect := range rz.Rects {
			if rect.contains(landing) {
				covers = append(covers, coverHit{ri, k, rect.onEdge(landing)})
			}
		}
	}
	if len(covers) == 0 {
		ball.Outcome = ServeResultMissed
		return ball
	}

	primary := primaryReceiverIndex(receivers)
	coveringPlayers := map[int]bool{}
	for _, c := range covers {
		coveringPlayers[c.receiver] = true
	}
	both := len(coveringPlayers) > 1
	edgeFor := func(receiver int, first coverHit) bool {
		if first.onEdge {
			return true
		}
		for _, c := range covers {
			if c.receiver == receiver && c.onEdge {
				return true
			}
		}
		return false
	}

	chosen := covers[0]
	role := "backup"
	backupCover := true
	for _, c := range covers {
		if c.receiver == primary {
			chosen = c
			role = "primary"
			backupCover = false
			break
		}
	}
	ball.Receiver = &ReceiverAssignment{
		ReceiverIndex: chosen.receiver,
		ID:            receivers[chosen.receiver].ID,
		Name:          receivers[chosen.receiver].Name,
		Slot:          receivers[chosen.receiver].Slot,
		Role:          role,
		RectIndex:     chosen.rect,
		OnEdge:        edgeFor(chosen.receiver, chosen),
		BothCovered:   both,
		BackupCover:   backupCover,
	}
	ball.Outcome = ServeResultAttack
	return ball
}

// EvaluateServeAim settles every offset draw at the given aim. It is a pure
// function: no RNG or match state is touched.
func EvaluateServeAim(court Box, receivers []ReceiverZone, offsets []OffsetDraw, aim Vec2) AimEvaluation {
	receivers = normalizeReceivers(receivers)
	ev := AimEvaluation{Aim: aim, Balls: make([]ServeBallResult, 0, len(offsets))}
	for i, o := range offsets {
		ball := classifyLanding(court, receivers, aim.add(o.vec()))
		ball.Index = i
		ball.Count = o.multiplicity()
		ball.Offset = o.vec()
		ball.Aim = aim
		ev.Balls = append(ev.Balls, ball)
		n := ball.Count
		ev.Counts.Total += n
		switch ball.Outcome {
		case ServeResultOut:
			ev.Counts.Out += n
		case ServeResultMissed:
			ev.Counts.Missed += n
		default:
			ev.Counts.Received += n
		}
	}
	return ev
}

// ServePlanResult is the constrained optimisation answer.
type ServePlanResult struct {
	Feasible            bool           `json:"feasible"`
	MaxOutOfBounds      int            `json:"maxOutOfBounds"`
	MinimumOutOfBounds  int            `json:"minimumOutOfBounds"`
	CandidatesEvaluated int            `json:"candidatesEvaluated"`
	Best                *AimEvaluation `json:"best,omitempty"`
	Manual              *AimEvaluation `json:"manual,omitempty"`
	Closest             *AimEvaluation `json:"closest,omitempty"`
	Message             string         `json:"message"`
}

// SolveServePlan enumerates the arrangement candidates of the aim area and
// returns one deterministic optimal aim: first maximise multiplicity-weighted
// in-bounds unreachable balls (漏接), then minimise out-of-bounds, then take
// the lexicographically smallest aim coordinate. Ties therefore always yield
// the same single answer.
func SolveServePlan(req ServePlanRequest) (*ServePlanResult, error) {
	offsets, receivers, err := req.validate()
	if err != nil {
		return nil, err
	}
	area := req.Aim

	candidates := aimCandidates(area, req.Court, receivers, offsets)
	if len(candidates) == 0 {
		return nil, fmt.Errorf("瞄区没有可评估的瞄点")
	}
	if len(candidates) > serveMaxCandidates {
		return nil, fmt.Errorf("候选瞄点过多（%d），请减少偏移项或接发矩形", len(candidates))
	}

	evaluations := make([]AimEvaluation, 0, len(candidates))
	minOut := math.MaxInt
	for _, aim := range candidates {
		ev := EvaluateServeAim(req.Court, receivers, offsets, aim)
		evaluations = append(evaluations, ev)
		if ev.Counts.Out < minOut {
			minOut = ev.Counts.Out
		}
	}

	result := &ServePlanResult{
		Feasible:            false,
		MaxOutOfBounds:      req.MaxOut,
		MinimumOutOfBounds:  minOut,
		CandidatesEvaluated: len(evaluations),
	}

	if area.Kind == aimKindPoint {
		ev := EvaluateServeAim(req.Court, receivers, offsets, *area.Point)
		result.Manual = &ev
		if ev.Counts.Out <= req.MaxOut {
			result.Feasible = true
			best := ev
			result.Best = &best
			result.Message = fmt.Sprintf("手动瞄点 (%.3f, %.3f) 符合零容忍限制：漏接 %d 颗、出界 %d 颗、接起 %d 颗。",
				ev.Aim.X, ev.Aim.Y, ev.Counts.Missed, ev.Counts.Out, ev.Counts.Received)
		} else {
			result.Message = fmt.Sprintf("手动瞄点 (%.3f, %.3f) 有 %d 颗偏移球出界，超过容许的 %d 颗；该瞄点漏接 %d 颗。",
				ev.Aim.X, ev.Aim.Y, ev.Counts.Out, req.MaxOut, ev.Counts.Missed)
		}
		return result, nil
	}

	var feasibleBest *AimEvaluation
	var closest *AimEvaluation
	for i := range evaluations {
		ev := evaluations[i]
		if ev.Counts.Out <= req.MaxOut {
			if feasibleBest == nil || planRankBetter(ev, *feasibleBest) {
				cp := ev
				feasibleBest = &cp
			}
		}
		if closest == nil || closestRankBetter(ev, *closest) {
			cp := ev
			closest = &cp
		}
	}

	if feasibleBest != nil {
		result.Feasible = true
		result.Best = feasibleBest
		result.Message = fmt.Sprintf("最优瞄点 (%.3f, %.3f)：%d 颗偏移球界内无人可接（漏接），%d 颗出界（上限 %d），%d 颗被接起。",
			feasibleBest.Aim.X, feasibleBest.Aim.Y, feasibleBest.Counts.Missed,
			feasibleBest.Counts.Out, req.MaxOut, feasibleBest.Counts.Received)
		return result, nil
	}

	result.Closest = closest
	result.Message = fmt.Sprintf("在该瞄区内找不到满足出界上限 %d 颗的瞄点：区内最少仍有 %d 颗出界（最接近的瞄点 (%.3f, %.3f) 为 %d 颗出界、%d 颗漏接）。把容许出界数提高到至少 %d 颗后即可选出合格瞄点。",
		req.MaxOut, minOut, closest.Aim.X, closest.Aim.Y, closest.Counts.Out, closest.Counts.Missed, minOut)
	return result, nil
}

// planRankBetter defines the deterministic tie-break among feasible aims:
// more misses first, then fewer outs, then lexicographically smaller aim.
func planRankBetter(candidate, current AimEvaluation) bool {
	if candidate.Counts.Missed != current.Counts.Missed {
		return candidate.Counts.Missed > current.Counts.Missed
	}
	if candidate.Counts.Out != current.Counts.Out {
		return candidate.Counts.Out < current.Counts.Out
	}
	if math.Abs(candidate.Aim.X-current.Aim.X) > serveGeomEps {
		return candidate.Aim.X < current.Aim.X
	}
	return candidate.Aim.Y < current.Aim.Y
}

// closestRankBetter ranks infeasible candidates by how close they are to the
// constraint: fewer outs, then more misses, then smaller coordinates.
func closestRankBetter(candidate, current AimEvaluation) bool {
	if candidate.Counts.Out != current.Counts.Out {
		return candidate.Counts.Out < current.Counts.Out
	}
	if candidate.Counts.Missed != current.Counts.Missed {
		return candidate.Counts.Missed > current.Counts.Missed
	}
	if math.Abs(candidate.Aim.X-current.Aim.X) > serveGeomEps {
		return candidate.Aim.X < current.Aim.X
	}
	return candidate.Aim.Y < current.Aim.Y
}

// aimCandidates builds the exact finite candidate set for an axis-aligned aim
// area. Classification only changes across aim lines where aim+offset crosses
// a court or receiver edge; we evaluate every such critical coordinate as an
// exact boundary point and the midpoint of every constant cell, so inclusive
// edge rules and domain-endpoint cases are both covered.
func aimCandidates(area AimArea, court Box, receivers []ReceiverZone, offsets []OffsetDraw) []Vec2 {
	boxes := []Box{court}
	for _, z := range receivers {
		boxes = append(boxes, z.Rects...)
	}
	xCritical := criticalAimCoordinates(boxes, offsets, true)
	yCritical := criticalAimCoordinates(boxes, offsets, false)

	switch area.Kind {
	case aimKindPoint:
		return []Vec2{*area.Point}
	case aimKindSegment:
		horizontal := math.Abs(area.From.Y-area.To.Y) <= serveGeomEps
		if horizontal {
			coords := axisCandidates(area.From.X, area.To.X, xCritical)
			y := area.From.Y
			out := make([]Vec2, 0, len(coords))
			for _, x := range coords {
				out = append(out, Vec2{X: x, Y: y})
			}
			return out
		}
		coords := axisCandidates(area.From.Y, area.To.Y, yCritical)
		x := area.From.X
		out := make([]Vec2, 0, len(coords))
		for _, y := range coords {
			out = append(out, Vec2{X: x, Y: y})
		}
		return out
	case aimKindRect:
		xs := axisCandidates(area.Rect.MinX, area.Rect.MaxX, xCritical)
		ys := axisCandidates(area.Rect.MinY, area.Rect.MaxY, yCritical)
		out := make([]Vec2, 0, len(xs)*len(ys))
		for _, y := range ys {
			for _, x := range xs {
				out = append(out, Vec2{X: x, Y: y})
			}
		}
		return out
	}
	return nil
}

// criticalAimCoordinates returns aim-axis coordinates at which a landing
// crosses any box edge: for an x edge b the aim x is b-offset.DX.
func criticalAimCoordinates(boxes []Box, offsets []OffsetDraw, xAxis bool) []float64 {
	seen := map[float64]bool{}
	var coords []float64
	add := func(v float64) {
		if math.IsNaN(v) {
			return
		}
		// Canonicalise near-equal values produced by decimal arithmetic.
		for c := range seen {
			if math.Abs(c-v) <= serveGeomEps {
				return
			}
		}
		seen[v] = true
		coords = append(coords, v)
	}
	for _, b := range boxes {
		for _, o := range offsets {
			if xAxis {
				add(b.MinX - o.DX)
				add(b.MaxX - o.DX)
			} else {
				add(b.MinY - o.DY)
				add(b.MaxY - o.DY)
			}
		}
	}
	sort.Float64s(coords)
	return coords
}

// axisCandidates returns sorted exact breakpoints inside [lo, hi] (the domain
// endpoints always included) plus one midpoint for every consecutive pair.
func axisCandidates(lo, hi float64, critical []float64) []float64 {
	if lo > hi {
		lo, hi = hi, lo
	}
	breaks := []float64{lo, hi}
	for _, c := range critical {
		if c >= lo-serveGeomEps && c <= hi+serveGeomEps {
			c = math.Max(lo, math.Min(hi, c))
			breaks = append(breaks, c)
		}
	}
	sort.Float64s(breaks)
	unique := make([]float64, 0, len(breaks))
	for _, v := range breaks {
		if len(unique) == 0 || math.Abs(v-unique[len(unique)-1]) > serveGeomEps {
			unique = append(unique, v)
		} else {
			// Keep the domain endpoint value when it is effectively equal.
			unique[len(unique)-1] = (unique[len(unique)-1] + v) / 2
		}
	}
	candidates := make([]float64, 0, 2*len(unique)-1)
	for i, v := range unique {
		candidates = append(candidates, v)
		if i+1 < len(unique) {
			candidates = append(candidates, (v+unique[i+1])/2)
		}
	}
	sort.Float64s(candidates)
	// Midpoints can theoretically sit within eps of a breakpoint after the
	// averaging dedup; drop exact duplicates only.
	out := candidates[:0]
	for _, v := range candidates {
		if len(out) == 0 || v != out[len(out)-1] {
			out = append(out, v)
		}
	}
	return out
}

// splitmix64 combines seed and server context into a deterministic RNG seed.
func serveDrawSeed(seed int64, ctx *ServerContext) int64 {
	h := uint64(seed) ^ 0x9e3779b97f4a7c15
	mix := func(v uint64) {
		v += 0x9e3779b97f4a7c15
		v = (v ^ (v >> 30)) * 0xbf58476d1ce4e5b9
		v = (v ^ (v >> 27)) * 0x94d049bb133111eb
		v ^= v >> 31
		h ^= v + 0x9e3779b97f4a7c15 + (h << 6) + (h >> 2)
	}
	if ctx != nil {
		if ctx.Side == "away" {
			mix(0x51ed)
		} else {
			mix(0x48e0)
		}
		mix(uint64(ctx.Index))
		mix(uint64(ctx.Slot))
		mix(uint64(ctx.Fatigue))
		mix(uint64(ctx.Serve))
	}
	return int64(h)
}

// generateServeOffsets builds n deterministic, equally probable 2D offsets in
// the box [-spread, +spread]. It uses a private rand source so advisor
// exploration never advances the formal match RNG.
func generateServeOffsets(seed int64, ctx *ServerContext, n int, spread Vec2) []OffsetDraw {
	r := rand.New(rand.NewSource(serveDrawSeed(seed, ctx)))
	out := make([]OffsetDraw, n)
	for i := range out {
		out[i] = OffsetDraw{
			DX: (r.Float64()*2 - 1) * spread.X,
			DY: (r.Float64()*2 - 1) * spread.Y,
		}
	}
	return out
}

// TextbookServeRequest returns the worked scenario from the task brief:
// along an in-court line x∈[0,6] is in bounds, receiver strips cover
// [0,2] and [4,6], the aim segment is [1,5], and the three equally likely
// offsets move x by -1/0/+1. The 2D scene uses full-height strips so the
// slice behaviour is exact. Variant "sideline" restricts the aim to the left
// court edge x=0; any other value returns the main segment scenario.
func TextbookServeRequest(variant string) ServePlanRequest {
	court := Box{MinX: 0, MinY: 0, MaxX: 6, MaxY: 6}
	primary := ReceiverZone{
		ID: "textbook-primary", Name: "主接（0–2 米区）", Slot: 4, Primary: true,
		Rects: []Box{{MinX: 0, MinY: 0, MaxX: 2, MaxY: 6}},
	}
	backup := ReceiverZone{
		ID: "textbook-backup", Name: "邻接队友（4–6 米区）", Slot: 5,
		Rects: []Box{{MinX: 4, MinY: 0, MaxX: 6, MaxY: 6}},
	}
	offsets := []OffsetDraw{{DX: -1, DY: 0}, {DX: 0, DY: 0}, {DX: 1, DY: 0}}
	if variant == "sideline" {
		return ServePlanRequest{
			Seed:      20261201,
			Court:     court,
			Aim:       AimArea{Kind: aimKindSegment, From: &Vec2{X: 0, Y: 0}, To: &Vec2{X: 0, Y: 6}},
			MaxOut:    0,
			Offsets:   offsets,
			Receivers: []ReceiverZone{primary, backup},
		}
	}
	return ServePlanRequest{
		Seed:      20261201,
		Court:     court,
		Aim:       AimArea{Kind: aimKindSegment, From: &Vec2{X: 1, Y: 3}, To: &Vec2{X: 5, Y: 3}},
		MaxOut:    0,
		Offsets:   offsets,
		Receivers: []ReceiverZone{primary, backup},
	}
}
