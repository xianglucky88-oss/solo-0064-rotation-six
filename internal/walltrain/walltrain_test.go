package walltrain

import (
	"math"
	"testing"
)

func approx(t *testing.T, got, want float64, label string) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("%s = %.6f，期望 %.6f", label, got, want)
	}
}

func demoScenario() Scenario { return Demo().Scenario }

func TestDirectAttackGetsBlocked(t *testing.T) {
	s := demoScenario()
	landing := Point{X: 1, Y: 1}
	r := Evaluate(s, ModeDirect, landing)
	approx(t, r.CrossX, 1.25, "直攻过网横向")
	if len(r.BlockedBy) != 1 || r.BlockedBy[0] != "拦网甲" {
		t.Fatalf("直攻应被拦网甲碰到，实际 %v", r.BlockedBy)
	}
	if r.Legal {
		t.Fatal("被拦的直攻应判不合法")
	}
}

func TestLeftWallBounceAvoidsBlocker(t *testing.T) {
	s := demoScenario()
	landing := Point{X: 1, Y: 1}
	r := Evaluate(s, ModeLeft, landing)
	if r.WallHit == nil {
		t.Fatal("借墙线路应给出碰墙点")
	}
	approx(t, r.WallHit.Y, -1.0/3.0, "碰墙纵坐标")
	approx(t, r.WallHit.X, 0, "碰左墙横坐标")
	approx(t, r.CrossX, 0.25, "借墙过网横向")
	if len(r.BlockedBy) != 0 {
		t.Fatalf("借墙应避开拦网，实际碰到 %v", r.BlockedBy)
	}
	if !r.Legal {
		t.Fatalf("借墙线路应合法：%s", r.Reason)
	}
}

func TestSearchFindsWallRoute(t *testing.T) {
	s := demoScenario()
	route, ok := Search(s, nil)
	if !ok {
		t.Fatal("应能找到借左墙线路")
	}
	if route.Mode != ModeLeft {
		t.Fatalf("直攻被封时应推荐借左墙，实际 %s", route.Mode)
	}
	approx(t, route.CrossX, 0.25, "推荐线路过网横向")
}

func TestWallSegmentChangeInvalidatesLockedRoute(t *testing.T) {
	s := demoScenario()
	landing := Point{X: 1, Y: 1}
	if r := Evaluate(s, ModeLeft, landing); !r.Legal {
		t.Fatalf("原借墙线应合法：%s", r.Reason)
	}
	// 有效段改成距网至少一米：碰墙点距网 1/3 米，落在段外。
	s.LeftSegment = [2]float64{1, 4}
	r := Evaluate(s, ModeLeft, landing)
	if r.Legal {
		t.Fatal("有效段收紧后原锁定线路应判失误")
	}
	if r.Reason == "" {
		t.Fatal("应给出失误原因")
	}
	// 同场景下搜索也找不到任何线路。
	if _, ok := Search(s, nil); ok {
		t.Fatal("有效段收紧后应无路可避")
	}
}

func TestSlantedTargetMiddleOpen(t *testing.T) {
	s := DemoSlanted().Scenario
	route, ok := Search(s, []Mode{ModeDirect})
	if !ok {
		t.Fatal("斜线两端被封、中间应能打中")
	}
	if route.CrossX <= 1.5+1e-9 || route.CrossX >= 2.25-1e-9 {
		t.Fatalf("推荐过网点 %.4f 应落在安全空档 (1.5,2.25)", route.CrossX)
	}
	// 题面示例：落在横向 2 米处可打中。
	// 斜线上 x=2 对应 y：过 (1,1)、(2.8,2)，y=1+(2-1)/1.8。
	p := Point{X: 2, Y: 1 + 1.0/1.8}
	r := Evaluate(s, ModeDirect, p)
	if !r.Legal || len(r.BlockedBy) != 0 {
		t.Fatalf("斜线上 x=2 的点应安全，legal=%v blockers=%v", r.Legal, r.BlockedBy)
	}
}

func TestSlantedTargetFullyBlocked(t *testing.T) {
	s := DemoSlanted().Scenario
	// 再封住 1.5–2.25 米，整条斜线都过拦网手。
	s.Blockers = append(s.Blockers, Blocker{Name: "拦网丙", Low: 1.5, High: 2.25})
	if _, ok := Search(s, []Mode{ModeDirect}); ok {
		t.Fatal("三段拦网相连后应无路可避")
	}
}

func TestWallsDisabled(t *testing.T) {
	s := DemoSlanted().Scenario
	route, ok := Search(s, nil)
	if !ok {
		t.Fatal("停用墙后仍应能用直攻打中斜线中段")
	}
	if route.Mode != ModeDirect {
		t.Fatalf("停用两侧墙后只能直攻，实际 %s", route.Mode)
	}
	// 手动锁定借墙应直接判失误。
	r := Evaluate(s, ModeLeft, Point{X: 1, Y: 1})
	if r.Legal {
		t.Fatal("左墙停用后借左墙锁定应判失误")
	}
}

func TestEdgeCoverageCountsAsBlock(t *testing.T) {
	s := demoScenario()
	// 覆盖 1.25–2 的拦网人，过网点 1.25 正好压在手的边缘，应算覆盖。
	s.Blockers = []Blocker{{Name: "边缘手", Low: 1.25, High: 2}}
	r := Evaluate(s, ModeDirect, Point{X: 1, Y: 1})
	if len(r.BlockedBy) != 1 {
		t.Fatalf("压在手边缘应被拦，实际 %v", r.BlockedBy)
	}
}

func TestSearchRejectsBlockerEdge(t *testing.T) {
	// 斜线场景：安全空档是开区间 (1.5,2.25)，搜索结果不得压在 1.5 上。
	s := DemoSlanted().Scenario
	for i := 0; i < 5; i++ {
		route, ok := Search(s, []Mode{ModeDirect})
		if !ok {
			t.Fatal("斜线中段应可打中")
		}
		if route.CrossX <= 1.5+1e-9 || route.CrossX >= 2.25-1e-9 {
			t.Fatalf("推荐过网点 %.6f 压到了拦网边缘", route.CrossX)
		}
	}
}

func TestPolygonTargetAndBlockedHole(t *testing.T) {
	s := demoScenario()
	s.Blockers = nil
	// 倾斜四边形落区，搜索应在区内给出一个合法落点。
	s.Targets = []Target{{Kind: zonePolygon, Points: []Point{
		{X: 0.5, Y: 1}, {X: 2.5, Y: 1.2}, {X: 2.8, Y: 2.4}, {X: 0.8, Y: 2.2},
	}}}
	route, ok := Search(s, []Mode{ModeDirect})
	if !ok {
		t.Fatal("无拦网时多边形落区应能找到落点")
	}
	if !s.Targets[0].contains(route.Landing) {
		t.Fatalf("推荐落点 %+v 不在多边形内", route.Landing)
	}
}

func TestRunScoresAndSideout(t *testing.T) {
	in := Demo()
	in.Actions = []Action{
		{Kind: "search"}, // 借左墙打成，home 得分，home 发球
		{Kind: "lock", Mode: ModeDirect, Landing: &Point{X: 1, Y: 1}}, // 直攻被拦，away 得分
	}
	out, err := Run(in)
	if err != nil {
		t.Fatal(err)
	}
	if out.Home != 1 || out.Away != 1 {
		t.Fatalf("比分应为 1:1，实际 %d:%d", out.Home, out.Away)
	}
	if out.Server != Away {
		t.Fatalf("第二球 away 得分后应由 away 发球，实际 %s", out.Server)
	}
	if len(out.Rallies) != 2 || out.Rallies[0].Winner != Home || out.Rallies[1].Winner != Away {
		t.Fatalf("回合记录异常：%+v", out.Rallies)
	}
}

func TestRunNoRouteIsError(t *testing.T) {
	in := DemoSlanted()
	in.Scenario.Blockers = append(in.Scenario.Blockers, Blocker{Name: "丙", Low: 1.5, High: 2.25})
	in.Actions = []Action{{Kind: "search"}}
	out, err := Run(in)
	if err != nil {
		t.Fatal(err)
	}
	if !out.NoRoute || out.Away != 1 || out.Home != 0 {
		t.Fatalf("无路可避应判进攻失误并给 away 加分，得到 %+v", out)
	}
}

func TestWallSegmentEndpointsUsable(t *testing.T) {
	s := demoScenario()
	landing := Point{X: 1, Y: 1}
	// 碰墙点距网恰为 1/3 米，有效段两端正好卡在该值上时仍合法。
	s.LeftSegment = [2]float64{1.0 / 3.0, 1.0 / 3.0}
	r := Evaluate(s, ModeLeft, landing)
	if !r.Legal {
		t.Fatalf("碰墙点落在有效段端点应可用：%s", r.Reason)
	}
	// 稍微收紧到内侧即非法。
	s.LeftSegment = [2]float64{1.0/3.0 + 0.01, 4}
	if Evaluate(s, ModeLeft, landing).Legal {
		t.Fatal("碰墙点落在有效段外应判失误")
	}
}

func TestRightWallReflection(t *testing.T) {
	s := demoScenario()
	s.Targets = []Target{{Kind: zonePoint, Points: []Point{{X: 3, Y: 1}}}}
	landing := Point{X: 3, Y: 1}
	r := Evaluate(s, ModeRight, landing)
	if r.WallHit == nil || math.Abs(r.WallHit.X-4) > 1e-9 {
		t.Fatalf("应碰右墙 x=4，实际 %+v", r.WallHit)
	}
	// 借右墙打 (3,1)：镜像点 (5,1)，镜像线在网面 f=4.25，
	// 实际过网点是 f 关于右墙 (x=4) 的镜像 uc=8-4.25=3.75，在网口内。
	approx(t, r.CrossX, 3.75, "右墙反射过网横向")
	if !r.Legal {
		t.Fatalf("该右墙线路应合法：%s", r.Reason)
	}
	if len(r.BlockedBy) != 0 {
		t.Fatalf("过网 3.75 不应被拦，实际 %v", r.BlockedBy)
	}
}
