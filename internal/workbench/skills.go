package workbench

func serveGrade(p Player) int   { return p.Serve }
func receiveGrade(p Player) int { return p.Receive }
func setGrade(p Player) int     { return p.Set }
func hitGrade(p Player) int     { return p.Hit }
func blockGrade(p Player) int   { return p.Block }
func limit(x float64) float64   { return max(.03, min(.97, x)) }
