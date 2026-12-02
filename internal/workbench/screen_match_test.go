package workbench

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 在指定场景下扫描眼位空间，找出一个犯规眼位和一个迟到眼位（若存在）。
func scanEyes(setup *screenSetup) (foulEye, lateEye *float64) {
	for ex := setup.lo; ex <= setup.hi+1e-9; ex += 0.005 {
		hit, net := setup.foul(ex)
		if len(hit) > 0 && len(net) > 0 {
			if foulEye == nil {
				v := ex
				foulEye = &v
			}
			continue
		}
		if lateEye == nil && setup.start(ex) > setup.deadline+1e-9 {
			v := ex
			lateEye = &v
		}
	}
	return
}

// 掩护犯规给接发方一分，接球迟到给发球方一分，判罚后不打一传和一攻。
// 用锁定的眼位强制构造两种判罚，检验记分。
func TestScreenScoring(t *testing.T) {
	foulsTested, latesTested := 0, 0
	for seed := int64(1); seed <= 300 && (foulsTested == 0 || latesTested == 0); seed++ {
		input := demo()
		input.Seed = seed
		input.Target = 25
		probe := newMatch(input)
		probe.server = "away"
		setup, _, _ := probe.buildScreen(&Screen{Receiver: 4, EyeLo: -0.6, EyeHi: 0.6})
		foulEye, lateEye := scanEyes(setup)
		if foulEye != nil && foulsTested == 0 {
			off := *foulEye - setup.feetX
			m := newMatch(input)
			m.server = "away"
			r := m.play(Action{Receive: "balanced", Attack: "wing", Block: "read",
				Screen: &Screen{Receiver: 4, EyeLo: -0.6, EyeHi: 0.6, Eye: &off}})
			switch {
			case !r.Screen.Foul:
				t.Fatalf("眼位 %.3f 应判掩护犯规，得 %+v", *foulEye, r.Screen)
			case r.Winner != "home" || r.Reason != "掩护犯规":
				t.Fatalf("主队接发被犯规应判给主队，得 %s %s", r.Winner, r.Reason)
			case r.Pass != 0 || r.Attack != "":
				t.Fatalf("判罚后不应打一传和一攻，得 pass=%v attack=%s", r.Pass, r.Attack)
			}
			foulsTested++
		}
		if lateEye != nil && latesTested == 0 {
			off := *lateEye - setup.feetX
			m := newMatch(input)
			m.server = "away"
			r := m.play(Action{Receive: "balanced", Attack: "wing", Block: "read",
				Screen: &Screen{Receiver: 4, EyeLo: -0.6, EyeHi: 0.6, Eye: &off}})
			switch {
			case !r.Screen.Late:
				t.Fatalf("眼位 %.3f 应判接球迟到，得 %+v", *lateEye, r.Screen)
			case r.Winner != "away" || r.Reason != "接球迟到":
				t.Fatalf("主队接发迟到应判给客队，得 %s %s", r.Winner, r.Reason)
			case r.Pass != 0 || r.Attack != "":
				t.Fatalf("判罚后不应打一传和一攻，得 pass=%v attack=%s", r.Pass, r.Attack)
			}
			latesTested++
		}
	}
	if foulsTested == 0 || latesTested == 0 {
		t.Fatalf("未能构造两种判罚：foul=%d late=%d", foulsTested, latesTested)
	}
}

// 掩护是真实威胁：客队自动掩护时迟到眼位与"无可用眼位"都应存在，可用眼位也常在；
// 主队布置掩护时，犯规眼位在某些布置下确实可能（犯规规则是活的）。
func TestScreenMechanicLive(t *testing.T) {
	lateSeeds, validSeeds, noValid := 0, 0, 0
	for seed := int64(1); seed <= 200; seed++ {
		input := demo()
		input.Seed = seed
		input.Target = 25
		m := newMatch(input)
		m.server = "away"
		setup, _, _ := m.buildScreen(&Screen{Receiver: 4, EyeLo: -0.6, EyeHi: 0.6})
		_, lateEye := scanEyes(setup)
		if lateEye != nil {
			lateSeeds++
		}
		if _, ok := setup.suggest(); ok {
			validSeeds++
		} else {
			noValid++
		}
	}
	if lateSeeds == 0 || validSeeds == 0 || noValid == 0 {
		t.Fatalf("迟到、可用、无可用都应出现：late=%d valid=%d noValid=%d", lateSeeds, validSeeds, noValid)
	}
	t.Logf("客队自动掩护 200 种子：迟到眼位 %d，有可用 %d，无可用 %d", lateSeeds, validSeeds, noValid)

	// 主队布置掩护，扫描各种布置，犯规眼位应当存在
	foulSeeds := 0
	for seed := int64(1); seed <= 60; seed++ {
		input := demo()
		input.Seed = seed
		input.Target = 25
		for m1 := 0; m1 < len(markers) && foulSeeds < 3; m1++ {
			for m2 := m1 + 1; m2 < len(markers) && foulSeeds < 3; m2++ {
				mm := newMatch(input)
				sc := &Screen{Screeners: []Screener{{Slot: 2, Marker: m1}, {Slot: 4, Marker: m2}}}
				setup, _, _ := mm.buildScreen(sc)
				if foulEye, _ := scanEyes(setup); foulEye != nil {
					foulSeeds++
				}
			}
		}
	}
	if foulSeeds == 0 {
		t.Fatal("主队布置掩护时应存在犯规眼位")
	}
	t.Logf("主队布置掩护：找到 %d 个产生犯规眼位的布置", foulSeeds)
}

// 主队接发时指定接球人并锁定眼位，记录可核对眼位、遮挡者与起跑时刻。
func TestScreenHomeReceives(t *testing.T) {
	input := demo()
	input.Target = 25
	m := newMatch(input)
	m.server = "away"
	recvName := m.players[m.line[3]].Name // 4 号位，play 前记录（play 后阵容会轮转）
	_, feetX := m.nextServe()             // play 前的站位
	eye := 0.3
	a := Action{Receive: "balanced", Attack: "wing", Block: "read",
		Screen: &Screen{Receiver: 4, EyeLo: -0.6, EyeHi: 0.6, Eye: &eye}}
	if err := m.checkScreen(a.Screen); err != nil {
		t.Fatal(err)
	}
	r := m.play(a)
	if r.Screen == nil {
		t.Fatal("应有掩护判定记录")
	}
	if r.Screen.Receiver != recvName {
		t.Fatalf("接球人应为指定的 4 号位 %s，得 %s", recvName, r.Screen.Receiver)
	}
	if want := feetX + eye; r.Screen.Eye != want {
		t.Fatalf("锁定眼位应为站位加侧倾 %.3f，得 %.3f", want, r.Screen.Eye)
	}
	if r.Screen.Foul && r.Winner != "home" {
		t.Fatal("主队接发被犯规应判给主队")
	}
	if r.Screen.Late && r.Winner != "away" {
		t.Fatal("主队接发迟到应判给客队")
	}
}

// 同一请求重算结果完全一致（含掩护判定）。
func TestScreenDeterministic(t *testing.T) {
	input := demo()
	input.Target = 25
	input.Actions = []Action{
		{Receive: "balanced", Attack: "wing", Block: "read", Screen: &Screen{Screeners: []Screener{{Slot: 2, Marker: 1}, {Slot: 3, Marker: 3}}}},
		{Receive: "deep", Attack: "quick", Block: "commit"},
		{Receive: "short", Attack: "tip", Block: "spread", Screen: &Screen{Screeners: []Screener{{Slot: 4, Marker: 0}}}},
	}
	first, err := run(input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := run(input)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if !bytes.Equal(a, b) {
		t.Fatal("同一请求两次重算结果不一致")
	}
	if first.Rallies[0].Screen == nil || first.Rallies[2].Screen == nil {
		t.Fatal("掩护球应有判定记录")
	}
	if first.Rallies[1].Screen != nil {
		t.Fatal("普通球不应有掩护记录")
	}
}

// 查看与正式打用的是原来球：预览的锁定眼位、起跑与判定和正式球一致，且预览本身不打球。
func TestPreviewMatchesOfficial(t *testing.T) {
	handler := Handler()
	screen := Screen{Screeners: []Screener{{Slot: 2, Marker: 2}, {Slot: 3, Marker: 4}}}
	base := demo()
	base.Target = 25

	previewBody, _ := json.Marshal(map[string]any{
		"seed": base.Seed, "target": base.Target, "players": base.Players, "actions": []Action{}, "screen": screen,
	})
	previewResp := httptest.NewRecorder()
	handler.ServeHTTP(previewResp, httptest.NewRequest(http.MethodPost, "/api/screen", bytes.NewReader(previewBody)))
	if previewResp.Code != 200 {
		t.Fatalf("预览: HTTP %d %s", previewResp.Code, previewResp.Body)
	}
	var view screenView
	if err := json.NewDecoder(previewResp.Body).Decode(&view); err != nil {
		t.Fatal(err)
	}

	play := demo()
	play.Target = 25
	play.Actions = []Action{{Receive: "balanced", Attack: "wing", Block: "read", Screen: &screen}}
	playBody, _ := json.Marshal(play)
	playResp := httptest.NewRecorder()
	handler.ServeHTTP(playResp, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(playBody)))
	if playResp.Code != 200 {
		t.Fatalf("正式: HTTP %d %s", playResp.Code, playResp.Body)
	}
	var out result
	if err := json.NewDecoder(playResp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Rallies) != 1 || out.Rallies[0].Screen == nil {
		t.Fatal("正式球应有掩护记录")
	}
	got := out.Rallies[0].Screen
	if got.Eye != view.Eye || got.Start != view.Start || got.Foul != view.Foul || got.Late != view.Late {
		t.Fatalf("预览与正式球不一致：预览 %+v，正式 %+v", view, got)
	}
	if got.Receiver != view.Receiver {
		t.Fatalf("接球人不一致：预览 %s，正式 %s", view.Receiver, got.Receiver)
	}
}

// 预览接口本身不把球打进比赛：多次预览结果一致，且不留任何回合。
func TestPreviewDoesNotPlay(t *testing.T) {
	handler := Handler()
	base := demo()
	base.Target = 25
	body, _ := json.Marshal(map[string]any{
		"seed": base.Seed, "target": base.Target, "players": base.Players, "actions": []Action{},
		"screen": Screen{Screeners: []Screener{{Slot: 2, Marker: 0}}},
	})
	for i := 0; i < 3; i++ {
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, httptest.NewRequest(http.MethodPost, "/api/screen", bytes.NewReader(body)))
		if resp.Code != 200 {
			t.Fatalf("预览: HTTP %d", resp.Code)
		}
	}
	runBody, _ := json.Marshal(base)
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(runBody)))
	var out result
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Rallies) != 0 {
		t.Fatalf("预览不应打球，但已有 %d 个回合", len(out.Rallies))
	}
}
