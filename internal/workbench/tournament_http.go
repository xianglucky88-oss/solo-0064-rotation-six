package workbench

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// tournamentDoc 是循环赛工作台与分析接口共用的赛事文档：
// 三支登记队伍（含各自名单）+ 三场对阵；每场对阵携带逐球操作的
// 种子与指令序列，比分始终由 /api/run 同款引擎从序列重算。
type tournamentDoc struct {
	Target   int                    `json:"target"`
	Teams    []tournamentTeamDoc    `json:"teams"`
	Fixtures []tournamentFixtureDoc `json:"fixtures"`
}

type tournamentTeamDoc struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Players []Player `json:"players"`
}

type tournamentFixtureDoc struct {
	ID      string   `json:"id"`
	HomeID  string   `json:"homeId"`
	AwayID  string   `json:"awayId"`
	Seed    int64    `json:"seed"`
	Actions []Action `json:"actions"`
}

type tournamentFixtureView struct {
	ID        string         `json:"id"`
	HomeID    string         `json:"homeId"`
	AwayID    string         `json:"awayId"`
	HomeScore int            `json:"homeScore"`
	AwayScore int            `json:"awayScore"`
	Scores    map[string]int `json:"scores"`
	WinnerID  string         `json:"winnerId"`
	Finished  bool           `json:"finished"`
	Run       result         `json:"run"`
}

type tournamentResponse struct {
	Analysis
	Fixtures []tournamentFixtureView `json:"fixtures"`
}

func validateTournamentDoc(doc tournamentDoc) error {
	if doc.Target < 5 || doc.Target > 25 {
		return fmt.Errorf("赛事目标分需在 5–25 之间")
	}
	if len(doc.Teams) != 3 {
		return fmt.Errorf("循环赛需要恰好三支自定义队伍，got %d", len(doc.Teams))
	}
	teamIDs := map[string]bool{}
	teamNames := map[string]bool{}
	for _, t := range doc.Teams {
		if t.ID == "" {
			return fmt.Errorf("队伍缺少 id")
		}
		if teamIDs[t.ID] {
			return fmt.Errorf("队伍 id 重复：%s", t.ID)
		}
		teamIDs[t.ID] = true
		if t.Name == "" {
			return fmt.Errorf("队伍 %s 缺少名称", t.ID)
		}
		if teamNames[t.Name] {
			return fmt.Errorf("队伍名称重复：%s", t.Name)
		}
		teamNames[t.Name] = true
		if len(t.Players) < 6 || len(t.Players) > 10 {
			return fmt.Errorf("队伍 %s 名单需 6–10 人", t.Name)
		}
		if err := validateRoster(t.Players, "队伍「"+t.Name+"」"); err != nil {
			return err
		}
	}
	if len(doc.Fixtures) != 3 {
		return fmt.Errorf("三支队伍循环赛应有恰好三场对阵，got %d", len(doc.Fixtures))
	}
	seenPairs := map[string]bool{}
	fixtureIDs := map[string]bool{}
	for i, f := range doc.Fixtures {
		if f.ID == "" {
			return fmt.Errorf("第 %d 场对阵缺少 id", i+1)
		}
		if fixtureIDs[f.ID] {
			return fmt.Errorf("对阵 id 重复：%s", f.ID)
		}
		fixtureIDs[f.ID] = true
		if !teamIDs[f.HomeID] || !teamIDs[f.AwayID] {
			return fmt.Errorf("对阵 %s 引用了未登记的队伍", f.ID)
		}
		if f.HomeID == f.AwayID {
			return fmt.Errorf("对阵 %s 的两支队伍不能相同", f.ID)
		}
		pair := pairKey(f.HomeID, f.AwayID)
		if seenPairs[pair] {
			return fmt.Errorf("对阵 %s 与另一场重复：每对队伍只打一场", f.ID)
		}
		seenPairs[pair] = true
		if len(f.Actions) > 60 {
			return fmt.Errorf("对阵 %s 回放最多 60 球", f.ID)
		}
	}
	wantPairs := map[string]bool{
		pairKey(doc.Teams[0].ID, doc.Teams[1].ID): true,
		pairKey(doc.Teams[0].ID, doc.Teams[2].ID): true,
		pairKey(doc.Teams[1].ID, doc.Teams[2].ID): true,
	}
	for p := range wantPairs {
		if !seenPairs[p] {
			return fmt.Errorf("循环赛缺少对阵 %s", p)
		}
	}
	return nil
}

func pairKey(a, b string) string {
	if a > b {
		return b + "|" + a
	}
	return a + "|" + b
}

// processTournament 重算每场对阵并完成排名与争位分析。
func processTournament(doc tournamentDoc) (tournamentResponse, error) {
	if err := validateTournamentDoc(doc); err != nil {
		return tournamentResponse{}, err
	}
	teamByID := map[string]tournamentTeamDoc{}
	analysisTeams := make([]TournamentTeam, 0, 3)
	for _, t := range doc.Teams {
		teamByID[t.ID] = t
		analysisTeams = append(analysisTeams, TournamentTeam{ID: t.ID, Name: t.Name})
	}
	states := make([]FixtureState, 0, len(doc.Fixtures))
	views := make([]tournamentFixtureView, 0, len(doc.Fixtures))
	for _, f := range doc.Fixtures {
		home := teamByID[f.HomeID]
		away := teamByID[f.AwayID]
		seed := f.Seed
		if seed == 0 {
			seed = defaultFixtureSeed(f.ID)
		}
		req := request{
			Seed:        seed,
			Target:      doc.Target,
			Players:     home.Players,
			AwayPlayers: away.Players,
			Actions:     f.Actions,
		}
		out, err := run(req)
		if err != nil {
			return tournamentResponse{}, fmt.Errorf("对阵 %s（%s vs %s）：%w", f.ID, home.Name, away.Name, err)
		}
		finished := out.Winner != ""
		winnerID := ""
		if finished {
			if out.Winner == "home" {
				winnerID = f.HomeID
			} else {
				winnerID = f.AwayID
			}
		}
		states = append(states, FixtureState{
			ID: f.ID, A: f.HomeID, B: f.AwayID,
			ScoreA: out.Home, ScoreB: out.Away, Finished: finished,
		})
		views = append(views, tournamentFixtureView{
			ID: f.ID, HomeID: f.HomeID, AwayID: f.AwayID,
			HomeScore: out.Home, AwayScore: out.Away,
			Scores:   map[string]int{f.HomeID: out.Home, f.AwayID: out.Away},
			WinnerID: winnerID, Finished: finished, Run: out,
		})
	}
	analysis := AnalyzeTournament(doc.Target, analysisTeams, states)
	return tournamentResponse{Analysis: analysis, Fixtures: views}, nil
}

func defaultFixtureSeed(id string) int64 {
	var h int64 = 20261201
	for _, r := range id {
		h = h*31 + int64(r)
	}
	if h < 0 {
		h = -h
	}
	return 1 + h%99999998
}

func tournamentAnalyzeHTTP(w http.ResponseWriter, r *http.Request) {
	var doc tournamentDoc
	body := http.MaxBytesReader(w, r.Body, 32<<20)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&doc); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			reply(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "JSON 超过 32 MiB"})
			return
		}
		reply(w, http.StatusBadRequest, map[string]string{"error": "无效赛事请求：" + err.Error()})
		return
	}
	if decoder.Decode(new(any)) != io.EOF {
		reply(w, http.StatusBadRequest, map[string]string{"error": "请求必须只有一个 JSON 对象"})
		return
	}
	out, err := processTournament(doc)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	reply(w, http.StatusOK, out)
}

func tournamentDemoHTTP(w http.ResponseWriter, r *http.Request) {
	variant := r.URL.Query().Get("variant")
	if variant == "" {
		variant = "lead-4-2"
	}
	doc, err := demoTournament(variant)
	if err != nil {
		reply(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	reply(w, http.StatusOK, doc)
}
