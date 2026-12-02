package workbench

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func floatPtr(v float64) *float64 { return &v }

// plateauScenario：球在 t=245 恰好进入双方半径 0.5 的可触圆柱（x=-0.5 边界），
// 主队 h=230..245 的最早可触毫秒都是 245，与客队 a=240..245 形成首次同触，
// 数量同为 6；按“主队并列取最早”应推荐 h=230、同触时刻 245。
func plateauScenario() ContestInput {
	zMax, zMin := 3.2, 0.0
	return ContestInput{
		Ball: ContestBallTrack{Points: []ContestBallPoint{
			{T: 200, X: -5, Y: 0, Z: 2.9},
			{T: 250, X: 0, Y: 0, Z: 2.9},
			{T: 320, X: 5, Y: 0, Z: 2.9},
		}},
		Home: ContestSide{
			Window:  ContestTimeWindow{Start: 230, End: 270},
			Touches: 2,
			Players: []ReachPlayer{{ID: "h1", Name: "主队甲", X: 0, Y: 0, Mode: "box", ReachRadius: 0.5, ReachZMin: &zMin, ReachZMax: &zMax, AirMs: 1000}},
		},
		Away: ContestSide{
			Window:       ContestTimeWindow{Start: 240, End: 290},
			ContestantID: "a1",
			Players:      []ReachPlayer{{ID: "a1", Name: "客队乙", X: 0, Y: 0, Mode: "box", ReachRadius: 0.5, ReachZMin: &zMin, ReachZMax: &zMax, AirMs: 1000}},
		},
		Redirect: ContestRedirectPolicy{SameToward: "home", FlightMs: 700, HorizontalSpeed: 0.006},
		Match:    ContestMatchContext{Target: 11, HomeScore: 6, AwayScore: 5, Server: "home", HomeRotation: []string{"H1", "H2", "H3", "H4", "H5", "H6"}, AwayRotation: []string{"A1", "A2", "A3", "A4", "A5", "A6"}},
	}
}

func TestRecommendPlateauTieEarliestJump(t *testing.T) {
	in := plateauScenario()
	before, _ := json.Marshal(in)
	resp, err := recommend(in)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := json.Marshal(in)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("试算修改了输入情景（原球路/状态必须保持不变）")
	}
	if resp.Recommendation == nil {
		t.Fatalf("应有推荐：%+v", resp)
	}
	r := resp.Recommendation
	if r.PlayerID != "h1" || r.JumpMs != 230 || r.Count != 6 || r.ContactMs != 245 {
		t.Fatalf("推荐不符：%+v", r)
	}
	wantAway := []int{240, 241, 242, 243, 244, 245}
	gotAway := make([]int, 0, len(r.Matches))
	for _, m := range r.Matches {
		gotAway = append(gotAway, m.AwayJumpMs)
		if m.ContactMs != 245 {
			t.Fatalf("配对同触时刻应为 245：%+v", m)
		}
	}
	if !reflect.DeepEqual(gotAway, wantAway) {
		t.Fatalf("配对客队时刻不符：%v", gotAway)
	}
	// h=230..245 共 16 个时刻并列数量 6，排序后最早必须是 230。
	var ties []int
	for _, p := range resp.Ranking {
		if p.PlayerID == "h1" && p.Count == 6 {
			ties = append(ties, p.HomeJumpMs)
		}
	}
	wantTies := []int{230, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245}
	if !reflect.DeepEqual(ties, wantTies) {
		t.Fatalf("并列时刻集合不符：%v", ties)
	}
}

func TestRecommendConstantBallEarliestAmongEqualCount(t *testing.T) {
	zMax, zMin := 3.2, 0.0
	in := ContestInput{
		Ball: ContestBallTrack{Points: []ContestBallPoint{
			{T: 200, X: 0, Y: 0, Z: 2.9},
			{T: 300, X: 0, Y: 0, Z: 2.9},
		}},
		Home: ContestSide{Window: ContestTimeWindow{Start: 220, End: 260}, Players: []ReachPlayer{
			{ID: "h1", Name: "主", X: 0, Y: 0, Mode: "box", ReachRadius: 1, ReachZMin: &zMin, ReachZMax: &zMax, AirMs: 1000},
		}},
		Away: ContestSide{Window: ContestTimeWindow{Start: 240, End: 280}, ContestantID: "a1", Players: []ReachPlayer{
			{ID: "a1", Name: "客", X: 0, Y: 0, Mode: "box", ReachRadius: 1, ReachZMin: &zMin, ReachZMax: &zMax, AirMs: 1000},
		}},
	}
	resp, err := recommend(in)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Recommendation == nil || resp.Recommendation.JumpMs != 240 || resp.Recommendation.Count != 1 {
		t.Fatalf("应在 h=240 取最早并列：%+v", resp.Recommendation)
	}
}

func TestRecommendAllZeroGivesMessage(t *testing.T) {
	in := contestDemo("zero")
	resp, err := recommend(in)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Recommendation != nil || resp.Count != 0 || resp.Message == "" {
		t.Fatalf("全部为零时应提示没有推荐：%+v", resp)
	}
	for _, p := range resp.Ranking {
		if p.Count != 0 {
			t.Fatalf("零样例出现非零计数：%+v", p)
		}
	}
}

func TestLaterMutualReachAfterSoloDoesNotCount(t *testing.T) {
	zMax, zMin := 3.2, 0.0
	in := ContestInput{
		Ball: ContestBallTrack{Points: []ContestBallPoint{
			{T: 0, X: -2, Y: 0, Z: 2.9},
			{T: 400, X: 2, Y: 0, Z: 2.9},
		}},
		Home: ContestSide{Window: ContestTimeWindow{Start: 100, End: 120}, Players: []ReachPlayer{
			{ID: "h1", Name: "主", X: -0.5, Y: 0, Mode: "box", ReachRadius: 0.6, ReachZMin: &zMin, ReachZMax: &zMax, AirMs: 1000},
		}},
		Away: ContestSide{Window: ContestTimeWindow{Start: 200, End: 220}, ContestantID: "a1", Players: []ReachPlayer{
			{ID: "a1", Name: "客", X: 0.5, Y: 0, Mode: "box", ReachRadius: 0.6, ReachZMin: &zMin, ReachZMax: &zMax, AirMs: 1000},
		}},
	}
	resp, err := recommend(in)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Recommendation != nil {
		t.Fatalf("主队先单独碰过的组合不应算成功：%+v", resp.Recommendation)
	}
}

func TestFirstSameTouchSetLogic(t *testing.T) {
	if _, ok := firstSameTouch([]int{100, 101}, []int{101, 102}); ok {
		t.Fatal("最早机会仅一侧时不得判同触")
	}
	if ms, ok := firstSameTouch([]int{100}, []int{100}); !ok || ms != 100 {
		t.Fatalf("同一毫秒应判同触：%d %v", ms, ok)
	}
	if _, ok := firstSameTouch(nil, []int{1}); ok {
		t.Fatal("空集合不得判同触")
	}
}

func TestBallAtIntegerInterpolation(t *testing.T) {
	pts := []ContestBallPoint{{T: 0, X: 0, Y: 0, Z: 0}, {T: 10, X: 1, Y: 2, Z: 3}}
	p, ok := ballAt(pts, 5)
	if !ok || p.X != 0.5 || p.Y != 1 || p.Z != 1.5 {
		t.Fatalf("插值错误：%+v ok=%v", p, ok)
	}
	if _, ok := ballAt(pts, 11); ok {
		t.Fatal("越界时间应无球位")
	}
}

func TestResolveSameTouchReturnHomeResets(t *testing.T) {
	in := plateauScenario()
	rec, err := ResolveContest(ContestPlayRequest{Scenario: in, Selection: ContestSelection{
		HomePlayerID: "h1", HomeJumpMs: 230, AwayJumpMs: 240,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Contacts) != 1 || rec.Contacts[0].Kind != "same" || rec.Contacts[0].Ms != 245 {
		t.Fatalf("同触记录不符：%+v", rec.Contacts)
	}
	if rec.Outcome != "same_reset" || rec.ReturnSide != "home" {
		t.Fatalf("应同触弹回主队并重置：outcome=%s side=%s", rec.Outcome, rec.ReturnSide)
	}
	if rec.HomeTouches != 0 || rec.AwayTouches != 0 {
		t.Fatalf("重置后触数应为 0：home=%d away=%d", rec.HomeTouches, rec.AwayTouches)
	}
	if rec.Winner != "" || rec.ScoreAfter.HomeScore != 6 || rec.ScoreAfter.Server != "home" {
		t.Fatalf("回场重置不应改得分/发球：%+v", rec.ScoreAfter)
	}
}

func TestResolveSameTouchOutHomeAwayLosesLiteralRule(t *testing.T) {
	in := plateauScenario()
	x := -10.5 // 主队端线（x=-9）之外
	in.Redirect.LandingX = &x
	in.Redirect.LandingY = floatPtr(0)
	in.Match.HomeScore, in.Match.AwayScore, in.Match.Server = 8, 8, "away"
	rec, err := ResolveContest(ContestPlayRequest{Scenario: in, Selection: ContestSelection{
		HomePlayerID: "h1", HomeJumpMs: 230, AwayJumpMs: 240,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Outcome != "point" || rec.Winner != "home" || rec.OutSide != "home" {
		t.Fatalf("同触弹到主队场外，按规则另一边(客)丢分→主队得分：%+v", rec)
	}
	if rec.ScoreAfter.HomeScore != 9 || rec.ScoreAfter.AwayScore != 8 || rec.ScoreAfter.Server != "home" {
		t.Fatalf("得分/换发错误：%+v", rec.ScoreAfter)
	}
	wantRot := []string{"H2", "H3", "H4", "H5", "H6", "H1"}
	if !reflect.DeepEqual(rec.ScoreAfter.HomeRotation, wantRot) {
		t.Fatalf("主队侧出后轮转错误：%v", rec.ScoreAfter.HomeRotation)
	}
	if !reflect.DeepEqual(rec.ScoreAfter.AwayRotation, []string{"A1", "A2", "A3", "A4", "A5", "A6"}) {
		t.Fatalf("客队未得分不应轮转：%v", rec.ScoreAfter.AwayRotation)
	}
}

func TestResolveSameTouchOutAwayWinnerAway(t *testing.T) {
	in := plateauScenario()
	x := 10.5
	in.Redirect.LandingX = &x
	in.Redirect.LandingY = floatPtr(0)
	in.Match.Server = "home"
	rec, err := ResolveContest(ContestPlayRequest{Scenario: in, Selection: ContestSelection{
		HomePlayerID: "h1", HomeJumpMs: 230, AwayJumpMs: 240,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Winner != "away" || rec.ScoreAfter.AwayScore != 6 || rec.ScoreAfter.Server != "away" {
		t.Fatalf("同触弹到客队场外→客队得分并换发：%+v", rec)
	}
	if !reflect.DeepEqual(rec.ScoreAfter.AwayRotation, []string{"A2", "A3", "A4", "A5", "A6", "A1"}) {
		t.Fatalf("客队轮转错误：%v", rec.ScoreAfter.AwayRotation)
	}
}

// TestDebugDemo 打印默认样例的推荐与实战核算，便于人工核对。
func TestDebugDemo(t *testing.T) {
	in := contestDemo("")
	resp, err := recommend(in)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.MarshalIndent(resp.Recommendation, "", "  ")
	t.Logf("DEMO recommendation: %s", b)
	t.Logf("DEMO playerBest: %+v", resp.PlayerBest)
	if resp.Recommendation != nil {
		rec, err := ResolveContest(ContestPlayRequest{Scenario: in, Selection: ContestSelection{
			HomePlayerID: resp.Recommendation.PlayerID,
			HomeJumpMs:   resp.Recommendation.JumpMs,
			AwayJumpMs:   resp.Recommendation.Matches[0].AwayJumpMs,
		}})
		if err != nil {
			t.Fatal(err)
		}
		rb, _ := json.MarshalIndent(rec, "", "  ")
		t.Logf("DEMO play record: %s", rb)
	}
}

func TestContestHTTPWorkflowAndStoreRestart(t *testing.T) {
	store := NewMemoryContestStore()
	h := NewHandler(Options{ContestStore: store})

	// demo
	req := httptest.NewRequest(http.MethodGet, "/api/contest/demo", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Body.Len() == 0 {
		t.Fatalf("demo: %d", rec.Code)
	}

	// recommend
	in := plateauScenario()
	body, _ := json.Marshal(in)
	req = httptest.NewRequest(http.MethodPost, "/api/contest/recommend", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("recommend: %d %s", rec.Code, rec.Body.String())
	}
	var resp RecommendResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Recommendation == nil || resp.Recommendation.Count != 6 || resp.Recommendation.JumpMs != 230 {
		t.Fatalf("http 推荐异常：%+v", resp.Recommendation)
	}

	// play
	playReq := ContestPlayRequest{Scenario: in, Selection: ContestSelection{HomePlayerID: "h1", HomeJumpMs: 230, AwayJumpMs: 240}}
	pb, _ := json.Marshal(playReq)
	req = httptest.NewRequest(http.MethodPost, "/api/contest/play", bytes.NewReader(pb))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("play: %d %s", rec.Code, rec.Body.String())
	}
	var record ContestRecord
	if err := json.NewDecoder(rec.Body).Decode(&record); err != nil {
		t.Fatal(err)
	}
	if len(record.Contacts) != 1 || record.Recommendation == nil {
		t.Fatalf("play 记录缺触球或推荐附挂：%+v", record)
	}

	// save
	sb, _ := json.Marshal(record)
	req = httptest.NewRequest(http.MethodPost, "/api/contest/saves", bytes.NewReader(sb))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	var saved ContestRecord
	if err := json.NewDecoder(rec.Body).Decode(&saved); err != nil {
		t.Fatal(err)
	}
	if saved.ID == "" {
		t.Fatal("保存应分配记录 ID")
	}

	// list
	req = httptest.NewRequest(http.MethodGet, "/api/contest/saves", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("list: %d", rec.Code)
	}
	var listResp struct {
		Records []ContestRecordSummary `json:"records"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&listResp); err != nil || len(listResp.Records) != 1 {
		t.Fatalf("列表异常：%v %s", err, rec.Body.String())
	}

	// get by id（模拟重开后核对）
	req = httptest.NewRequest(http.MethodGet, "/api/contest/saves/"+saved.ID, nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("get: %d", rec.Code)
	}
	var reopened ContestRecord
	if err := json.NewDecoder(rec.Body).Decode(&reopened); err != nil {
		t.Fatal(err)
	}
	if reopened.ID != saved.ID || len(reopened.Contacts) != 1 || reopened.ScoreAfter.HomeScore != 6 {
		t.Fatalf("重开记录核对失败：%+v", reopened)
	}

	// 404
	req = httptest.NewRequest(http.MethodGet, "/api/contest/saves/missing", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("缺失记录应 404， got %d", rec.Code)
	}
}
