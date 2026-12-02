package workbench

import "math"

// 发球掩护的几何模型。坐标：x 横向，y 纵深（网为 0，接发方一侧为正），z 高度。
// 球从击球到过网再到接球点沿两段线段匀速运动，举手轮廓保持不动。

type vec3 struct{ x, y, z float64 }

func (a vec3) sub(b vec3) vec3      { return vec3{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec3) add(b vec3) vec3      { return vec3{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec3) scale(k float64) vec3 { return vec3{a.x * k, a.y * k, a.z * k} }
func (a vec3) dist(b vec3) float64 {
	d := a.sub(b)
	return math.Hypot(d.x, math.Hypot(d.y, d.z))
}

type ball struct {
	hit, net, land vec3
	tNet, tEnd     float64 // 过网时刻、到达接球点时刻（击球为 0）
}

func (b ball) at(t float64) vec3 {
	if t <= b.tNet {
		return b.hit.add(b.net.sub(b.hit).scale(t / b.tNet))
	}
	return b.net.add(b.land.sub(b.net).scale((t - b.tNet) / (b.tEnd - b.tNet)))
}

// segment 是球的一段匀速直线运动：B(s) = a + s*w，s ∈ [0, dur]，绝对时刻要加 t0。
type segment struct {
	a, w vec3
	t0   float64
	dur  float64
}

func (b ball) segments() [2]segment {
	return [2]segment{
		{b.hit, b.net.sub(b.hit).scale(1 / b.tNet), 0, b.tNet},
		{b.net, b.land.sub(b.net).scale(1 / (b.tEnd - b.tNet)), b.tNet, b.tEnd - b.tNet},
	}
}

// hand 是一只举起的手的轮廓：位于深度 cy 的竖直矩形，宽 2*halfW（横向），高 2*halfH。
type hand struct {
	owner        string
	cx, cy, cz   float64
	halfW, halfH float64
}

// screenSetup 是一次发球掩护判定的完整场景。接球人脚在 (feetX, eyeY)，
// 眼位锁在 (ex, eyeY, eyeZ)，只有 ex 可在 [lo, hi] 内选择。
type screenSetup struct {
	ball     ball
	hands    []hand
	eyeY     float64 // 眼位到网的距离（固定）
	eyeZ     float64 // 眼位高度（固定）
	feetX    float64
	deadline float64 // 及时接球要求的最迟起跑时刻
	lo, hi   float64 // 教练给出的眼位横向范围
}

// blocked 返回在时刻 t 挡住视线的轮廓主人（去重）。只有处在眼睛与球之间的
// 轮廓才算遮挡；轮廓和球同深时不挡；视线擦到轮廓边缘仍算挡住。
func (s *screenSetup) blocked(ex, t float64) []string {
	b := s.ball.at(t)
	owners := []string{}
	for _, h := range s.hands {
		if h.cy <= b.y || h.cy >= s.eyeY {
			continue // 轮廓不在眼睛与球之间
		}
		u := (h.cy - s.eyeY) / (b.y - s.eyeY)
		px := ex + (b.x-ex)*u
		pz := s.eyeZ + (b.z-s.eyeZ)*u
		if px >= h.cx-h.halfW && px <= h.cx+h.halfW && pz >= h.cz-h.halfH && pz <= h.cz+h.halfH {
			if !contains(owners, h.owner) {
				owners = append(owners, h.owner)
			}
		}
	}
	return owners
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// foul 返回击球刻与过网刻各自的遮挡者。两刻都被挡住即掩护犯规，可由不同的人挡住。
func (s *screenSetup) foul(ex float64) (hitBlock, netBlock []string) {
	return s.blocked(ex, 0), s.blocked(ex, s.ball.tNet)
}

// linearHalf 解 c0*s + c1 <= 0，返回 s 的区间。
func linearHalf(c0, c1 float64) (float64, float64, bool) {
	const eps = 1e-12
	if math.Abs(c0) < eps {
		if c1 <= 0 {
			return math.Inf(-1), math.Inf(1), true
		}
		return 0, 0, false
	}
	root := -c1 / c0
	if c0 > 0 {
		return math.Inf(-1), root, true
	}
	return root, math.Inf(1), true
}

// boundaryCoeffs 给出系数，使在遮挡深度内（球比眼浅，分母为负）
// P.coord >= X 等价于 c0*s + c1 <= 0。coord 取 x 或 z 分量。
func boundaryCoeffs(seg segment, eyeC, aC, wC, cy, eyeY, X float64) (c0, c1 float64) {
	c0 = seg.w.y*(eyeC-X) + wC*(cy-eyeY)
	c1 = (eyeC-X)*(seg.a.y-eyeY) + (aC-eyeC)*(cy-eyeY)
	return
}

// coordSpan 求视线在轮廓平面的某坐标落在 [cc-hw, cc+hw] 内的 s 区间。
func coordSpan(seg segment, eyeC, aC, wC, cy, eyeY, cc, hw float64) (float64, float64, bool) {
	c0l, c1l := boundaryCoeffs(seg, eyeC, aC, wC, cy, eyeY, cc-hw)
	lo1, hi1, ok1 := linearHalf(c0l, c1l)
	if !ok1 {
		return 0, 0, false
	}
	c0h, c1h := boundaryCoeffs(seg, eyeC, aC, wC, cy, eyeY, cc+hw)
	lo2, hi2, ok2 := linearHalf(-c0h, -c1h)
	if !ok2 {
		return 0, 0, false
	}
	lo, hi := math.Max(lo1, lo2), math.Min(hi1, hi2)
	if lo > hi {
		return 0, 0, false
	}
	return lo, hi, true
}

// handSpan 求眼位 ex 下单只手在球某段上的遮挡时段（绝对时刻）。
// 球到达轮廓深度（同深）或更深后，该轮廓不再遮挡。
func (s *screenSetup) handSpan(h hand, ex float64, seg segment) (float64, float64, bool) {
	if h.cy >= s.eyeY || seg.w.y <= 1e-9 {
		return 0, 0, false
	}
	sCy := (h.cy - seg.a.y) / seg.w.y // 球到达轮廓深度的时刻
	if sCy <= 0 {
		return 0, 0, false
	}
	xlo, xhi, ok := coordSpan(seg, ex, seg.a.x, seg.w.x, h.cy, s.eyeY, h.cx, h.halfW)
	if !ok {
		return 0, 0, false
	}
	zlo, zhi, ok := coordSpan(seg, s.eyeZ, seg.a.z, seg.w.z, h.cy, s.eyeY, h.cz, h.halfH)
	if !ok {
		return 0, 0, false
	}
	lo := math.Max(math.Max(xlo, zlo), 0)
	hi := math.Min(math.Min(xhi, zhi), math.Min(seg.dur, sCy))
	if lo > hi {
		return 0, 0, false
	}
	return seg.t0 + lo, seg.t0 + hi, true
}

// start 求接球人实际起跑时刻：最早可见时段的起点。击球即被挡住时，从首个
// 遮挡连通段的右边界起跑（擦边刚转为可见也从这一边界起算），后来重遮不重置。
func (s *screenSetup) start(ex float64) float64 {
	if len(s.blocked(ex, 0)) == 0 {
		return 0
	}
	spans := [][2]float64{}
	for _, h := range s.hands {
		for _, seg := range s.ball.segments() {
			if lo, hi, ok := s.handSpan(h, ex, seg); ok {
				spans = append(spans, [2]float64{lo, hi})
			}
		}
	}
	edge := 0.0
	for {
		grown := false
		for _, sp := range spans {
			if sp[0] <= edge+1e-9 && sp[1] > edge {
				edge = sp[1]
				grown = true
			}
		}
		if !grown {
			return edge
		}
	}
}

// validAt 判断眼位 ex 是否既无掩护犯规又能及时接球。
func (s *screenSetup) validAt(ex float64) bool {
	hit, net := s.foul(ex)
	if len(hit) > 0 && len(net) > 0 {
		return false
	}
	return s.start(ex) <= s.deadline+1e-9
}

// refine 在 a、b 之间二分有效性的边界（a 侧有效性为 aValid）。
func (s *screenSetup) refine(a, b float64, aValid bool) float64 {
	for i := 0; i < 50; i++ {
		m := (a + b) / 2
		if s.validAt(m) == aValid {
			a = m
		} else {
			b = m
		}
	}
	return (a + b) / 2
}

// findValid 扫描整个眼位范围，返回所有既无犯规又能及时接球的眼位区间。
// 两端都不可用时，中间很窄的可用范围也能找到。
func (s *screenSetup) findValid() [][2]float64 {
	lo, hi := s.lo, s.hi
	n := 2048
	out := [][2]float64{}
	open := false
	start := lo
	prevX, prevOK := lo, s.validAt(lo)
	if prevOK {
		open = true
	}
	for i := 1; i <= n; i++ {
		x := lo + (hi-lo)*float64(i)/float64(n)
		ok := s.validAt(x)
		switch {
		case ok && !open:
			start = s.refine(prevX, x, false)
			open = true
		case !ok && open:
			out = append(out, [2]float64{start, s.refine(prevX, x, true)})
			open = false
		}
		prevX, prevOK = x, ok
	}
	if open {
		out = append(out, [2]float64{start, hi})
	}
	return out
}

// suggest 请工作台找一个可用眼位：取最宽可用区间的中点。找不到就报告没有。
func (s *screenSetup) suggest() (float64, bool) {
	best, found := [2]float64{}, false
	for _, iv := range s.findValid() {
		if !found || iv[1]-iv[0] > best[1]-best[0] {
			best, found = iv, true
		}
	}
	if !found {
		return 0, false
	}
	return (best[0] + best[1]) / 2, true
}

// lockEye 确定锁定的眼位：手选优先（相对脚的侧倾量换算成横向位置），
// 否则请工作台找，找不到退回给定范围的中点（仍受范围约束）。
func (s *screenSetup) lockEye(manualOffset *float64) float64 {
	if manualOffset != nil {
		return s.feetX + *manualOffset
	}
	if eye, ok := s.suggest(); ok {
		return eye
	}
	return (s.lo + s.hi) / 2
}
