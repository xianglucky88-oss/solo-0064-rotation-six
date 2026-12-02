package workbench

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
)

// A duel is one shared match watched by two coaches in two browsers. Each
// coach owns one side and can only see their own pending tactics; the
// opponent's pending tactics never leave the server.
type duel struct {
	mu        sync.Mutex
	id        string
	seed      int64
	target    int
	players   []Player
	match     *match
	ball      int // 1-based number of the next (pending) ball
	tokens    map[string]string
	picks     map[string]duelPick
	confirmed map[string]bool
	rallies   []Rally
}

type duelPick struct {
	Version int    `json:"version"`
	Receive string `json:"receive,omitempty"`
	Attack  string `json:"attack,omitempty"`
	Block   string `json:"block,omitempty"`
}

func (p duelPick) tactics() Tactics {
	t := Tactics{Receive: p.Receive, Attack: p.Attack, Block: p.Block}
	if !validReceive(t.Receive) {
		t.Receive = "balanced"
	}
	if !validAttack(t.Attack) {
		t.Attack = "wing"
	}
	if !validBlock(t.Block) {
		t.Block = "read"
	}
	return t
}

type duelView struct {
	ID            string       `json:"id"`
	Role          string       `json:"role"`
	Ball          int          `json:"ball"`
	Seed          int64        `json:"seed"`
	Target        int          `json:"target"`
	Home          int          `json:"home"`
	Away          int          `json:"away"`
	Server        string       `json:"server"`
	Winner        string       `json:"winner"`
	Settled       int          `json:"settled"`
	BothConfirmed bool         `json:"bothConfirmed"`
	You           duelSelf     `json:"you"`
	Opponent      duelOpponent `json:"opponent"`
	HomeLineup    []Spot       `json:"homeLineup"`
	AwayLineup    []Spot       `json:"awayLineup"`
	Rallies       []Rally      `json:"rallies"`
}

type duelSelf struct {
	Pick      duelPick `json:"pick"`
	Confirmed bool     `json:"confirmed"`
}

// duelOpponent deliberately carries nothing but the confirmation flag so a
// coach can never read the other coach's pending tactics.
type duelOpponent struct {
	Confirmed bool `json:"confirmed"`
}

var (
	errDuelNotFound  = errors.New("对抗不存在")
	errDuelToken     = errors.New("对抗凭证无效")
	errDuelSeatTaken = errors.New("该教练席位已被占用")
	errDuelFinished  = errors.New("比赛已结束")
	errDuelBall      = errors.New("球号已变化，请刷新赛况")
	errDuelVersion   = errors.New("选择已更新，请刷新后重新确认")
)

type duelStore struct {
	sync.Mutex
	items map[string]*duel
}

var duels = duelStore{items: map[string]*duel{}}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func newDuel(seed int64, target int, players []Player, id string) *duel {
	m := newMatchSeed(target, players, seed)
	m.duel = true
	return &duel{
		id:        id,
		seed:      seed,
		target:    target,
		players:   players,
		match:     m,
		ball:      1,
		tokens:    map[string]string{},
		picks:     map[string]duelPick{},
		confirmed: map[string]bool{},
		rallies:   []Rally{},
	}
}

func seat(role string) (string, error) {
	if role != "home" && role != "away" {
		return "", fmt.Errorf("教练席位必须是 home 或 away")
	}
	return role, nil
}

// joinLocked adds a seat and returns its opaque token. It must hold d.mu.
func (d *duel) joinLocked(role string) (string, error) {
	if role == "" {
		if _, ok := d.tokens["home"]; !ok {
			role = "home"
		} else if _, ok := d.tokens["away"]; !ok {
			role = "away"
		} else {
			return "", errDuelSeatTaken
		}
	}
	if _, err := seat(role); err != nil {
		return "", err
	}
	if _, occupied := d.tokens[role]; occupied {
		return "", errDuelSeatTaken
	}
	token, err := randomHex(32)
	if err != nil {
		return "", err
	}
	d.tokens[role] = token
	return token, nil
}

func (d *duel) join(role string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.joinLocked(role)
}

func (d *duel) roleFor(token string) (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.roleForLocked(token)
}

// roleForLocked must be called with d.mu held.
func (d *duel) roleForLocked(token string) (string, bool) {
	if token == "" {
		return "", false
	}
	for role, value := range d.tokens {
		if value == token {
			return role, true
		}
	}
	return "", false
}

// servingTactics reports whether the given role serves the pending ball.
func (d *duel) serving(role string) bool {
	return d.match.server == role
}

func (d *duel) view(role string) duelView {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.viewLocked(role)
}

func (d *duel) viewLocked(role string) duelView {
	return duelView{
		ID:            d.id,
		Role:          role,
		Ball:          d.ball,
		Seed:          d.seed,
		Target:        d.target,
		Home:          d.match.home,
		Away:          d.match.away,
		Server:        d.match.server,
		Winner:        d.match.winner,
		Settled:       len(d.rallies),
		BothConfirmed: d.confirmed["home"] && d.confirmed["away"],
		You:           duelSelf{Pick: d.picks[role], Confirmed: d.confirmed[role]},
		Opponent:      duelOpponent{Confirmed: d.confirmed[other(role)]},
		HomeLineup:    spots(d.match.line[:], d.players, d.match.fatigue),
		AwayLineup:    spots(d.match.awayLine[:], visitors[:], make([]int, len(visitors))),
		Rallies:       append([]Rally{}, d.rallies...),
	}
}

func other(role string) string {
	if role == "home" {
		return "away"
	}
	return "home"
}

// setPickForBall is the ball-scoped variant used by the HTTP layer. A pick
// aimed at an older ball is rejected, so a late action can never alter the
// next ball.
func (d *duel) setPickForBall(role string, ball int, in duelPick) (duelView, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.match.winner != "" {
		return duelView{}, errDuelFinished
	}
	if ball != d.ball {
		return duelView{}, errDuelBall
	}
	if in.Version != d.picks[role].Version {
		return duelView{}, errDuelVersion
	}
	server := d.serving(role)
	if server {
		if !validBlock(in.Block) {
			return duelView{}, fmt.Errorf("拦网方案无效")
		}
	} else {
		if !validReceive(in.Receive) {
			return duelView{}, fmt.Errorf("接发方案无效")
		}
		if !validAttack(in.Attack) {
			return duelView{}, fmt.Errorf("进攻方案无效")
		}
	}
	in.Version++
	d.picks[role] = in
	d.confirmed[role] = false
	return d.viewLocked(role), nil
}

// confirm locks in the exact pick version the client saw. Confirming an
// already-settled ball (ball < d.ball) is an idempotent acknowledgement:
// a lost receipt can be retried without playing the ball twice and a late
// confirmation for the previous ball cannot confirm the next one.
func (d *duel) confirm(role string, ball int, version int) (duelView, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if ball < d.ball {
		return d.viewLocked(role), nil
	}
	if ball > d.ball {
		return duelView{}, errDuelBall
	}
	if d.match.winner != "" {
		return duelView{}, errDuelFinished
	}
	if d.picks[role].Version == 0 {
		return duelView{}, fmt.Errorf("请先选择本方战术")
	}
	if version != d.picks[role].Version {
		return duelView{}, errDuelVersion
	}
	if d.confirmed[role] {
		return d.viewLocked(role), nil
	}
	d.confirmed[role] = true
	if d.confirmed["home"] && d.confirmed["away"] {
		d.settleLocked()
	}
	return d.viewLocked(role), nil
}

func (d *duel) withdraw(role string, ball int) (duelView, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if ball < d.ball {
		return d.viewLocked(role), nil
	}
	if ball > d.ball {
		return duelView{}, errDuelBall
	}
	d.confirmed[role] = false
	return d.viewLocked(role), nil
}

// settleLocked plays exactly one ball from the frozen tactics of both sides.
// The caller must hold d.mu.
func (d *duel) settleLocked() {
	home := d.picks["home"].tactics()
	away := d.picks["away"].tactics()
	rally := d.match.playBall(home, away)
	d.rallies = append(d.rallies, rally)
	d.ball++
	d.picks = map[string]duelPick{}
	d.confirmed = map[string]bool{}
}

type duelConfig struct {
	Role    string   `json:"role"`
	Seed    int64    `json:"seed"`
	Target  int      `json:"target"`
	Players []Player `json:"players"`
}

func createDuel(cfg duelConfig) (*duel, string, error) {
	role, err := seat(cfg.Role)
	if err != nil {
		return nil, "", err
	}
	sample := demo()
	if cfg.Seed == 0 {
		cfg.Seed = sample.Seed
	}
	if cfg.Target == 0 {
		cfg.Target = sample.Target
	}
	if cfg.Players == nil {
		cfg.Players = sample.Players
	}
	check := request{Seed: cfg.Seed, Target: cfg.Target, Players: cfg.Players}
	if err := validate(check); err != nil {
		return nil, "", err
	}
	var id string
	for {
		id, err = randomHex(8)
		if err != nil {
			return nil, "", err
		}
		duels.Lock()
		_, busy := duels.items[id]
		duels.Unlock()
		if !busy {
			break
		}
	}
	d := newDuel(cfg.Seed, cfg.Target, cfg.Players, id)
	duels.Lock()
	duels.items[id] = d
	duels.Unlock()
	token, err := d.join(role)
	if err != nil {
		return nil, "", err
	}
	return d, token, nil
}

func findDuel(id string) (*duel, error) {
	duels.Lock()
	defer duels.Unlock()
	d, ok := duels.items[id]
	if !ok {
		return nil, errDuelNotFound
	}
	return d, nil
}
