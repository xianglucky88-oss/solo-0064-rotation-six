package walltrain

import "math"

// Scenario 描述当前训练馆与本回合前的固定设置。
type Scenario struct {
	// LeftWall/RightWall 是两侧墙的横坐标（米）。
	LeftWall  float64 `json:"leftWall"`
	RightWall float64 `json:"rightWall"`
	// NetMouth 是两根标志杆之间的网口横向范围，两端可用。
	NetMouth [2]float64 `json:"netMouth"`
	// Release 是出手点（己方半场 y<0）。
	Release Point `json:"release"`
	// WallEnabled 选择借墙时哪些侧墙允许使用。
	WallEnabled map[string]bool `json:"wallEnabled"`
	// Segment 是该侧墙在己方半场的有效段，按距网距离（正数米）记上下界，含两端。
	LeftSegment  [2]float64 `json:"leftSegment"`
	RightSegment [2]float64 `json:"rightSegment"`
	// Blockers 是各拦网人在网口的横向覆盖范围，边缘也算覆盖。
	Blockers []Blocker `json:"blockers"`
	// Targets 是教练圈出的可接受落区，只有画出的地方算目标。
	Targets []Target `json:"targets"`
}

// Blocker 是一名拦网人的网口横向覆盖 [Low,High]。
type Blocker struct {
	Name string  `json:"name"`
	Low  float64 `json:"low"`
	High float64 `json:"high"`
}

// Mode 是线路类型。
type Mode string

const (
	ModeDirect Mode = "direct"
	ModeLeft   Mode = "left"
	ModeRight  Mode = "right"
)

// Route 是一条确定的出手线路。
type Route struct {
	Mode      Mode     `json:"mode"`
	Landing   Point    `json:"landing"`
	WallHit   *Point   `json:"wallHit,omitempty"`
	CrossX    float64  `json:"crossX"`
	BlockedBy []string `json:"blockedBy"`
	Legal     bool     `json:"legal"`
	Reason    string   `json:"reason,omitempty"`
}

// std 把馆坐标横坐标换算成“左墙 0、右墙 W”的标准坐标。
func (s Scenario) std(x float64) float64 { return x - s.LeftWall }

func (s Scenario) width() float64 { return s.RightWall - s.LeftWall }

// crossingX 计算球在网面 y=0 处的横向位置（馆坐标）。
// 直攻走出手点到落点的直线；借墙走等角反射，用对墙镜像后的直线求碰墙点，
// 但镜像线在网面的位置是实际过网点的镜像，需再反射回真实坐标。
func crossingX(s Scenario, mode Mode, landing Point) float64 {
	w := s.width()
	u0 := s.std(s.Release.X)
	ul := s.std(landing.X)
	y0, yl := s.Release.Y, landing.Y
	var m, uw float64
	switch mode {
	case ModeDirect:
		m = ul
	case ModeLeft:
		m, uw = -ul, 0
	default:
		m, uw = 2*w-ul, w
	}
	mirrorCross := (u0*yl - m*y0) / (yl - y0)
	real := mirrorCross
	if mode != ModeDirect {
		real = 2*uw - mirrorCross
	}
	return s.LeftWall + real
}

// wallHitPoint 计算借墙线路在所选侧墙上的碰点（馆坐标）。
func wallHitPoint(s Scenario, mode Mode, landing Point) Point {
	w := s.width()
	x0 := s.std(s.Release.X)
	xl := s.std(landing.X)
	xw, xm := 0.0, -xl
	if mode == ModeRight {
		xw, xm = w, 2*w-xl
	}
	t := (xw - x0) / (xm - x0)
	wallY := s.Release.Y + t*(landing.Y-s.Release.Y)
	return Point{X: s.LeftWall + xw, Y: wallY}
}

func effectiveSegment(s Scenario, mode Mode) [2]float64 {
	if mode == ModeRight {
		return s.RightSegment
	}
	return s.LeftSegment
}

// stdTargets 把落区顶点换算到标准横坐标。
func stdTargets(s Scenario) []Target {
	out := make([]Target, len(s.Targets))
	for i, t := range s.Targets {
		out[i] = Target{Kind: t.Kind, Points: make([]Point, len(t.Points))}
		for j, p := range t.Points {
			out[i].Points[j] = Point{X: s.std(p.X), Y: p.Y}
		}
	}
	return out
}

// fBounds 返回该线路下“镜像过网横坐标 f”对应的网口开区间 (B1,B2)。
// 直攻 f 即真实过网位置；借墙的真实位置是 f 关于所选墙的镜像。
func fBounds(s Scenario, mode Mode) (float64, float64) {
	w := s.width()
	low := s.std(s.NetMouth[0])
	high := s.std(s.NetMouth[1])
	switch mode {
	case ModeLeft: // 真实 uc=-f，low<-f<high
		return -high, -low
	case ModeRight: // 真实 uc=2W-f
		return 2*w - high, 2*w - low
	default:
		return low, high
	}
}

// routePlanes 生成一条线路对落点 (u,y) 的全部线性半平面约束（标准横坐标）。
//
// 记出手点 (u0,y0)，y0<0；落点 (u,y)，y>0。直攻镜像点即 (u,y)，
// 借左墙镜像点为 (-u,y)，借右墙镜像点为 (2W-u,y)。统一记镜像横坐标
// 为 m = k-sv*u（直攻 k=0,sv=-1；借左 k=0,sv=1；借右 k=2W,sv=1）。
// 镜像线在网面的横坐标 f=(u0*y-m*y0)/(y-y0)，分母 D=y-y0>0。
func routePlanes(s Scenario, mode Mode) []halfPlane {
	w := s.width()
	u0 := s.std(s.Release.X)
	y0 := s.Release.Y
	k, sv := 0.0, 1.0
	if mode == ModeDirect {
		sv = -1.0 // m = u
	}
	if mode == ModeRight {
		k = 2 * w
	}
	var planes []halfPlane
	// 网口标志杆：B1 < f < B2（严格，标志杆本身不可穿越）。
	b1, b2 := fBounds(s, mode)
	// f > B1：sv*y0*u + (u0-B1)*y + (B1-k)*y0 > 0，halfPlane 的 c 取该常数的相反数。
	planes = append(planes, halfPlane{sv * y0, u0 - b1, -(b1 - k) * y0, true})
	// f < B2：-sv*y0*u + (b2-u0)*y + (k-b2)*y0 > 0。
	planes = append(planes, halfPlane{-sv * y0, b2 - u0, (b2 - k) * y0, true})

	if mode != ModeDirect {
		// 碰墙点：镜像直线与墙 u=uw（左 0、右 W）相交。
		uw := 0.0
		if mode == ModeRight {
			uw = w
		}
		// t=(uw-u0)/(m-u0)，wallY=y0+t*(y-y0)。
		// 借墙必须在己方半场碰墙：wallY<0，且距网 d=-wallY 落在有效段 [dLo,dHi]。
		seg := effectiveSegment(s, mode)
		dLo, dHi := seg[0], seg[1]
		// 令 num=uw-u0，den=m-u0=k-sv*u-u0，几何上 num/den>0（碰墙在出手之后）。
		// wallY = (y0*den + num*(y-y0))/den。
		// wallY<0 等价 num*[y0*den+num*(y-y0)] < 0（乘 num*den>0）。
		num := uw - u0
		// den = (k-u0) - sv*u
		// 展开 num*y0*((k-u0)-sv*u) + num*num*(y-y0) < 0
		a := -num * y0 * sv
		b := num * num
		c := num*y0*(k-u0) - num*num*y0                      // 常数项，不等式左边 a*u+b*y-c<0，转 a*u+b*y < c
		planes = append(planes, halfPlane{-a, -b, -c, true}) // -a*u-b*y > -c
		// -dHi <= wallY <= -dLo，含两端。wallY+d 的符号约束，乘 num*den>0：
		// num*[y0*den+num*(y-y0)] + d*num*den，记展开后为 aa*u+bb*y+constant。
		expand := func(d float64) (aa, bb, constant float64) {
			aa = num * (y0 + d) * (-sv)
			bb = num * num
			constant = num*(y0+d)*(k-u0) - num*num*y0
			return
		}
		// wallY >= -dHi 即 wallY+dHi >= 0：aa*u+bb*y >= -constant。
		aa, bb, constant := expand(dHi)
		planes = append(planes, halfPlane{aa, bb, -constant, false})
		// wallY <= -dLo 即 wallY+dLo <= 0：整体取负，aa*u+bb*y <= -constant。
		aa, bb, constant = expand(dLo)
		planes = append(planes, halfPlane{-aa, -bb, constant, false})
	}
	return planes
}

// crossPlane 生成“真实过网点严格落在 bound 一侧”的约束，bound 用馆坐标给出。
func crossPlane(s Scenario, mode Mode, bound float64, below bool) halfPlane {
	u0 := s.std(s.Release.X)
	y0 := s.Release.Y
	w := s.width()
	k, sv := 0.0, 1.0
	if mode == ModeDirect {
		sv = -1.0
	}
	if mode == ModeRight {
		k = 2 * w
	}
	fb := mirrorBound(s, mode, s.std(bound))
	// f > fb：sv*y0*u + (u0-fb)*y + (fb-k)*y0 > 0。
	above := halfPlane{sv * y0, u0 - fb, -(fb - k) * y0, true}
	// f < fb：-sv*y0*u + (fb-u0)*y + (k-fb)*y0 > 0。
	belowPlane := halfPlane{-sv * y0, fb - u0, (fb - k) * y0, true}
	// 左墙模式真实过网位置与 f 方向相反，需交换上下侧。
	if mode == ModeLeft {
		below = !below
	}
	if below {
		return belowPlane
	}
	return above
}

// mirrorBound 把真实过网位置的边界换算成镜像横坐标 f 的边界。
func mirrorBound(s Scenario, mode Mode, b float64) float64 {
	switch mode {
	case ModeLeft:
		return -b
	case ModeRight:
		return 2*s.width() - b
	default:
		return b
	}
}

// mergedBlockers 合并相互接触或重叠的覆盖区间，按横坐标排序。
func mergedBlockers(s Scenario) [][2]float64 {
	type iv struct{ lo, hi float64 }
	raw := make([]iv, len(s.Blockers))
	for i, b := range s.Blockers {
		raw[i] = iv{b.Low, b.High}
	}
	for i := 1; i < len(raw); i++ {
		for j := i; j > 0 && raw[j-1].lo > raw[j].lo; j-- {
			raw[j-1], raw[j] = raw[j], raw[j-1]
		}
	}
	var merged [][2]float64
	for _, v := range raw {
		if len(merged) == 0 || v.lo > merged[len(merged)-1][1]+looseEps {
			merged = append(merged, [2]float64{v.lo, v.hi})
		} else if v.hi > merged[len(merged)-1][1] {
			merged[len(merged)-1][1] = v.hi
		}
	}
	return merged
}

// safeIntervals 返回网口上未被任何拦网人覆盖的开放区间（与标志杆范围取交）。
// 拦网边缘算覆盖，所以安全区间两端都是严格的。
func safeIntervals(s Scenario) [][2]float64 {
	lo, hi := s.NetMouth[0], s.NetMouth[1]
	var safe [][2]float64
	cursor := lo
	for _, m := range mergedBlockers(s) {
		if m[1] <= lo || m[0] >= hi {
			continue
		}
		left := max(lo, m[0])
		right := min(hi, m[1])
		if left > cursor+looseEps {
			safe = append(safe, [2]float64{cursor, left})
		}
		cursor = max(cursor, right)
	}
	if cursor < hi-looseEps {
		safe = append(safe, [2]float64{cursor, hi})
	}
	return safe
}

func modeAvailable(s Scenario, mode Mode) bool {
	if mode == ModeDirect {
		return true
	}
	side := "left"
	if mode == ModeRight {
		side = "right"
	}
	return s.WallEnabled[side]
}

// Search 在指定线路类型（为空则按直攻、借左、借右顺序）里找一条
// 避开所有拦网人、且能打到某个已画落区的线路。
func Search(s Scenario, modes []Mode) (Route, bool) {
	if len(modes) == 0 {
		modes = []Mode{ModeDirect, ModeLeft, ModeRight}
	}
	targets := stdTargets(s)
	for _, mode := range modes {
		if !modeAvailable(s, mode) {
			continue
		}
		base := routePlanes(s, mode)
		for _, interval := range safeIntervals(s) {
			planes := append(append([]halfPlane(nil), base...),
				crossPlane(s, mode, interval[0], false), // uc > 下界
				crossPlane(s, mode, interval[1], true))  // uc < 上界
			for _, t := range targets {
				if landingStd, ok := targetFeasible(t, planes); ok {
					landing := Point{X: s.LeftWall + landingStd.X, Y: landingStd.Y}
					return evaluate(s, mode, landing), true
				}
			}
		}
	}
	return Route{}, false
}

// evaluate 复算一条已确定线路的合法性与拦网情况。
func evaluate(s Scenario, mode Mode, landing Point) Route {
	r := Route{Mode: mode, Landing: landing, Legal: true}
	if mode != ModeDirect {
		if !modeAvailable(s, mode) {
			r.Legal = false
			r.Reason = "该侧墙已停用"
		} else {
			hit := wallHitPoint(s, mode, landing)
			r.WallHit = &hit
			seg := effectiveSegment(s, mode)
			dist := -hit.Y
			if hit.Y >= -eps {
				r.Legal = false
				r.Reason = "碰墙点不在己方半场"
			} else if dist < seg[0]-looseEps || dist > seg[1]+looseEps {
				r.Legal = false
				r.Reason = "碰墙点超出侧墙有效段"
			}
		}
	}
	r.CrossX = crossingX(s, mode, landing)
	if r.CrossX <= s.NetMouth[0]+eps || r.CrossX >= s.NetMouth[1]-eps {
		r.Legal = false
		if r.Reason == "" {
			r.Reason = "球没有从两根标志杆之间过网"
		}
	}
	if !insideAnyTarget(s, landing) {
		r.Legal = false
		if r.Reason == "" {
			r.Reason = "落点不在教练画出的落区内"
		}
	}
	for _, b := range s.Blockers {
		if r.CrossX >= b.Low-eps && r.CrossX <= b.High+eps {
			r.BlockedBy = append(r.BlockedBy, b.Name)
		}
	}
	if len(r.BlockedBy) > 0 && r.Reason == "" {
		r.Legal = false
		r.Reason = "过网点被拦网覆盖"
	}
	return r
}

func insideAnyTarget(s Scenario, p Point) bool {
	for _, t := range s.Targets {
		if t.contains(p) {
			return true
		}
	}
	return false
}

// Evaluate 供外部（HTTP/测试）调用的线路复算。
func Evaluate(s Scenario, mode Mode, landing Point) Route {
	return evaluate(s, mode, landing)
}

func abs(x float64) float64 { return math.Abs(x) }
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
