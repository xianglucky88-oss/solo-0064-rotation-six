// Package walltrain 实现借墙一攻训练台：在带侧墙的训练馆俯视图里，
// 按直攻、借左墙、借右墙三种线路搜索避开所有拦网人的落点，并逐球记分。
//
// 几何约定（俯视图，单位米）：
// 左墙横坐标 x=0，右墙横坐标 x=Width；网在 y=0；出手点在己方半场 y<0，
// 落区与落点都在对方半场 y>0。借墙线路在己方半场恰好碰一次所选侧墙，
// 碰墙点必须落在该墙标出的有效段内（含两端），反射为等角反射。
package walltrain

import "math"

const (
	eps      = 1e-12
	looseEps = 1e-6
)

// Point 是俯视图上的一个点。
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func sub(a, b Point) Point     { return Point{a.X - b.X, a.Y - b.Y} }
func cross(a, b Point) float64 { return a.X*b.Y - a.Y*b.X }

func (p Point) eq(q Point) bool {
	d := sub(p, q)
	return d.X*d.X+d.Y*d.Y <= looseEps*looseEps
}

// targetKinds 为落区类型：polygon 直边围成的区域，segment 一条线，point 一个点。
type targetKind string

const (
	zonePolygon targetKind = "polygon"
	zoneSegment targetKind = "segment"
	zonePoint   targetKind = "point"
)

// Target 是教练画出的一个可接受落区。点和线都视为退化区域，
// 边界、整条线段和点本身都可以落球。
type Target struct {
	Kind   targetKind `json:"kind"`
	Points []Point    `json:"points"`
}

func (t Target) vertices() []Point { return t.Points }

func signedArea(ring []Point) float64 {
	twice := 0.0
	for i, p := range ring {
		q := ring[(i+1)%len(ring)]
		twice += cross(p, q)
	}
	return twice / 2
}

// normalizeRing 统一按逆时针返回顶点，调用方需保证环面积非零。
func normalizeRing(ring []Point) []Point {
	out := append([]Point(nil), ring...)
	if signedArea(out) < 0 {
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	}
	return out
}

func pointOnSegment(p, a, b Point) bool {
	ab := sub(b, a)
	length := math.Hypot(ab.X, ab.Y)
	tol := looseEps * max(1, length)
	if abs(cross(ab, sub(p, a))) > tol {
		return false
	}
	return min(a.X, b.X)-tol <= p.X && p.X <= max(a.X, b.X)+tol &&
		min(a.Y, b.Y)-tol <= p.Y && p.Y <= max(a.Y, b.Y)+tol
}

// pointInPolygon 用绕数法判点是否在简单多边形内，边与顶点都算在内。
func pointInPolygon(p Point, ring []Point) bool {
	n := len(ring)
	wind := 0
	for i := 0; i < n; i++ {
		a, b := ring[i], ring[(i+1)%n]
		if pointOnSegment(p, a, b) {
			return true
		}
		if a.Y <= p.Y {
			if b.Y > p.Y && cross(sub(b, a), sub(p, a)) > eps {
				wind++
			}
		} else if b.Y <= p.Y && cross(sub(b, a), sub(p, a)) < -eps {
			wind--
		}
	}
	return wind != 0
}

// contains 判断落区是否包含落点（边界可用）。
func (t Target) contains(p Point) bool {
	switch t.Kind {
	case zonePoint:
		return p.eq(t.Points[0])
	case zoneSegment:
		return pointOnSegment(p, t.Points[0], t.Points[1])
	default:
		return pointInPolygon(p, t.Points)
	}
}

func pointInTriangle(p, a, b, c Point) bool {
	// 三条边同侧（允许落在边上）即在三角形内。
	c1 := cross(sub(b, a), sub(p, a))
	c2 := cross(sub(c, b), sub(p, b))
	c3 := cross(sub(a, c), sub(p, c))
	hasNeg := c1 < -looseEps || c2 < -looseEps || c3 < -looseEps
	hasPos := c1 > looseEps || c2 > looseEps || c3 > looseEps
	return !(hasNeg && hasPos)
}

// triangulate 对简单多边形做耳切三角剖分，返回若干逆时针三角形。
// 共线的退化点保留在边上，不影响后续裁剪。
func triangulate(ring []Point) [][3]Point {
	poly := normalizeRing(ring)
	n := len(poly)
	if n < 3 {
		return nil
	}
	alive := make([]bool, n)
	for i := range poly {
		alive[i] = true
	}
	var tris [][3]Point
	guard := 0
	for count := n; count > 2 && guard < 4*n*n; guard++ {
		earFound := false
		for i := 0; i < n; i++ {
			if !alive[i] {
				continue
			}
			prev := prevAlive(alive, i)
			next := nextAlive(alive, i)
			a, b, c := poly[prev], poly[i], poly[next]
			area := cross(sub(b, a), sub(c, a))
			if area < -looseEps {
				continue // 逆时针多边形里这是凹点
			}
			hit := false
			for k := 0; k < n; k++ {
				if !alive[k] || k == prev || k == i || k == next {
					continue
				}
				if pointInTriangle(poly[k], a, b, c) {
					hit = true
					break
				}
			}
			if hit {
				continue
			}
			if area > looseEps {
				tris = append(tris, [3]Point{a, b, c})
			}
			alive[i] = false
			count--
			earFound = true
			break
		}
		if !earFound {
			// 数值上找不到耳时退化为扇形，保证仍能覆盖该多边形。
			for k := 1; k < count-1; k++ {
				tris = append(tris, [3]Point{poly[0], poly[k], poly[k+1]})
			}
			break
		}
	}
	return tris
}

func prevAlive(alive []bool, i int) int {
	for j := (i - 1 + len(alive)) % len(alive); ; j = (j - 1 + len(alive)) % len(alive) {
		if alive[j] {
			return j
		}
	}
}

func nextAlive(alive []bool, i int) int {
	for j := (i + 1) % len(alive); ; j = (j + 1) % len(alive) {
		if alive[j] {
			return j
		}
	}
}

// halfPlane 表示 a*x+b*y >= c 的半平面。strict 为真时表示严格大于，
// 用于拦网覆盖（手的边缘算覆盖，因此安全侧必须严格避开）和标志杆之间过网。
type halfPlane struct {
	a, b, c float64
	strict  bool
}

func (h halfPlane) value(p Point) float64 { return h.a*p.X + h.b*p.Y - h.c }

func (h halfPlane) inside(p Point) bool {
	v := h.value(p)
	if h.strict {
		// 严格平面：压在拦网手边缘或标志杆上不算安全，只给极小的数值噪声容差。
		return v > 1e-12
	}
	return v >= -looseEps
}

func segmentIntersection(p, q Point, h halfPlane) Point {
	t := (h.c - (h.a*p.X + h.b*p.Y)) / ((h.a*q.X + h.b*q.Y) - (h.a*p.X + h.b*p.Y))
	return Point{p.X + t*(q.X-p.X), p.Y + t*(q.Y-p.Y)}
}

// clipConvex 用 Sutherland-Hodgman 把凸多边形依次裁到每个半平面内。
// 严格半平面的边界本身视为“外侧”，因此压在拦网手边缘或标志杆上的点不会被保留。
func clipConvex(poly []Point, planes []halfPlane) []Point {
	out := append([]Point(nil), poly...)
	for _, h := range planes {
		if len(out) == 0 {
			return nil
		}
		var in []Point
		for i, s := range out {
			e := out[(i+1)%len(out)]
			sVal, eVal := h.value(s), h.value(e)
			sIn := sVal > 1e-12 || (!h.strict && sVal >= -looseEps)
			eIn := eVal > 1e-12 || (!h.strict && eVal >= -looseEps)
			switch {
			case sIn && eIn:
				in = append(in, e)
			case sIn && !eIn:
				// 严格平面上交点本身在外侧，向内退一个极小量，保证仍在开放侧。
				hit := segmentIntersection(s, e, h)
				if h.strict {
					hit = nudge(hit, h, -1)
				}
				in = append(in, hit)
			case !sIn && eIn:
				hit := segmentIntersection(s, e, h)
				if h.strict {
					hit = nudge(hit, h, 1)
				}
				in = append(in, hit, e)
			}
		}
		out = dedupe(in)
	}
	return out
}

// nudge 沿约束梯度方向把点移到严格内侧（sign=1）或外侧（sign=-1）。
func nudge(p Point, h halfPlane, sign float64) Point {
	norm := h.a*h.a + h.b*h.b
	if norm <= eps {
		return p
	}
	step := sign * looseEps
	return Point{X: p.X + step*h.a/norm, Y: p.Y + step*h.b/norm}
}

func dedupe(pts []Point) []Point {
	var out []Point
	for _, p := range pts {
		if len(out) == 0 || !p.eq(out[len(out)-1]) {
			out = append(out, p)
		}
	}
	if len(out) > 1 && out[0].eq(out[len(out)-1]) {
		out = out[:len(out)-1]
	}
	return out
}

// feasibleInConvex 在凸区域内找一个满足所有约束的点；区域为空返回 false。
func feasibleInConvex(poly []Point, planes []halfPlane) (Point, bool) {
	clipped := clipConvex(poly, planes)
	if len(clipped) == 0 {
		return Point{}, false
	}
	candidates := append([]Point(nil), clipped...)
	for i, p := range clipped {
		q := clipped[(i+1)%len(clipped)]
		candidates = append(candidates,
			Point{(p.X + q.X) / 2, (p.Y + q.Y) / 2},
			Point{(2*p.X + q.X) / 3, (2*p.Y + q.Y) / 3},
			Point{(p.X + 2*q.X) / 3, (p.Y + 2*q.Y) / 3})
	}
	for _, p := range candidates {
		if allInside(p, planes) {
			return p, true
		}
	}
	return Point{}, false
}

func allInside(p Point, planes []halfPlane) bool {
	for _, h := range planes {
		if !h.inside(p) {
			return false
		}
	}
	return true
}

// targetFeasible 在单个落区内寻找满足约束的落点。
// 多边形先耳切成三角形，线段和点直接判定。
func targetFeasible(t Target, planes []halfPlane) (Point, bool) {
	switch t.Kind {
	case zonePoint:
		p := t.Points[0]
		if allInside(p, planes) {
			return p, true
		}
		return Point{}, false
	case zoneSegment:
		return feasibleInConvex(t.Points, planes)
	default:
		for _, tri := range triangulate(t.Points) {
			if p, ok := feasibleInConvex(tri[:], planes); ok {
				return p, true
			}
		}
		return Point{}, false
	}
}
