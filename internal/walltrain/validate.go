package walltrain

import "fmt"

func validateScenario(s Scenario) error {
	if !(s.LeftWall < s.RightWall) {
		return fmt.Errorf("左右墙横坐标必须满足左墙小于右墙")
	}
	if s.NetMouth[0] < s.LeftWall+looseEps || s.NetMouth[1] > s.RightWall-looseEps || s.NetMouth[0] >= s.NetMouth[1] {
		return fmt.Errorf("网口横向范围必须在两侧墙之间且下界小于上界")
	}
	if s.Release.Y >= -looseEps {
		return fmt.Errorf("出手点必须在己方半场（网纵坐标为 0，出手 y 需为负）")
	}
	if s.Release.X < s.LeftWall-looseEps || s.Release.X > s.RightWall+looseEps {
		return fmt.Errorf("出手点必须在两侧墙之间")
	}
	if err := validateSegment("左墙", s.LeftSegment); err != nil {
		return err
	}
	if err := validateSegment("右墙", s.RightSegment); err != nil {
		return err
	}
	for i, b := range s.Blockers {
		if b.Low < b.High && b.Low >= s.NetMouth[0]-looseEps && b.High <= s.NetMouth[1]+looseEps {
			continue
		}
		return fmt.Errorf("第 %d 名拦网人覆盖范围无效，需落在网口内且下界小于上界", i+1)
	}
	if len(s.Targets) == 0 {
		return fmt.Errorf("至少要圈出一个可接受落区")
	}
	for i, t := range s.Targets {
		if err := validateTarget(s, t, i+1); err != nil {
			return err
		}
	}
	return nil
}

func validateSegment(name string, seg [2]float64) error {
	if seg[0] < -eps || seg[0] > seg[1] {
		return fmt.Errorf("%s有效段需为非负且下界不大于上界的距网距离", name)
	}
	return nil
}

func validateTarget(s Scenario, t Target, idx int) error {
	need := 1
	switch t.Kind {
	case zonePoint:
		need = 1
	case zoneSegment:
		need = 2
	case zonePolygon:
		need = 3
	default:
		return fmt.Errorf("第 %d 个落区类型无效", idx)
	}
	if len(t.Points) < need {
		return fmt.Errorf("第 %d 个落区顶点数量不足", idx)
	}
	for j, p := range t.Points {
		if p.Y <= eps {
			return fmt.Errorf("第 %d 个落区的第 %d 个点必须在对方半场（y>0）", idx, j+1)
		}
		if p.X < s.LeftWall-looseEps || p.X > s.RightWall+looseEps {
			return fmt.Errorf("第 %d 个落区的第 %d 个点超出两侧墙范围", idx, j+1)
		}
	}
	if t.Kind == zonePolygon && len(t.Points) >= 3 && !simpleRing(t.Points) {
		return fmt.Errorf("第 %d 个落区多边形存在自相交", idx)
	}
	return nil
}

// simpleRing 用 O(n^2) 边相交检查判断多边形是否简单；相邻边只允许共享端点，
// 出现折返（非公共端点落到另一条边内部）也算自交。
func simpleRing(ring []Point) bool {
	n := len(ring)
	for i := 0; i < n; i++ {
		a, b := ring[i], ring[(i+1)%n]
		for j := i + 1; j < n; j++ {
			c, d := ring[j], ring[(j+1)%n]
			adjacent := j == i+1 || (i == 0 && j == n-1)
			if adjacent {
				// 公共端点：j=i+1 时是 b=c；首尾相邻时是 d=a。
				// 检查另两个端点是否落在对方边的内部（含重合折返）。
				if j == i+1 {
					if pointOnSegment(a, b, c) && !a.eq(c) {
						return false
					}
					if pointOnSegment(c, a, b) && !c.eq(a) {
						return false
					}
				} else {
					if pointOnSegment(b, a, d) && !b.eq(d) {
						return false
					}
					if pointOnSegment(d, a, b) && !d.eq(b) {
						return false
					}
				}
				continue
			}
			if segmentsCross(a, b, c, d) {
				return false
			}
		}
	}
	return true
}

func orient(a, b, c Point) float64 { return cross(sub(b, a), sub(c, a)) }

func segmentsCross(a, b, c, d Point) bool {
	if pointOnSegment(a, c, d) || pointOnSegment(b, c, d) ||
		pointOnSegment(c, a, b) || pointOnSegment(d, a, b) {
		return true
	}
	o1, o2 := orient(a, b, c), orient(a, b, d)
	o3, o4 := orient(c, d, a), orient(c, d, b)
	return ((o1 > eps && o2 < -eps) || (o1 < -eps && o2 > eps)) &&
		((o3 > eps && o4 < -eps) || (o3 < -eps && o4 > eps))
}
