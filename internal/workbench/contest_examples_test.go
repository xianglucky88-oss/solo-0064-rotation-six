package workbench

import (
	"reflect"
	"strings"
	"testing"
)

// fourthTouchScenario 复现题目示例：主队已碰两下；主队先碰（第三下），
// 改道后客队够不到，主队 1ms 后再碰即第四下 → 主队四次触球犯规，客队得分。
func fourthTouchScenario() ContestInput {
	zMax, zMin := 3.2, 0.0
	return ContestInput{
		Label: "主队第四下",
		Ball: ContestBallTrack{Points: []ContestBallPoint{
			{T: 100, X: -0.1, Y: 0, Z: 2.9},
			{T: 400, X: -0.1, Y: 0, Z: 2.9},
		}},
		Home: ContestSide{
			Window:   ContestTimeWindow{Start: 150, End: 180},
			Touches:  2,
			Rotation: []string{"H1", "H2", "H3", "H4", "H5", "H6"},
			Players: []ReachPlayer{{
				ID: "h1", Name: "程越", X: -0.5, Y: 0, Mode: "box",
				ReachRadius: 0.4, ReachZMin: &zMin, ReachZMax: &zMax, AirMs: 2000,
			}},
		},
		Away: ContestSide{
			Window:       ContestTimeWindow{Start: 190, End: 230},
			ContestantID: "a1",
			Rotation:     []string{"A1", "A2", "A3", "A4", "A5", "A6"},
			Players: []ReachPlayer{{
				ID: "a1", Name: "檀墨", X: 0.6, Y: 0, Mode: "box",
				ReachRadius: 0.2, ReachZMin: &zMin, ReachZMax: &zMax, AirMs: 2000,
			}},
		},
		// 主队单独触球后把球改道回主队一侧，且球仍在主队队员可触边缘内。
		Redirect: ContestRedirectPolicy{SoloToward: "same", FlightMs: 700, HorizontalSpeed: 0.006},
		Match: ContestMatchContext{Target: 11, HomeScore: 10, AwayScore: 9, Server: "home",
			HomeRotation: []string{"H1", "H2", "H3", "H4", "H5", "H6"},
			AwayRotation: []string{"A1", "A2", "A3", "A4", "A5", "A6"}},
	}
}

func TestResolveHomeFourthTouchFault(t *testing.T) {
	in := fourthTouchScenario()
	rec, err := ResolveContest(ContestPlayRequest{Scenario: in, Selection: ContestSelection{
		HomePlayerID: "h1", HomeJumpMs: 160, AwayJumpMs: 200,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Contacts) != 2 {
		t.Fatalf("应有两次主队单独触球，实际 %+v", rec.Contacts)
	}
	if rec.Contacts[0].Ms != 160 || rec.Contacts[0].Side != "home" || rec.Contacts[0].Kind != "solo" {
		t.Fatalf("第一次触球不符：%+v", rec.Contacts[0])
	}
	if rec.Contacts[1].Ms != 161 || rec.Contacts[1].Side != "home" {
		t.Fatalf("第二次触球不符：%+v", rec.Contacts[1])
	}
	if rec.HomeTouches != 4 || rec.AwayTouches != 0 {
		t.Fatalf("触数错误：home=%d away=%d", rec.HomeTouches, rec.AwayTouches)
	}
	if rec.Outcome != "fault" || rec.Winner != "away" {
		t.Fatalf("第四下应判主队犯规、客队得分：outcome=%s winner=%s reason=%s", rec.Outcome, rec.Winner, rec.Reason)
	}
	if rec.ScoreAfter.AwayScore != 10 || rec.ScoreAfter.Server != "away" {
		t.Fatalf("得分/换发错误：%+v", rec.ScoreAfter)
	}
	if !reflect.DeepEqual(rec.ScoreAfter.AwayRotation, []string{"A2", "A3", "A4", "A5", "A6", "A1"}) {
		t.Fatalf("客队得分且非发球方应轮转：%v", rec.ScoreAfter.AwayRotation)
	}
}

// awayFirstRedirectScenario 复现题目示例：主队先碰（第三下），改道后客队确实碰到，
// 则算客队第一下（计数切换为 1）。
func awayFirstRedirectScenario() ContestInput {
	zMaxHome, zMin := 3.2, 0.0
	zMaxAway := 3.4
	landX, landY := 12.0, 0.0 // 快速改道、远落点，避免第二次连续触球
	return ContestInput{
		Label: "客队改道第一下",
		Ball: ContestBallTrack{Points: []ContestBallPoint{
			{T: 100, X: -0.1, Y: 0, Z: 2.9},
			{T: 400, X: -0.1, Y: 0, Z: 2.9},
		}},
		Home: ContestSide{
			Window:   ContestTimeWindow{Start: 150, End: 180},
			Touches:  2,
			Rotation: []string{"H1", "H2", "H3", "H4", "H5", "H6"},
			Players: []ReachPlayer{{
				ID: "h1", Name: "程越", X: -0.5, Y: 0, Mode: "box",
				ReachRadius: 0.4, ReachZMin: &zMin, ReachZMax: &zMaxHome, AirMs: 2000,
			}},
		},
		Away: ContestSide{
			Window:       ContestTimeWindow{Start: 160, End: 230},
			ContestantID: "a1",
			Rotation:     []string{"A1", "A2", "A3", "A4", "A5", "A6"},
			Players: []ReachPlayer{{
				ID: "a1", Name: "檀墨", X: 0.45, Y: 0, Mode: "box",
				ReachRadius: 1.0, ReachZMin: &zMin, ReachZMax: &zMaxAway, AirMs: 2000,
			}},
		},
		Redirect: ContestRedirectPolicy{
			FlightMs: 10, HorizontalSpeed: 0.004,
			SoloToward: "opponent", LandingX: &landX, LandingY: &landY,
		},
		Match: ContestMatchContext{Target: 11, HomeScore: 5, AwayScore: 5, Server: "home",
			HomeRotation: []string{"H1", "H2", "H3", "H4", "H5", "H6"},
			AwayRotation: []string{"A1", "A2", "A3", "A4", "A5", "A6"}},
	}
}

func TestResolveAwayTouchesRedirectedCountsFirst(t *testing.T) {
	in := awayFirstRedirectScenario()
	rec, err := ResolveContest(ContestPlayRequest{Scenario: in, Selection: ContestSelection{
		HomePlayerID: "h1", HomeJumpMs: 160, AwayJumpMs: 161,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Contacts) < 2 {
		t.Fatalf("至少应有主队先碰与客队改道触球：%+v", rec.Contacts)
	}
	first := rec.Contacts[0]
	if first.Side != "home" || first.Kind != "solo" || first.Ms != 160 {
		t.Fatalf("第一下应为主队单独触球@160：%+v", first)
	}
	second := rec.Contacts[1]
	if second.Side != "away" || second.Kind != "solo" || second.Ms != 161 {
		t.Fatalf("第二下应为客队碰到改道球@161：%+v", second)
	}
	if !strings.Contains(rec.Contacts[1].Note, "第 1 下") {
		t.Fatalf("换对方单独触球应算客队第一下，note=%q", rec.Contacts[1].Note)
	}
	if rec.AwayTouches != 1 {
		t.Fatalf("客队触数应为 1，实际 %d（事件：%+v）", rec.AwayTouches, rec.Contacts)
	}
	if rec.HomeTouches != 3 {
		t.Fatalf("主队连续触数应保留为 3，实际 %d", rec.HomeTouches)
	}
}
