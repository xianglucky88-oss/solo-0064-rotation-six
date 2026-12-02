package workbench

import (
	"math"
	"testing"
)

// 测试用标准球路：击球 (-3,-8,3)，过网 (3,0,2.5)，接球点 (4,5,1)。
func testBall() ball {
	return ball{vec3{-3, -8, 3}, vec3{3, 0, 2.5}, vec3{4, 5, 1}, 0.4, 0.9}
}

// 直线球路：横向位置始终为 0，便于单独考察纵深与高度。
func straightBall() ball {
	return ball{vec3{0, -8, 3}, vec3{0, 0, 2.5}, vec3{0, 5, 1}, 0.4, 0.9}
}

func testSetup(hands []hand) *screenSetup {
	return &screenSetup{
		ball:     testBall(),
		hands:    hands,
		eyeY:     4.5,
		eyeZ:     1.45,
		feetX:    0,
		deadline: 0.3,
		lo:       -0.9,
		hi:       0.9,
	}
}

// 只有处在眼睛与球之间的轮廓才算遮挡；轮廓和球同深时不挡。
func TestBlockDepthRule(t *testing.T) {
	h := hand{"甲", 0, 0.2, 2.0, 0.11, 0.3}
	s := testSetup([]hand{h})
	s.ball = straightBall()
	// 球在轮廓之后（更浅）：遮挡
	if got := s.blocked(0, 0); len(got) != 1 || got[0] != "甲" {
		t.Fatalf("击球刻应被甲挡住，得 %v", got)
	}
	// 球与轮廓同深：不挡
	sameDepth := s.ball.tNet + (0.2-0)/(5-0)*(s.ball.tEnd-s.ball.tNet)
	if got := s.blocked(0, sameDepth); len(got) != 0 {
		t.Fatalf("同深不应遮挡，得 %v", got)
	}
	// 球已过轮廓深度：不挡
	if got := s.blocked(0, sameDepth+0.05); len(got) != 0 {
		t.Fatalf("球更深不应遮挡，得 %v", got)
	}
	// 轮廓比眼还深：永不遮挡
	deep := testSetup([]hand{{"乙", 0, 5.0, 2.0, 0.11, 0.3}})
	if got := deep.blocked(0, 0); len(got) != 0 {
		t.Fatalf("眼后轮廓不应遮挡，得 %v", got)
	}
}

// 视线擦到轮廓边缘仍算挡住；同一刻两只手的有效遮挡范围恰好接上时，接缝也算挡住。
func TestGrazingAndSeam(t *testing.T) {
	// 精确构造：眼 (0,4,0)，球在 t=0 位于 (2,-4,0)，轮廓深度 0，u=0.5，px=1.0。
	b := ball{vec3{2, -4, 0}, vec3{1, 0, 0}, vec3{0, 4, 0}, 0.5, 1.0}
	s := &screenSetup{ball: b, eyeY: 4, eyeZ: 0, feetX: 0, deadline: 0.1, lo: -1, hi: 1}
	edge := hand{"边", 1.5, 0, 0, 0.5, 0.5} // x ∈ [1.0, 2.0]，px=1.0 正压左缘
	s.hands = []hand{edge}
	if got := s.blocked(0, 0); len(got) != 1 {
		t.Fatalf("擦边应算挡住，得 %v", got)
	}
	// 接缝：两只手的范围 [0,1] 与 [1,2] 在 1.0 相接
	s.hands = []hand{{"左", 0.5, 0, 0, 0.5, 0.5}, {"右", 1.5, 0, 0, 0.5, 0.5}}
	got := s.blocked(0, 0)
	if len(got) != 2 {
		t.Fatalf("接缝处两手都应算挡住，得 %v", got)
	}
}

// 按手实际够到的位置判遮挡，脚留在本方而手伸过网也要算。
func TestHandReachOverNet(t *testing.T) {
	// 低拦网能力手留在本方，高拦网能力手伸过网（cy>0）。
	if cy := markerHands("弱", 2, 0.1)[0].cy; cy >= 0 {
		t.Fatalf("弱拦网手不应过网，cy=%v", cy)
	}
	over := markerHands("强", 2, 0.9)[0]
	if over.cy <= 0 {
		t.Fatalf("强拦网手应伸过网，cy=%v", over.cy)
	}
	// 过网的手在过网刻遮挡：球在网口，手在球与眼之间。
	b := straightBall()
	s := &screenSetup{ball: b, eyeY: 4.5, eyeZ: 1.45, feetX: 0, deadline: 0.1, lo: -1, hi: 1}
	s.hands = []hand{{"强", 0, 0.4, 2.4, 0.11, 0.3}}
	if got := s.blocked(0, b.tNet); len(got) != 1 {
		t.Fatalf("过网刻过网手应遮挡，得 %v", got)
	}
}

// 击球和过网两刻都被挡住判掩护犯规，两刻可以由不同的人挡住。
func TestFoulByDifferentHands(t *testing.T) {
	b := ball{vec3{0, -8, 3}, vec3{0, 0, 2.5}, vec3{0, 5, 1}, 0.4, 0.9}
	s := &screenSetup{ball: b, eyeY: 4.5, eyeZ: 1.45, feetX: 0, deadline: 0.1, lo: -1, hi: 1}
	s.hands = []hand{
		{"甲", 0, 0.2, 2.0, 0.11, 0.3}, // 只挡击球刻
		{"乙", 0, 0.4, 2.4, 0.11, 0.3}, // 只挡过网刻
	}
	hit, net := s.foul(0)
	if len(hit) != 1 || hit[0] != "甲" {
		t.Fatalf("击球刻应由甲遮挡，得 %v", hit)
	}
	if len(net) != 1 || net[0] != "乙" {
		t.Fatalf("过网刻应由乙遮挡，得 %v", net)
	}
	// 两刻分别被甲乙挡住即犯规
	if !(len(hit) > 0 && len(net) > 0) {
		t.Fatal("两刻都被挡应判犯规")
	}
}

// 起跑取最早可见时段的起点；擦边刚转为可见从这一边界起算；后来重遮不重置。
func TestStartTimeRules(t *testing.T) {
	// 单手在 [0, 0.0822] 遮挡（横向扫过后让开），另一只手在 [0.3467, 0.3769] 重遮。
	s := testSetup([]hand{
		{"甲", -1, 0.2, 2.0, 0.3, 0.3},
		{"乙", 2, 0.2, 2.4, 0.3, 0.3},
	})
	got := s.start(0)
	want := 0.0822
	if math.Abs(got-want) > 0.002 {
		t.Fatalf("起跑时刻应取首个遮挡段右边界 %.4f，得 %.4f", want, got)
	}
	// 击球即不可见时起跑为 0
	free := testSetup([]hand{{"丙", 5, 0.2, 2.0, 0.3, 0.3}})
	if got := free.start(0); got != 0 {
		t.Fatalf("未被挡应从 0 起跑，得 %.4f", got)
	}
}

// 人与球同时到也算赶上：起跑恰等于最迟时刻判为及时。
func TestSimultaneousArrivalCounts(t *testing.T) {
	s := testSetup([]hand{{"甲", -1, 0.2, 2.0, 0.3, 0.3}})
	start := s.start(0)
	s.deadline = start
	if !s.validAt(0) {
		t.Fatalf("起跑等于最迟时刻应算及时，start=%.4f", start)
	}
	s.deadline = start - 0.001
	if s.validAt(0) {
		t.Fatalf("起跑超过最迟时刻应算迟到，start=%.4f", start)
	}
}

// 两端眼位都迟到时，中间仍可能有很窄的可用范围，搜索要能找到。
func TestFindValidNarrowMiddle(t *testing.T) {
	b := ball{vec3{0, -8, 3}, vec3{0, 0, 2.5}, vec3{0, 5, 1}, 0.4, 0.9}
	s := &screenSetup{ball: b, eyeY: 4.5, eyeZ: 1.45, feetX: 0, deadline: 0.3, lo: -0.9, hi: 0.9}
	s.hands = []hand{
		{"左", -0.5, 0.2, 2.0, 0.4, 0.3},
		{"右", 0.5, 0.2, 2.0, 0.4, 0.3},
	}
	if s.validAt(-0.9) || s.validAt(0.9) {
		t.Fatal("两端眼位应都不可用")
	}
	if !s.validAt(0) {
		t.Fatal("中间眼位应可用")
	}
	eye, ok := s.suggest()
	if !ok {
		t.Fatal("应能找到可用眼位")
	}
	if math.Abs(eye) > 0.3 {
		t.Fatalf("找到的眼位应在中间窄带内，得 %.3f", eye)
	}
	if !s.validAt(eye) {
		t.Fatalf("找到的眼位应确实可用，得 %.3f", eye)
	}
}

// 找不到可用眼位时报告没有，但仍可手选。
func TestNoValidEye(t *testing.T) {
	b := ball{vec3{0, -8, 3}, vec3{0, 0, 2.5}, vec3{0, 5, 1}, 0.4, 0.9}
	s := &screenSetup{ball: b, eyeY: 4.5, eyeZ: 1.45, feetX: 0, deadline: -1, lo: -0.9, hi: 0.9}
	if _, ok := s.suggest(); ok {
		t.Fatal("最迟时刻为负应找不到可用眼位")
	}
	if got := s.findValid(); len(got) != 0 {
		t.Fatalf("应无可用区间，得 %v", got)
	}
	// 手选仍然可行（锁定眼位直接采用）
	if eye := s.lockEye(ptr(0.5)); eye != 0.5 {
		t.Fatalf("手选眼位应被锁定，得 %.3f", eye)
	}
	// 限制为固定眼位且不可用时，回退不能跳出给定范围
	fixed := &screenSetup{ball: b, eyeY: 4.5, eyeZ: 1.45, feetX: 0, deadline: -1, lo: 0.3, hi: 0.3}
	if eye := fixed.lockEye(nil); eye != 0.3 {
		t.Fatalf("固定眼位不可用时应退回范围内，得 %.3f", eye)
	}
}

func ptr(v float64) *float64 { return &v }
