package workbench

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func postTournament(t *testing.T, handler http.Handler, doc tournamentDoc) tournamentResponse {
	t.Helper()
	body, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/tournament/analyze", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("analyze HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var out tournamentResponse
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestTournamentDemoEndpointAndExample(t *testing.T) {
	handler := Handler()
	for _, variant := range []string{"lead-4-2", "nine-nine"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/tournament/demo?variant="+variant, nil))
		if rec.Code != 200 {
			t.Fatalf("demo %s: HTTP %d %s", variant, rec.Code, rec.Body.String())
		}
		var doc tournamentDoc
		if err := json.NewDecoder(rec.Body).Decode(&doc); err != nil {
			t.Fatal(err)
		}
		out := postTournament(t, handler, doc)

		// 引擎重算必须还原示例比分。
		scores := map[string]map[string]int{}
		for _, f := range out.Fixtures {
			scores[f.ID] = f.Scores
			if f.Run.Home != f.HomeScore || f.Run.Away != f.AwayScore {
				t.Fatalf("视图比分与重算结果不一致：%+v", f)
			}
		}
		if got := scores["f-jia-yi"]; got["jia"] != 5 || got["yi"] != 3 {
			t.Fatalf("甲 5:3 乙重算失败：%v", got)
		}
		if got := scores["f-yi-bing"]; got["yi"] != 5 || got["bing"] != 0 {
			t.Fatalf("乙 5:0 丙重算失败：%v", got)
		}
		if variant == "lead-4-2" {
			if got := scores["f-jia-bing"]; got["jia"] != 2 || got["bing"] != 4 {
				t.Fatalf("丙 4:2 领先重算失败：%v", got)
			}
			if out.Standings[0].TeamID != "jia" || out.Standings[1].TeamID != "yi" {
				t.Fatalf("正式表应为甲在乙前：%+v", out.Standings)
			}
			status := map[string]string{}
			for _, c := range out.Contention {
				status[c.TeamID] = c.Status
			}
			if status["jia"] != "possible" || status["yi"] != "possible" || status["bing"] != "eliminated" {
				t.Fatalf("争位状态错误：%v", status)
			}
		} else {
			if got := scores["f-jia-bing"]; got["jia"] != 9 || got["bing"] != 9 {
				t.Fatalf("9:9 重算失败：%v", got)
			}
			if out.ScenarioCount != 2 {
				t.Fatalf("9:9 应只有两种封顶终场，got %d", out.ScenarioCount)
			}
		}
	}
}

// 9:9 示例再打一球：下一分必然 10:9 封顶，分析立即收敛为唯一冠军。
func TestTournamentNineNineNextPointConverges(t *testing.T) {
	handler := Handler()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/tournament/demo?variant=nine-nine", nil))
	var doc tournamentDoc
	if err := json.NewDecoder(rec.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	last := &doc.Fixtures[2]
	if last.ID != "f-jia-bing" || len(last.Actions) != 18 {
		t.Fatalf("最后一场应为 18 球的 9:9 示例：%+v", last)
	}
	last.Actions = append(last.Actions, Action{Receive: "balanced", Attack: "wing", Block: "read"})
	out := postTournament(t, handler, doc)

	if !out.AllComplete || len(out.Fixtures) != 3 {
		t.Fatalf("再打一球后三场应全部完赛：allComplete=%v", out.AllComplete)
	}
	fin := out.Fixtures[2]
	if !fin.Finished {
		t.Fatal("第 19 球后最后一场必须完赛")
	}
	hs, as := fin.HomeScore, fin.AwayScore
	if (hs != 10 || as != 9) && (hs != 9 || as != 10) {
		t.Fatalf("封顶终场应为 10:9 或 9:10，got %d:%d", hs, as)
	}
	if fin.WinnerID == "" || (fin.WinnerID != "jia" && fin.WinnerID != "bing") {
		t.Fatalf("终场胜者异常：%q", fin.WinnerID)
	}
	champ := out.Standings[0]
	var clinched []string
	for _, c := range out.Contention {
		if c.Status == "clinched" {
			clinched = append(clinched, c.TeamID)
		}
		if c.Status == "possible" {
			t.Fatalf("完赛后不应再有“仍有可能”的队伍：%s", c.TeamID)
		}
	}
	if len(clinched) != 1 || clinched[0] != champ.TeamID {
		t.Fatalf("应收敛为唯一已确定第一 %s，got clinched=%v standings=%+v", champ.TeamID, clinched, out.Standings)
	}
	// 胜者必须与排名第一一致：甲 10:9 → 甲两胜；丙 10:9 → 乙凭净胜分第一。
	if fin.WinnerID == "jia" && champ.TeamID != "jia" {
		t.Fatalf("甲赢下封顶局却排名 %s", champ.TeamID)
	}
	if fin.WinnerID == "bing" && champ.TeamID != "yi" {
		t.Fatalf("丙 10:9 赢球时应是乙凭相互净胜分第一，got %s", champ.TeamID)
	}
}

func TestTournamentDocValidation(t *testing.T) {
	handler := Handler()
	base, err := demoTournament("lead-4-2")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]tournamentDoc{
		"只有两支队伍": func() tournamentDoc { d := base; d.Teams = d.Teams[:2]; return d }(),
		"重复对阵": func() tournamentDoc {
			d := base
			d.Fixtures[2] = d.Fixtures[0]
			return d
		}(),
		"坏目标分": func() tournamentDoc { d := base; d.Target = 3; return d }(),
		"未知队伍引用": func() tournamentDoc {
			d := base
			d.Fixtures[0].AwayID = "ghost"
			return d
		}(),
	}
	for name, doc := range cases {
		body, _ := json.Marshal(doc)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/tournament/analyze", bytes.NewReader(body)))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s：期望 422，got %d %s", name, rec.Code, rec.Body.String())
		}
	}

	// 未知字段仍被拒绝，与 /api/run 一致。
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/tournament/analyze", bytes.NewBufferString(`{"nope":true}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("未知字段应 400，got %d", rec.Code)
	}
}

// 自定义客队名单真正进入引擎：带 awayPlayers 的 /api/run 仍可确定性重放。
func TestRunCustomAwayRoster(t *testing.T) {
	doc, err := demoTournament("lead-4-2")
	if err != nil {
		t.Fatal(err)
	}
	f := doc.Fixtures[0]
	home := doc.Teams[0].Players
	away := doc.Teams[1].Players
	req := request{Seed: f.Seed, Target: doc.Target, Players: home, AwayPlayers: away, Actions: f.Actions}
	first, err := run(req)
	if err != nil {
		t.Fatal(err)
	}
	second, err := run(req)
	if err != nil {
		t.Fatal(err)
	}
	if first.Home != 5 || first.Away != 3 || first.Winner != "home" {
		t.Fatalf("自定义双队名单重算错误：%+v", first)
	}
	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if !bytes.Equal(a, b) {
		t.Fatal("自定义客队名单破坏确定性")
	}
}
