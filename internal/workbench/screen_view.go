package workbench

// 发球掩护的查看与试选：复现到当前状态后评估下一球，但不打球。

type screenRequest struct {
	request
	Screen Screen `json:"screen"`
}

type ballView struct {
	Hit  []float64 `json:"hit"`
	Net  []float64 `json:"net"`
	Land []float64 `json:"land"`
	TNet float64   `json:"tNet"`
	TEnd float64   `json:"tEnd"`
}

type handView struct {
	Owner string  `json:"owner"`
	Cx    float64 `json:"cx"`
	Cy    float64 `json:"cy"`
	Cz    float64 `json:"cz"`
	HalfW float64 `json:"halfW"`
	HalfH float64 `json:"halfH"`
}

type screenView struct {
	Server   string       `json:"server"`   // 下一球谁发球
	HomeRecv bool         `json:"homeRecv"` // 主队是否接发
	Receiver string       `json:"receiver"` // 指定的接球人
	FeetX    float64      `json:"feetX"`    // 接球人脚的横向位置
	EyeY     float64      `json:"eyeY"`
	EyeZ     float64      `json:"eyeZ"`
	MaxLean  float64      `json:"maxLean"`
	Deadline float64      `json:"deadline"` // 及时接球的最迟起跑时刻
	Ball     ballView     `json:"ball"`
	Markers  []float64    `json:"markers"`
	Hands    []handView   `json:"hands"`
	EyeLo    float64      `json:"eyeLo"`
	EyeHi    float64      `json:"eyeHi"`
	Eye      float64      `json:"eye"`   // 将锁定的眼位
	Found    bool         `json:"found"` // 是否存在可用眼位
	Valid    [][2]float64 `json:"valid"` // 可用眼位区间
	Foul     bool         `json:"foul"`
	Late     bool         `json:"late"`
	HitBlock []string     `json:"hitBlock"`
	NetBlock []string     `json:"netBlock"`
	Start    float64      `json:"start"`
}

func point(v vec3) []float64 { return []float64{v.x, v.y, v.z} }

// screenView 评估下一球的掩护场景：锁定眼位、可用区间与判定结果，但不计入比赛。
func (m *match) screenView(sc *Screen) screenView {
	setup, _, recvName := m.buildScreen(sc)
	homeRecv := m.server == "away"
	var manual *float64
	if homeRecv {
		manual = sc.Eye
	}
	eye := setup.lockEye(manual)
	hitBlock, netBlock := setup.foul(eye)
	start := setup.start(eye)
	foul := len(hitBlock) > 0 && len(netBlock) > 0
	valid := setup.findValid()
	hands := []handView{}
	for _, h := range setup.hands {
		hands = append(hands, handView{h.owner, h.cx, h.cy, h.cz, h.halfW, h.halfH})
	}
	return screenView{
		Server:   m.server,
		HomeRecv: homeRecv,
		Receiver: recvName,
		FeetX:    setup.feetX,
		EyeY:     setup.eyeY,
		EyeZ:     setup.eyeZ,
		MaxLean:  maxLean,
		Deadline: setup.deadline,
		Ball:     ballView{point(setup.ball.hit), point(setup.ball.net), point(setup.ball.land), setup.ball.tNet, setup.ball.tEnd},
		Markers:  markers,
		Hands:    hands,
		EyeLo:    setup.lo,
		EyeHi:    setup.hi,
		Eye:      eye,
		Found:    len(valid) > 0,
		Valid:    valid,
		Foul:     foul,
		Late:     !foul && start > setup.deadline+1e-9,
		HitBlock: hitBlock,
		NetBlock: netBlock,
		Start:    start,
	}
}
