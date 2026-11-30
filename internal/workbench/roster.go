package workbench

type Player struct {
	Name    string `json:"name"`
	Serve   int    `json:"serve"`
	Receive int    `json:"receive"`
	Set     int    `json:"set"`
	Hit     int    `json:"hit"`
	Block   int    `json:"block"`
}

func (p Player) valid() bool {
	for _, v := range []int{p.Serve, p.Receive, p.Set, p.Hit, p.Block} {
		if v < 1 || v > 99 {
			return false
		}
	}
	return p.Name != ""
}
