package workbench

import "fmt"

type Action struct {
	Receive string `json:"receive"`
	Attack  string `json:"attack"`
	Block   string `json:"block"`
	Swap    *Swap  `json:"swap,omitempty"`
}

func validReceive(value string) bool {
	return value == "balanced" || value == "deep" || value == "short"
}
func validAttack(value string) bool { return value == "quick" || value == "wing" || value == "tip" }
func validBlock(value string) bool  { return value == "read" || value == "commit" || value == "spread" }

func (a Action) valid() error {
	if !validReceive(a.Receive) {
		return fmt.Errorf("接发方案无效")
	}
	if !validAttack(a.Attack) {
		return fmt.Errorf("进攻方案无效")
	}
	if !validBlock(a.Block) {
		return fmt.Errorf("拦网方案无效")
	}
	return nil
}
