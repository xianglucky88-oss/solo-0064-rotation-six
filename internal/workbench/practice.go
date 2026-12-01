package workbench

import (
	"fmt"
	"math"
)

// The normal rally reception uses a perturbation of (rand-0.5)*0.46, so the
// original span is -0.23 to +0.23. The drill splits that span into 21 equally
// spaced levels with both ends usable.
const (
	practiceLevelMin   = -0.23
	practiceLevelMax   = 0.23
	practiceLevels     = 21
	practiceHardLine   = 0.45
	practiceMidLine    = 0.70
	practiceBallCount  = 6
	practiceFatigueCap = 40
)

// PracticeConfig is the pre-rally reception drill requested by the coach.
// Leads are zero-based roster indices, the same indices used by swaps and by
// the bench in API responses. Before is the number of formal balls already
// played when the drill is held; the drill is computed from the state after
// exactly Before balls, so balls at that index and later are "after practice".
type PracticeConfig struct {
	Before    int     `json:"before"`
	DeepLead  int     `json:"deepLead"`
	ShortLead int     `json:"shortLead"`
	PassLine  float64 `json:"passLine"`
	Adopt     string  `json:"adopt,omitempty"`
	AdoptLead *int    `json:"adoptLead,omitempty"`
}

func (p *PracticeConfig) validPassLine() bool {
	return math.Abs(p.PassLine-practiceHardLine) < 1e-9 ||
		math.Abs(p.PassLine-practiceMidLine) < 1e-9
}

func (p *PracticeConfig) validAdopt() bool {
	return p.Adopt == "" || p.Adopt == "deep" || p.Adopt == "short"
}

func (p *PracticeConfig) validLeads(players int) bool {
	return p.DeepLead >= 0 && p.DeepLead < players &&
		p.ShortLead >= 0 && p.ShortLead < players
}

func (p *PracticeConfig) validAdoptLead(players int) bool {
	return p.AdoptLead == nil || (*p.AdoptLead >= 0 && *p.AdoptLead < players)
}

func practiceLevel(index int) float64 {
	level := practiceLevelMin + (practiceLevelMax-practiceLevelMin)*
		float64(index)/float64(practiceLevels-1)
	// Trim binary float noise so the 21 levels read as -0.230 … 0.230.
	return math.Round(level*1000) / 1000
}

// practiceLabel classifies a quality: below 0.45 is hard, 0.45 up to but not
// including 0.70 is medium, the rest is easy.
func practiceLabel(quality float64) string {
	switch {
	case quality < practiceHardLine-1e-9:
		return "难"
	case quality < practiceMidLine-1e-9:
		return "中"
	default:
		return "易"
	}
}

// practicePass reports whether a reception quality reaches the coach's line.
// Equality reaches it.
func practicePass(quality, line float64) bool { return quality+1e-9 >= line }

// practiceQuality mirrors the rally reception formula with a fixed
// perturbation instead of a random draw. formation is "balanced", "deep" or
// "short"; balanced has no formation adjustment.
func practiceQuality(receive, fatigue int, formation string, pressure, perturbation float64) float64 {
	skill := float64(receive-fatigue/2) / 100
	switch formation {
	case "deep":
		skill += .12 * (pressure - .55)
	case "short":
		skill += .12 * (.55 - pressure)
	}
	return limit(.5 + skill*.55 - pressure*.55 + perturbation)
}

func courtPosition(line [6]int, player int) int {
	for slot, index := range line {
		if index == player {
			return slot + 1
		}
	}
	return 0
}

func practiceFatigue(base, position int) int {
	return min(practiceFatigueCap, base+position)
}

// PracticeLead is one of the two designated receivers.
type PracticeLead struct {
	Index    int    `json:"index"`
	Position int    `json:"position"`
	Name     string `json:"name"`
}

type PracticeLevel struct {
	Index        int     `json:"index"`
	Perturbation float64 `json:"perturbation"`
	Quality      float64 `json:"quality"`
	Label        string  `json:"label"`
}

type PracticeCounts struct {
	Hard   int `json:"hard"`
	Medium int `json:"medium"`
	Easy   int `json:"easy"`
}

// PracticeBall is one of the six drill balls, judged under the accumulated
// drill fatigue of its position in the order.
type PracticeBall struct {
	Position     int     `json:"position"`
	LevelIndex   int     `json:"levelIndex"`
	Perturbation float64 `json:"perturbation"`
	Label        string  `json:"label"`
	DeepFatigue  int     `json:"deepFatigue"`
	ShortFatigue int     `json:"shortFatigue"`
	DeepQuality  float64 `json:"deepQuality"`
	ShortQuality float64 `json:"shortQuality"`
	DeepPass     bool    `json:"deepPass"`
	ShortPass    bool    `json:"shortPass"`
	Difference   bool    `json:"difference"`
	Passing      string  `json:"passing"`
}

type PracticeReport struct {
	Before          int             `json:"before"`
	Status          string          `json:"status"`
	Message         string          `json:"message"`
	Server          string          `json:"server"`
	Pressure        float64         `json:"pressure"`
	PassLine        float64         `json:"passLine"`
	DeepLead        PracticeLead    `json:"deepLead"`
	ShortLead       PracticeLead    `json:"shortLead"`
	Lineup          []Spot          `json:"lineup"`
	Levels          []PracticeLevel `json:"levels"`
	Counts          PracticeCounts  `json:"counts"`
	Balls           []PracticeBall  `json:"balls"`
	DeepPassCount   int             `json:"deepPassCount"`
	ShortPassCount  int             `json:"shortPassCount"`
	DifferenceCount int             `json:"differenceCount"`
	Adopted         string          `json:"adopted,omitempty"`
	AdoptLead       *PracticeLead   `json:"adoptLead,omitempty"`
	Pending         bool            `json:"pending"`
	Consumed        bool            `json:"consumed"`
	ConsumedBall    int             `json:"consumedBall,omitempty"`
}

// practicePlan classifies the 21 perturbation levels from the lineup, fatigue
// and serving pressure at the drill point, then searches every legal selection
// (two distinct levels from each of hard, medium and easy) and every ordering
// for the one where the most balls are passed by exactly one group.
//
// Both groups start from the fatigue they bring into the drill. Each received
// ball adds one point of basic match fatigue to all six on court, so the k-th
// ball is judged with k-1 points of accumulated drill fatigue. Drill fatigue
// never touches the match.
func practicePlan(m *match, cfg *PracticeConfig) (*PracticeReport, error) {
	deepPosition := courtPosition(m.line, cfg.DeepLead)
	if deepPosition == 0 {
		return nil, fmt.Errorf("深接负责人必须是开练时场上的六人之一")
	}
	shortPosition := courtPosition(m.line, cfg.ShortLead)
	if shortPosition == 0 {
		return nil, fmt.Errorf("短接负责人必须是开练时场上的六人之一")
	}

	pressure := m.servingPressure()
	balancedSkill := (m.grade(4, receiveGrade) + m.grade(5, receiveGrade)) / 2

	report := &PracticeReport{
		Before:    cfg.Before,
		Status:    "planned",
		Server:    m.server,
		Pressure:  pressure,
		PassLine:  cfg.PassLine,
		DeepLead:  PracticeLead{Index: cfg.DeepLead, Position: deepPosition, Name: m.players[cfg.DeepLead].Name},
		ShortLead: PracticeLead{Index: cfg.ShortLead, Position: shortPosition, Name: m.players[cfg.ShortLead].Name},
		Lineup:    spots(m.line[:], m.players, m.fatigue),
		Levels:    make([]PracticeLevel, 0, practiceLevels),
		Balls:     []PracticeBall{},
	}

	groups := map[string][]int{"难": {}, "中": {}, "易": {}}
	for index := 0; index < practiceLevels; index++ {
		perturbation := practiceLevel(index)
		quality := limit(.5 + balancedSkill*.55 - pressure*.55 + perturbation)
		label := practiceLabel(quality)
		report.Levels = append(report.Levels, PracticeLevel{index, perturbation, quality, label})
		groups[label] = append(groups[label], index)
	}
	report.Counts = PracticeCounts{len(groups["难"]), len(groups["中"]), len(groups["易"])}
	if report.Counts.Hard < 2 || report.Counts.Medium < 2 || report.Counts.Easy < 2 {
		report.Status = "insufficient"
		report.Message = fmt.Sprintf(
			"难 %d 档、中 %d 档、易 %d 档，每组各取两颗不同档位的球凑不齐，暂不开练。",
			report.Counts.Hard, report.Counts.Medium, report.Counts.Easy)
		return report, nil
	}

	// Position p is judged with p points of accumulated drill fatigue. Both
	// groups accumulate identically, so one table serves both sides.
	var deepPass, shortPass [practiceLevels][practiceBallCount]bool
	var deepQuality, shortQuality [practiceLevels][practiceBallCount]float64
	for index := 0; index < practiceLevels; index++ {
		perturbation := practiceLevel(index)
		for position := 0; position < practiceBallCount; position++ {
			deepQuality[index][position] = practiceQuality(
				m.players[cfg.DeepLead].Receive,
				practiceFatigue(m.fatigue[cfg.DeepLead], position),
				"deep", pressure, perturbation)
			shortQuality[index][position] = practiceQuality(
				m.players[cfg.ShortLead].Receive,
				practiceFatigue(m.fatigue[cfg.ShortLead], position),
				"short", pressure, perturbation)
			deepPass[index][position] = practicePass(deepQuality[index][position], cfg.PassLine)
			shortPass[index][position] = practicePass(shortQuality[index][position], cfg.PassLine)
		}
	}

	bestCount := -1
	var bestOrder [practiceBallCount]int
	hards, mids, easys := groups["难"], groups["中"], groups["易"]
search:
	for a := 0; a < len(hards); a++ {
		for b := a + 1; b < len(hards); b++ {
			for c := 0; c < len(mids); c++ {
				for d := c + 1; d < len(mids); d++ {
					for e := 0; e < len(easys); e++ {
						for f := e + 1; f < len(easys); f++ {
							selection := [practiceBallCount]int{
								hards[a], hards[b], mids[c], mids[d], easys[e], easys[f]}
							count, order := bestOrdering(selection, &deepPass, &shortPass)
							if count > bestCount {
								bestCount, bestOrder = count, order
							}
							if bestCount == practiceBallCount {
								break search
							}
						}
					}
				}
			}
		}
	}

	for position, level := range bestOrder {
		ball := PracticeBall{
			Position:     position + 1,
			LevelIndex:   level,
			Perturbation: practiceLevel(level),
			Label:        report.Levels[level].Label,
			DeepFatigue:  practiceFatigue(m.fatigue[cfg.DeepLead], position),
			ShortFatigue: practiceFatigue(m.fatigue[cfg.ShortLead], position),
			DeepQuality:  deepQuality[level][position],
			ShortQuality: shortQuality[level][position],
			DeepPass:     deepPass[level][position],
			ShortPass:    shortPass[level][position],
		}
		ball.Difference = ball.DeepPass != ball.ShortPass
		switch {
		case ball.Difference && ball.DeepPass:
			ball.Passing = "deep"
		case ball.Difference:
			ball.Passing = "short"
		case ball.DeepPass:
			ball.Passing = "both"
		default:
			ball.Passing = "none"
		}
		if ball.DeepPass {
			report.DeepPassCount++
		}
		if ball.ShortPass {
			report.ShortPassCount++
		}
		if ball.Difference {
			report.DifferenceCount++
		}
		report.Balls = append(report.Balls, ball)
	}
	if report.DifferenceCount == 0 {
		report.Message = "六球已凑齐，但没有仅一组达标的球；仍可开练。"
	} else {
		report.Message = fmt.Sprintf("六球已凑齐，仅一组达标的球有 %d 颗。", report.DifferenceCount)
	}
	return report, nil
}

// bestOrdering exhaustively orders one six-ball selection and returns the
// ordering with the most balls passed by exactly one group. Later balls are
// judged with the fatigue accumulated in earlier positions of the same order,
// so the same six levels can score differently when reordered.
func bestOrdering(selection [practiceBallCount]int, deepPass, shortPass *[practiceLevels][practiceBallCount]bool) (int, [practiceBallCount]int) {
	bestCount := -1
	var best, order [practiceBallCount]int
	var used [practiceBallCount]bool
	var walk func(position, count int)
	walk = func(position, count int) {
		if position == practiceBallCount {
			if count > bestCount {
				bestCount, best = count, order
			}
			return
		}
		for i := 0; i < practiceBallCount; i++ {
			if used[i] {
				continue
			}
			used[i] = true
			level := selection[i]
			order[position] = level
			add := 0
			if deepPass[level][position] != shortPass[level][position] {
				add = 1
			}
			walk(position+1, count+add)
			used[i] = false
		}
	}
	walk(0, 0)
	return bestCount, best
}

// startPractice plans the drill and, when the coach adopted a group, arms it
// for the next formal home reception. Arming happens at the drill point, so
// only balls at index Before and later can spend it.
func (m *match) startPractice(cfg *PracticeConfig) (*PracticeReport, error) {
	report, err := practicePlan(m, cfg)
	if err != nil {
		return nil, err
	}
	if report.Status != "planned" {
		if cfg.Adopt != "" {
			report.Message += " 未能开练，采用分工已忽略。"
		}
		return report, nil
	}
	if cfg.Adopt == "" {
		return report, nil
	}
	receiver := cfg.DeepLead
	if cfg.Adopt == "short" {
		receiver = cfg.ShortLead
	}
	if cfg.AdoptLead != nil {
		receiver = *cfg.AdoptLead
	}
	m.practiceArmed = true
	m.practiceSide = cfg.Adopt
	m.practiceReceiver = receiver
	m.practiceConsumed = false
	m.practiceConsumedBall = 0
	report.Adopted = cfg.Adopt
	report.AdoptLead = &PracticeLead{
		Index:    receiver,
		Position: courtPosition(m.line, receiver),
		Name:     m.players[receiver].Name,
	}
	report.Pending = true
	return report, nil
}

// finishPractice records whether the armed formation was spent by a formal
// home reception.
func (m *match) finishPractice(report *PracticeReport) {
	if report == nil || report.Status != "planned" || report.Adopted == "" {
		return
	}
	if m.practiceConsumed {
		report.Pending = false
		report.Consumed = true
		report.ConsumedBall = m.practiceConsumedBall
		report.Message += fmt.Sprintf(" 采用的分工已在第 %d 球正式接发用完。", m.practiceConsumedBall)
		return
	}
	if m.winner != "" {
		report.Pending = false
		report.Message += " 比赛已结束，采用的分工未再使用。"
		return
	}
	report.Pending = true
	report.Message += " 采用的分工等待主队下一次正式接发。"
}

// adoptionPending reports whether this ball is the formal home reception that
// must spend the armed formation.
func (m *match) adoptionPending() bool {
	return m.server == "away" && m.practiceArmed && !m.practiceConsumed
}

// checkAdoption refuses to play the formal ball while the designated receiver
// is off court. It runs after the ball's swap and before any random draw, so
// the ball's sampling is untouched until the coach reselects or withdraws.
func (m *match) checkAdoption() error {
	if !m.adoptionPending() || courtPosition(m.line, m.practiceReceiver) != 0 {
		return nil
	}
	return fmt.Errorf("采用的接发人 %s 已被换下，请先重选接发人或撤回分工",
		m.players[m.practiceReceiver].Name)
}
