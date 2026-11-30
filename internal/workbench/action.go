package workbench

import "fmt"

type Action struct {
	Receive string `json:"receive"`
	Attack  string `json:"attack"`
	Block   string `json:"block"`
	Swap    *Swap  `json:"swap,omitempty"`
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
	return nil
}
