package workbench

import "fmt"

type Action struct {
	Receive string  `json:"receive"`
	Attack  string  `json:"attack"`
	Block   string  `json:"block"`
	Swap    *Swap   `json:"swap,omitempty"`
	Screen  *Screen `json:"screen,omitempty"`
}

// Screen 是一次发球掩护的指令。接发方指定接球人并锁定眼位，
// 发球方可让最多两名网前队员各站一个不同标点举手。
type Screen struct {
	Receiver  int        `json:"receiver"` // 接球人位置 1–6（主队接发时用）
	EyeLo     float64    `json:"eyeLo"`    // 教练给出的眼位横向范围
	EyeHi     float64    `json:"eyeHi"`
	Eye       *float64   `json:"eye"`       // 手选的锁定眼位，空则请工作台找
	Screeners []Screener `json:"screeners"` // 掩护布置（主队发球时用）
}

// Screener 把一名网前队员安排到一个标点举手。
type Screener struct {
	Slot   int `json:"slot"`   // 网前位置 2–4
	Marker int `json:"marker"` // 标点序号
}

func (s *Screen) valid() error {
	if len(s.Screeners) > 2 {
		return fmt.Errorf("掩护队员最多两人")
	}
	seenMarker, seenSlot := map[int]bool{}, map[int]bool{}
	for _, scr := range s.Screeners {
		if scr.Marker < 0 || scr.Marker >= len(markers) || seenMarker[scr.Marker] {
			return fmt.Errorf("掩护标点无效或重复")
		}
		if scr.Slot < 2 || scr.Slot > 4 || seenSlot[scr.Slot] {
			return fmt.Errorf("掩护队员须为不同的网前队员")
		}
		seenMarker[scr.Marker], seenSlot[scr.Slot] = true, true
	}
	if s.EyeLo > s.EyeHi || s.EyeLo < -maxLean-1e-6 || s.EyeHi > maxLean+1e-6 {
		return fmt.Errorf("眼位范围须在侧倾限度 ±%.1f 内", maxLean)
	}
	if s.Eye != nil && (*s.Eye < s.EyeLo-1e-9 || *s.Eye > s.EyeHi+1e-9) {
		return fmt.Errorf("锁定眼位不在给定范围内")
	}
	return nil
}

func (a Action) valid() error {
	if a.Receive != "balanced" && a.Receive != "deep" && a.Receive != "short" {
		return fmt.Errorf("接发方案无效")
	}
	if a.Attack != "quick" && a.Attack != "wing" && a.Attack != "tip" {
		return fmt.Errorf("进攻方案无效")
	}
	if a.Block != "read" && a.Block != "commit" && a.Block != "spread" {
		return fmt.Errorf("拦网方案无效")
	}
	if a.Screen != nil {
		if err := a.Screen.valid(); err != nil {
			return err
		}
	}
	return nil
}
