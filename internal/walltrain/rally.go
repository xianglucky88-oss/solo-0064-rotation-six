package walltrain

// Team 名称：home 为训练方（出手方），away 为发球/对面一方。
const (
	Home = "home"
	Away = "away"
)

// Action 是一球的指令。
//   - search：由工作台在给定线路类型里找一条避开所有拦网人的线路；
//     找不到即进攻失误。Modes 为空时按直攻、借左、借右顺序搜索。
//   - lock：教练手动锁定一条具体线路；合法但遇拦网也算出手，按失误处理，
//     出手后不改落点或线路。
type Action struct {
	Kind    string `json:"kind"`
	Modes   []Mode `json:"modes,omitempty"`
	Mode    Mode   `json:"mode,omitempty"`
	Landing *Point `json:"landing,omitempty"`
}

// Rally 保存一球结算后可核对的全部信息。
type Rally struct {
	Number   int      `json:"number"`
	Server   string   `json:"server"`
	Action   string   `json:"action"`
	Route    *Route   `json:"route,omitempty"`
	NoRoute  bool     `json:"noRoute,omitempty"`
	Reason   string   `json:"reason"`
	Winner   string   `json:"winner"`
	Home     int      `json:"home"`
	Away     int      `json:"away"`
	Blockers []string `json:"blockers,omitempty"`
}

// Session 是一次训练的完整请求状态，保存重开即可核对历史线路与比分。
type Session struct {
	Scenario Scenario `json:"scenario"`
	Server   string   `json:"server"`
	Home     int      `json:"home"`
	Away     int      `json:"away"`
	Rallies  []Rally  `json:"rallies"`
	Actions  []Action `json:"actions"`
}

// Result 是处理完本批动作后的状态。
type Result struct {
	Server    string  `json:"server"`
	Home      int     `json:"home"`
	Away      int     `json:"away"`
	Rallies   []Rally `json:"rallies"`
	LastRoute *Route  `json:"lastRoute,omitempty"`
	NoRoute   bool    `json:"noRoute,omitempty"`
	Message   string  `json:"message"`
}

func validateAction(a Action) error {
	switch a.Kind {
	case "search":
		for _, m := range a.Modes {
			if m != ModeDirect && m != ModeLeft && m != ModeRight {
				return errorf("未知线路类型 %q", m)
			}
		}
	case "lock":
		if a.Mode != ModeDirect && a.Mode != ModeLeft && a.Mode != ModeRight {
			return errorf("锁定线路必须给出直攻、借左墙或借右墙")
		}
		if a.Landing == nil {
			return errorf("锁定线路必须给出具体落点")
		}
	default:
		return errorf("动作类型必须是 search 或 lock")
	}
	return nil
}

// Run 校验场景并依次结算动作，每球只结一分，按原规则换发。
func Run(in Session) (Result, error) {
	if err := validateScenario(in.Scenario); err != nil {
		return Result{}, err
	}
	server := in.Server
	if server != Home && server != Away {
		server = Away
	}
	home, away := in.Home, in.Away
	rallies := append([]Rally(nil), in.Rallies...)
	if len(in.Actions) > 200 {
		return Result{}, errorf("一次最多结算 200 球")
	}
	var last *Route
	noRoute := false
	message := ""
	for i, a := range in.Actions {
		if err := validateAction(a); err != nil {
			return Result{}, errorf("第 %d 球：%s", len(rallies)+1, err.Error())
		}
		rally, route, found := play(in.Scenario, a, server, home, away, len(rallies)+1)
		rallies = append(rallies, rally)
		home, away, server = rally.Home, rally.Away, nextServer(server, rally.Winner)
		last, noRoute = route, !found
		if i == len(in.Actions)-1 {
			message = rally.Reason
		}
	}
	return Result{
		Server:    server,
		Home:      home,
		Away:      away,
		Rallies:   rallies,
		LastRoute: last,
		NoRoute:   noRoute,
		Message:   message,
	}, nil
}

// play 结算一球，返回回合记录、实际线路，以及搜索动作是否找到线路。
func play(s Scenario, a Action, server string, home, away, number int) (Rally, *Route, bool) {
	rally := Rally{Number: number, Server: server, Action: a.Kind}
	var route Route
	found := true
	switch a.Kind {
	case "search":
		r, ok := Search(s, a.Modes)
		if !ok {
			found = false
			rally.NoRoute = true
			rally.Reason = "无路可避：所有允许线路的可画落区都会过拦网手"
			rally.Route = nil
			return finishRally(rally, server, home, away, Away), nil, false
		}
		route = r
	default:
		route = evaluate(s, a.Mode, *a.Landing)
	}
	rally.Route = &route
	rally.Blockers = route.BlockedBy
	if route.Legal && len(route.BlockedBy) == 0 {
		rally.Reason = successReason(route.Mode)
		rally.Winner = Home
	} else {
		rally.Reason = "进攻失误：" + route.Reason
		rally.Winner = Away
	}
	return finishRally(rally, server, home, away, rally.Winner), &route, found
}

func finishRally(r Rally, server string, home, away int, winner string) Rally {
	if winner == Home {
		home++
	} else {
		away++
	}
	r.Winner = winner
	r.Home, r.Away = home, away
	return r
}

// nextServer 实现排球原换发规则：得分者获得下一球发球权。
func nextServer(current, winner string) string {
	_ = current
	return winner
}

func successReason(m Mode) string {
	switch m {
	case ModeLeft:
		return "借左墙一攻打成，过网点避开全部拦网"
	case ModeRight:
		return "借右墙一攻打成，过网点避开全部拦网"
	default:
		return "直攻打成，过网点避开全部拦网"
	}
}
