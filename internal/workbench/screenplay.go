package workbench

import (
	"math"
	"math/rand"
	"sort"
)

// 场地与身体常数。
const (
	eyeDepth  = 4.5 // 眼位到网的距离（固定）
	eyeHeight = 1.45
	maxLean   = 0.6  // 眼位横向侧倾限度
	markerY   = -0.7 // 标点纵深（发球方一侧）
	handHalfW = 0.22
	handHalfH = 0.30
)

// markers 是网前可站的标点横向位置。
var markers = []float64{-3, -2.25, -1.5, -0.75, 0, 0.75, 1.5, 2.25, 3}

// serveRand 为每一球生成独立但确定的随机源，保证查看与正式打用的是原来球。
func (m *match) serveRand() *rand.Rand {
	return rand.New(rand.NewSource(m.seed*1000003 + int64(len(m.rallies))*7919 + 5))
}

// serveBall 由发球压力生成这一次的发球轨迹。
func serveBall(r *rand.Rand, pressure float64) ball {
	hit := vec3{-3 + 6*r.Float64(), -8, 2.85 + 0.45*r.Float64()}
	net := vec3{-3 + 6*r.Float64(), 0, 2.5 + 0.35*r.Float64()}
	land := vec3{-3.5 + 7*r.Float64(), 3 + 3.5*r.Float64(), 1.05 + 0.6*r.Float64()}
	speed := 14 + 11*pressure
	tNet := hit.dist(net) / speed
	return ball{hit, net, land, tNet, tNet + net.dist(land)/speed}
}

// nextServe 返回下一球的发球轨迹与接球人站位（脚）横向位置。
func (m *match) nextServe() (ball, float64) {
	rng := m.serveRand()
	b := serveBall(rng, m.servingPressure())
	feetX := clamp(b.land.x*0.6+(rng.Float64()-0.5)*1.2, -3, 3)
	return b, feetX
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// markerHands 由一名队员的拦网能力生成他举起双手的轮廓：脚留在标点，
// 手按实际够到的位置，能力强者伸过网。两手在接缝处相接，合成一片连续轮廓。
func markerHands(owner string, marker int, grade float64) []hand {
	mx := markers[marker]
	cy := markerY + 0.5 + 0.6*grade
	cz := 2.05 + 0.35*grade
	return []hand{
		{owner, mx - handHalfW, cy, cz, handHalfW, handHalfH},
		{owner, mx + handHalfW, cy, cz, handHalfW, handHalfH},
	}
}

// homeHands 主队发球时按指令布置掩护。
func (m *match) homeHands(sc *Screen) []hand {
	hands := []hand{}
	for _, scr := range sc.Screeners {
		idx := m.line[scr.Slot-1]
		hands = append(hands, markerHands(m.players[idx].Name, scr.Marker, m.grade(scr.Slot-1, blockGrade))...)
	}
	return hands
}

// awayScreen 客队发球时自动布置掩护：用拦网最好的两名网前队员，
// 在接球人眼位范围内搜索最让其难受的两处标点。掩护方想要的是让接球人
// 迟到（发球方得分）而不是犯规（犯规反而送分给接发方），故以迟到眼位占比为目标。
func (m *match) awayScreen(setup *screenSetup) []hand {
	type cand struct {
		name  string
		grade float64
	}
	cands := []cand{}
	for slot := 2; slot <= 4; slot++ {
		cands = append(cands, cand{visitors[m.awayLine[slot-1]].Name, m.awayGrade(slot-1, blockGrade)})
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].grade != cands[j].grade {
			return cands[i].grade > cands[j].grade
		}
		return cands[i].name < cands[j].name
	})
	best, bestScore := []hand{}, -1.0
	for i := 0; i < len(markers); i++ {
		for j := i + 1; j < len(markers); j++ {
			for _, swap := range [][2]int{{0, 1}, {1, 0}} {
				a, b := cands[swap[0]], cands[swap[1]]
				hands := append(markerHands(a.name, i, a.grade), markerHands(b.name, j, b.grade)...)
				setup.hands = hands
				if score := lateMeasure(setup); score > bestScore {
					bestScore, best = score, hands
				}
			}
		}
	}
	setup.hands = best
	return best
}

// lateMeasure 估计眼位范围内会导致接球人迟到（未犯规但起跑太迟）的占比。
func lateMeasure(setup *screenSetup) float64 {
	const n = 64
	late := 0
	for i := 0; i <= n; i++ {
		ex := setup.lo + (setup.hi-setup.lo)*float64(i)/n
		hit, net := setup.foul(ex)
		if len(hit) > 0 && len(net) > 0 {
			continue // 犯规眼位对接发方有利，掩护方要避免
		}
		if setup.start(ex) > setup.deadline+1e-9 {
			late++
		}
	}
	return float64(late) / (n + 1)
}

// buildScreen 搭建当前这一球的掩护场景，并给出接球人的能力值与姓名。
func (m *match) buildScreen(sc *Screen) (*screenSetup, float64, string) {
	b, feetX := m.nextServe()
	setup := &screenSetup{ball: b, eyeY: eyeDepth, eyeZ: eyeHeight, feetX: feetX}
	var recvGrade float64
	var recvName string
	if m.server == "away" { // 主队接发：用指令指定的接球人与眼位范围，客队自动掩护
		idx := m.line[sc.Receiver-1]
		recvName = m.players[idx].Name
		recvGrade = m.grade(sc.Receiver-1, receiveGrade)
		setup.lo, setup.hi = feetX+sc.EyeLo, feetX+sc.EyeHi
	} else { // 主队发球：用指令布置掩护，客队自动接发
		recvName = visitors[m.awayLine[3]].Name
		recvGrade = m.awayGrade(3, receiveGrade)
		setup.lo, setup.hi = feetX-maxLean, feetX+maxLean
	}
	speed := 4.0 + 2.4*recvGrade
	run := math.Hypot(b.land.x-feetX, b.land.y-eyeDepth)
	setup.deadline = b.tEnd - run/speed
	if m.server == "away" {
		setup.hands = m.awayScreen(setup)
	} else {
		setup.hands = m.homeHands(sc)
	}
	return setup, recvGrade, recvName
}

// checkScreen 在比赛状态下校验掩护指令：静态规则之外，
// 主队接发时必须指定接球人。
func (m *match) checkScreen(sc *Screen) error {
	if sc == nil {
		return nil
	}
	if err := sc.valid(); err != nil {
		return err
	}
	if m.server == "away" && (sc.Receiver < 1 || sc.Receiver > 6) {
		return errScreen("开球前请指定接球人")
	}
	return nil
}

type screenError string

func (e screenError) Error() string { return string(e) }
func errScreen(msg string) error    { return screenError(msg) }
