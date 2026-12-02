package workbench

import "fmt"

// Tactics is the set of choices one coach can make for a single ball. The
// serving side only uses Block; the receiving side only uses Receive and Attack.
type Tactics struct {
	Receive string
	Attack  string
	Block   string
}

func (t Tactics) valid() error {
	if !validReceive(t.Receive) {
		return fmt.Errorf("接发方案无效")
	}
	if !validAttack(t.Attack) {
		return fmt.Errorf("进攻方案无效")
	}
	if !validBlock(t.Block) {
		return fmt.Errorf("拦网方案无效")
	}
	return nil
}

// autoTactics are the choices used by the automatic away side in the
// single-player simulator.
func (m *match) autoTactics() Tactics {
	return Tactics{Receive: "balanced", Attack: m.visitingAttack(), Block: "read"}
}
