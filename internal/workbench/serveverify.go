package workbench

import (
	"fmt"
)

// ServePassDetail records the actual first pass of the player who took a
// served ball and the subsequent 一攻 resolution.
type ServePassDetail struct {
	PlayerIndex  int     `json:"playerIndex"`
	PlayerName   string  `json:"playerName"`
	Slot         int     `json:"slot"`
	Fatigue      int     `json:"fatigue"`
	Receive      int     `json:"receive"`
	Pressure     float64 `json:"pressure"`
	Pass         float64 `json:"pass"`
	SetQuality   float64 `json:"setQuality,omitempty"`
	AttackStyle  string  `json:"attackStyle,omitempty"`
	AttackChance float64 `json:"attackChance,omitempty"`
	BlockChance  float64 `json:"blockChance,omitempty"`
	Roll         float64 `json:"roll,omitempty"`
	EntersAttack bool    `json:"entersAttack"`
}

// ServeVerifyCase is one real served ball from one side, with the coach's aim,
// the drawn offset, the actual landing, the actual receiver and the settlement.
type ServeVerifyCase struct {
	Number      int              `json:"number"`
	ServerSide  string           `json:"serverSide"`
	ServerName  string           `json:"serverName"`
	ServerSlot  int              `json:"serverSlot"`
	ReceiveSide string           `json:"receiveSide"`
	Aim         Vec2             `json:"aim"`
	Offset      OffsetDraw       `json:"offset"`
	Court       Box              `json:"court"`
	Receivers   []ReceiverZone   `json:"receivers"`
	Ball        ServeBallResult  `json:"ball"`
	Pass        *ServePassDetail `json:"pass,omitempty"`
	Winner      string           `json:"winner"` // home | away
	Reason      string           `json:"reason"`
}

// ServeVerifyReport is the two-ball cross-check: home serves once and away
// serves once. The home-serve case contains the required ball that lands on a
// court line and is reachable only by the neighbouring teammate.
type ServeVerifyReport struct {
	Seed    int64             `json:"seed"`
	Cases   []ServeVerifyCase `json:"cases"`
	Message string            `json:"message"`
}

// BuildServeVerification constructs the deterministic two-side check from the
// project roster. It uses a throwaway match seeded with seed only for the
// pass/attack formulas; the serve-planning analysis itself remains a pure
// geometric function and never consumes the formal /api/run stream.
func BuildServeVerification(seed int64) (*ServeVerifyReport, error) {
	if seed == 0 {
		seed = 20261201
	}
	base := demo()
	m := newMatch(request{Seed: seed, Target: 11, Players: base.Players})

	// ---- Case 1: home serves, away receives -------------------------------
	// The special ball lands at (0,3), exactly on the left court line. The
	// away primary (slot 4, 望) covers [0.6,2.6]x[1.6,4.4] and cannot reach
	// x=0; the neighbouring teammate (slot 5, 青) covers the line edge with
	// [0,1.4]x[1.8,4.2], so 青 takes it and runs the actual first pass.
	court1 := Box{MinX: 0, MinY: 0, MaxX: 6, MaxY: 6}
	awayPrimary := ReceiverZone{
		ID: "away-slot4", Name: visitors[m.awayLine[3]].Name, Slot: 4, Primary: true,
		Rects: []Box{{MinX: 0.6, MinY: 1.6, MaxX: 2.6, MaxY: 4.4}},
	}
	awayBackup := ReceiverZone{
		ID: "away-slot5", Name: visitors[m.awayLine[4]].Name, Slot: 5,
		Rects: []Box{{MinX: 0, MinY: 1.8, MaxX: 1.4, MaxY: 4.2}},
	}
	aim1 := Vec2{X: 0.4, Y: 3}
	offset1 := OffsetDraw{DX: -0.4, DY: 0}
	land1 := aim1.add(offset1.vec())
	ball1 := classifyLanding(court1, []ReceiverZone{awayPrimary, awayBackup}, land1)
	ball1.Index, ball1.Count = 0, 1
	ball1.Offset, ball1.Aim = offset1.vec(), aim1
	case1 := ServeVerifyCase{
		Number: 1, ServerSide: "home", ServerName: m.players[m.line[0]].Name, ServerSlot: 1,
		ReceiveSide: "away", Aim: aim1, Offset: offset1, Court: court1,
		Receivers: []ReceiverZone{awayPrimary, awayBackup}, Ball: ball1,
	}
	if ball1.Outcome != ServeResultAttack || ball1.Receiver == nil ||
		ball1.Receiver.Role != "backup" || !ball1.OnCourtLine || !ball1.Receiver.OnEdge {
		return nil, fmt.Errorf("核对用例一构造失败：%+v", ball1)
	}
	// Actual first pass of the backup receiver 青 (away slot 5 = awayLine[4]).
	receiverIndex := m.awayLine[4]
	player := visitors[receiverIndex]
	m.server = "home"
	pressure1 := m.servingPressure()
	pass1 := m.receive(Action{Receive: "balanced", Attack: "wing", Block: "read"}, pressure1)
	detail1 := &ServePassDetail{
		PlayerIndex: receiverIndex, PlayerName: player.Name, Slot: 5,
		Fatigue: 0, Receive: player.Receive,
		Pressure: pressure1, Pass: pass1, EntersAttack: true,
		AttackStyle: "wing",
	}
	setQ1 := m.set(pass1, false)
	attackChance1 := m.attackChance("wing", setQ1, false)
	blockChance1 := m.block("read", "wing", false)
	roll1 := m.random.Float64()
	detail1.SetQuality, detail1.AttackChance, detail1.BlockChance, detail1.Roll = setQ1, attackChance1, blockChance1, roll1
	case1.Pass = detail1
	case1.Winner, case1.Reason = "home", "一攻被拦防转回，发球方得分"
	if pass1 >= .145 && roll1 < limit(attackChance1-blockChance1) {
		case1.Winner, case1.Reason = "away", "邻近队友接起压线球，用其实际一传组织一攻得分"
	}

	// ---- Case 2: away serves, home receives -------------------------------
	// Aim (3,3) with a zero offset lands in the gap between the two home
	// receivers' strips: in bounds but nobody can reach -> 漏接, server point.
	court2 := Box{MinX: 0, MinY: 0, MaxX: 6, MaxY: 6}
	homePrimary := ReceiverZone{
		ID: "home-slot4", Name: m.players[m.line[3]].Name, Slot: 4, Primary: true,
		Rects: []Box{{MinX: 0, MinY: 1, MaxX: 2, MaxY: 5}},
	}
	homeBackup := ReceiverZone{
		ID: "home-slot5", Name: m.players[m.line[4]].Name, Slot: 5,
		Rects: []Box{{MinX: 4, MinY: 1, MaxX: 6, MaxY: 5}},
	}
	aim2 := Vec2{X: 3, Y: 3}
	offset2 := OffsetDraw{DX: 0, DY: 0}
	land2 := aim2.add(offset2.vec())
	ball2 := classifyLanding(court2, []ReceiverZone{homePrimary, homeBackup}, land2)
	ball2.Index, ball2.Count = 0, 1
	ball2.Offset, ball2.Aim = offset2.vec(), aim2
	case2 := ServeVerifyCase{
		Number: 2, ServerSide: "away", ServerName: visitors[m.awayLine[0]].Name, ServerSlot: 1,
		ReceiveSide: "home", Aim: aim2, Offset: offset2, Court: court2,
		Receivers: []ReceiverZone{homePrimary, homeBackup}, Ball: ball2,
		Winner: "away", Reason: "界内无人可接，漏接，发球方得分",
	}
	if ball2.Outcome != ServeResultMissed {
		return nil, fmt.Errorf("核对用例二构造失败：%+v", ball2)
	}

	report := &ServeVerifyReport{
		Seed:    seed,
		Cases:   []ServeVerifyCase{case1, case2},
		Message: "双方各发一球已按同一套几何与结算规则核对：第 1 球压左边线且仅邻近队友（青）能接，接起后用其实际一传进入一攻；第 2 球落在两区交界空隙，记漏接。",
	}
	return report, nil
}
