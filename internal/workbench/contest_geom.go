package workbench

// 争球实战核算用到的几何与改道球路工具。

import (
	"math"
)

func mathInf() float64 { return math.Inf(1) }

// sinPi 返回 sin(π*x)，用于起跳后的抛物线触球高度。
func sinPi(x float64) float64 { return math.Sin(math.Pi * x) }

// trackVelocityX 估计球路在 t 附近的水平 x 方向速度（米/毫秒），用于同触改道方向。
func trackVelocityX(points []ContestBallPoint, t int) float64 {
	if len(points) < 2 {
		return 0
	}
	pos, ok := ballAt(points, t)
	if !ok {
		// 退化为首末关键帧方向。
		a, b := points[0], points[len(points)-1]
		if b.T == a.T {
			return 0
		}
		return (b.X - a.X) / float64(b.T-a.T)
	}
	// 用 t 前后各 1ms 的插值差分。
	before, ok1 := ballAt(points, t-1)
	after, ok2 := ballAt(points, t+1)
	if ok1 && ok2 {
		return after.X - before.X
	}
	_ = pos
	return 0
}

// redirectTrack 以接触点为起点生成一条确定性的改道球路（起点/顶点/落点三关键帧，
// 段内线性插值近似弧线）。返回的球路时间轴为绝对毫秒。
func redirectTrack(policy ContestRedirectPolicy, contactT int, from ContestCoordinate, dirX, dirY float64, explicitLandX, explicitLandY *float64) []ContestBallPoint {
	flight := policy.FlightMs
	if flight <= 0 {
		flight = 700
	}
	speed := policy.HorizontalSpeed
	if speed <= 0 {
		speed = 0.006
	}
	norm := math.Hypot(dirX, dirY)
	if norm < contestEpsilon {
		dirX, dirY = 1, 0
		norm = 1
	}
	dx, dy := dirX/norm, dirY/norm

	var landX, landY float64
	if explicitLandX != nil && explicitLandY != nil {
		landX, landY = *explicitLandX, *explicitLandY
	} else {
		landX = from.X + dx*speed*float64(flight)
		landY = from.Y + dy*speed*float64(flight)
	}
	apexZ := policy.ApexZ
	if apexZ <= 0 {
		apexZ = math.Max(from.Z+0.35, 3.0)
	}
	midT := contactT + flight/2
	return []ContestBallPoint{
		{T: contactT, X: from.X, Y: from.Y, Z: from.Z},
		{T: midT, X: (from.X + landX) / 2, Y: (from.Y + landY) / 2, Z: apexZ},
		{T: contactT + flight, X: landX, Y: landY, Z: 0},
	}
}

// courtRegion 判定一个落点相对场地的归属。
// 返回 region：home_in / away_in / home_out / away_out（按 x 符号归侧，
// 边线外按最近半场归属），以及是否在场内。
func courtRegion(court ContestCourt, p ContestCoordinate) (region string, inCourt bool, side string) {
	halfL := court.Length / 2
	halfW := court.Width / 2
	inX := p.X >= -halfL-contestEpsilon && p.X <= halfL+contestEpsilon
	inY := p.Y >= -halfW-contestEpsilon && p.Y <= halfW+contestEpsilon
	inCourt = inX && inY
	if p.X <= contestEpsilon && p.X >= -contestEpsilon {
		side = "home" // 恰在网平面时按改道/来球约定归主队侧判定
	} else if p.X < 0 {
		side = "home"
	} else {
		side = "away"
	}
	if inCourt {
		if side == "home" {
			return "home_in", true, "home"
		}
		return "away_in", true, "away"
	}
	if side == "home" {
		return "home_out", false, "home"
	}
	return "away_out", false, "away"
}

// rotationNames 对六人姓名顺序执行与 rotation.rotate 完全相同的轮转排列：
// 新顺序 = [旧2..旧6, 旧1]（原 slot1 移到 slot6）。
func rotationNames(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	out := append([]string(nil), names...)
	first := out[0]
	copy(out[:], out[1:])
	out[len(out)-1] = first
	return out
}
