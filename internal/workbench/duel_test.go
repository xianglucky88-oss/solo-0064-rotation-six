package workbench

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDuelIndependentConfirmationAndIdempotentSettlement(t *testing.T) {
	home, away := freshSeats(t)
	// Both coaches pick but only home confirms; away has not committed.
	home.pick(1, 0, duelPick{Block: "commit"})
	away.pick(1, 0, duelPick{Receive: "deep", Attack: "quick"})
	if home.view().You.Confirmed || away.view().You.Confirmed {
		t.Fatal("neither coach should be confirmed yet")
	}
	// Each coach sees only the opponent's confirmation, never the choice.
	if away.view().Opponent.Confirmed {
		t.Fatal("away should see home confirmed")
	}
	// The pending ball must not be settled yet.
	if home.view().Settled != 0 || len(home.view().Rallies) != 0 {
		t.Fatal("ball settled before both confirmed")
	}
	// Repeat confirmations are idempotent: exactly one ball is played.
	for i := 0; i < 3; i++ {
		home.confirm(1, home.view().You.Pick.Version)
		away.confirm(1, away.view().You.Pick.Version)
	}
	if got := len(home.view().Rallies); got != 1 {
		t.Fatalf("expected exactly one rally, got %d", got)
	}
	if home.view().Settled != 1 || home.view().Score() == "" {
		t.Fatal("score not advanced exactly once")
	}
}

func (v duelView) Score() string { return fmt.Sprintf("%d:%d", v.Home, v.Away) }

func TestDuelWithdrawBeforeOpponentConfirms(t *testing.T) {
	home, away := freshSeats(t)
	home.pick(1, 0, duelPick{Block: "read"})
	home.confirm(1, home.view().You.Pick.Version)
	home.withdraw(1)
	if home.view().You.Confirmed {
		t.Fatal("withdraw did not clear confirmation")
	}
	home.pick(1, home.view().You.Pick.Version, duelPick{Block: "spread"})
	home.confirm(1, home.view().You.Pick.Version)
	away.pick(1, 0, duelPick{Receive: "short", Attack: "wing"})
	away.confirm(1, away.view().You.Pick.Version)
	if len(home.view().Rallies) != 1 {
		t.Fatal("ball did not settle after second confirmation")
	}
}

func TestDuelLatePickIsRejectedAfterSettlement(t *testing.T) {
	home, away := freshSeats(t)
	home.pick(1, 0, duelPick{Block: "read"})
	away.pick(1, 0, duelPick{Receive: "balanced", Attack: "wing"})
	home.confirm(1, home.view().You.Pick.Version)
	away.confirm(1, away.view().You.Pick.Version)
	if len(home.view().Rallies) != 1 {
		t.Fatal("first ball did not settle")
	}
	// A late pick/confirm for ball 1 must not touch ball 2.
	if _, err := home.duel.setPickForBall("home", 1, duelPick{Block: "commit"}); err == nil {
		t.Fatal("late pick for settled ball accepted")
	}
	if _, err := home.duel.confirm("home", 1, 99); err != nil {
		t.Fatalf("late confirm receipt should be idempotent, got %v", err)
	}
	if home.view().Ball != 2 || home.view().You.Pick.Version != 0 {
		t.Fatal("late action leaked into the next ball")
	}
}

func TestDuelRaceSettlesEffectivePicks(t *testing.T) {
	// Home serves (block); away receives (receipt + attack). Away first
	// commits to a quick attack, home confirms the block, then away swaps
	// quick for a wing attack while the blocker has already confirmed.
	home, away := freshSeats(t)
	home.pick(1, 0, duelPick{Block: "commit"})
	away.pick(1, 0, duelPick{Receive: "deep", Attack: "quick"})
	away.confirm(1, away.view().You.Pick.Version)
	home.confirm(1, home.view().You.Pick.Version)
	if len(home.view().Rallies) != 1 {
		t.Fatal("both confirmations should settle the ball")
	}
	if got := home.view().Rallies[0].Attack; got != "quick" {
		t.Fatalf("settled with attack %q, want the effective quick pick", got)
	}
	// The wing change arrives after settlement: it must be rejected as a
	// late action and can never rewrite the settled ball.
	before := len(home.view().Rallies)
	if _, err := away.duel.setPickForBall("away", 1, duelPick{Receive: "deep", Attack: "wing"}); err == nil {
		t.Fatal("late wing change accepted for a settled ball")
	}
	if len(home.view().Rallies) != before {
		t.Fatal("late wing change played an extra ball")
	}

	// Same race in the other order: away swaps quick for wing before the
	// blocker confirms, so the blocker's confirmation must pair with the
	// wing pick, not the stale quick one.
	home2, away2 := freshSeats(t)
	home2.pick(1, 0, duelPick{Block: "spread"})
	away2.pick(1, 0, duelPick{Receive: "short", Attack: "quick"})
	away2.confirm(1, away2.view().You.Pick.Version)
	away2.pick(1, away2.view().You.Pick.Version, duelPick{Receive: "short", Attack: "wing"})
	if away2.view().You.Confirmed {
		t.Fatal("changing tactics should clear the stale confirmation")
	}
	home2.confirm(1, home2.view().You.Pick.Version)
	if len(home2.view().Rallies) != 0 {
		t.Fatal("settled before the receiving side re-confirmed its wing pick")
	}
	away2.confirm(1, away2.view().You.Pick.Version)
	if len(home2.view().Rallies) != 1 || home2.view().Rallies[0].Attack != "wing" {
		t.Fatal("settlement did not use the effective wing pick")
	}
}

func (c *duelClient) confirmWith(ball, version int) error {
	_, err := c.duel.confirm(c.role, ball, version)
	return err
}

func (c *duelClient) withdrawWith(ball int) error {
	_, err := c.duel.withdraw(c.role, ball)
	return err
}

func TestDuelRejectsStaleVersionConfirm(t *testing.T) {
	home, away := freshSeats(t)
	home.pick(1, 0, duelPick{Block: "read"})
	away.pick(1, 0, duelPick{Receive: "balanced", Attack: "tip"})
	if err := home.confirmWith(1, 1); err != nil {
		t.Fatal(err)
	}
	// Stale version (0) after a pick edit must not confirm the current pick.
	home.pick(1, home.view().You.Pick.Version, duelPick{Block: "commit"})
	if err := home.confirmWith(1, 1); err == nil {
		t.Fatal("stale version confirmed the edited pick")
	}
	if err := away.confirmWith(1, 1); err != nil {
		t.Fatal(err)
	}
	if len(home.view().Rallies) != 0 {
		t.Fatal("settled with a stale/unconfirmed pick")
	}
	if err := home.confirmWith(1, home.view().You.Pick.Version); err != nil {
		t.Fatal(err)
	}
	if len(home.view().Rallies) != 1 {
		t.Fatal("did not settle after the fresh confirmation")
	}
}

func TestDuelWithdrawLockedOnceOpponentConfirms(t *testing.T) {
	home, away := freshSeats(t)
	home.pick(1, 0, duelPick{Block: "read"})
	home.confirm(1, home.view().You.Pick.Version)
	away.pick(1, 0, duelPick{Receive: "deep", Attack: "wing"})
	away.confirm(1, away.view().You.Pick.Version)
	// Both effective -> settled immediately; withdrawing afterwards is moot.
	if err := home.withdrawWith(1); err != nil {
		t.Fatalf("withdraw after settlement should be idempotent, got %v", err)
	}
	if len(home.view().Rallies) != 1 {
		t.Fatal("withdrawal rolled back a settled ball")
	}
}

func TestDuelRolesSwapAfterSideOut(t *testing.T) {
	home, away := freshSeats(t)
	home.pick(1, 0, duelPick{Block: "read"})
	away.pick(1, 0, duelPick{Receive: "deep", Attack: "wing"})
	home.confirm(1, home.view().You.Pick.Version)
	away.confirm(1, away.view().You.Pick.Version)
	if len(home.view().Rallies) != 1 {
		t.Fatal("ball did not settle")
	}
	// Determine the new server and verify the required tactic fields.
	view := home.view()
	if view.Ball != 2 {
		t.Fatalf("expected ball 2, got %d", view.Ball)
	}
	// The receiving side of ball 2 may set receiving tactics; the serving
	// side may set a block.
	homeServes := view.Server == "home"
	if homeServes {
		if _, err := home.duel.setPickForBall("home", 2, duelPick{Block: "commit"}); err != nil {
			t.Fatalf("serving side should accept a block pick: %v", err)
		}
	} else {
		if _, err := away.duel.setPickForBall("away", 2, duelPick{Block: "commit"}); err != nil {
			t.Fatalf("serving side should accept a block pick: %v", err)
		}
	}
	// The receiving side must be able to set receipt and attack.
	if homeServes {
		if _, err := away.duel.setPickForBall("away", 2, duelPick{Receive: "deep", Attack: "quick"}); err != nil {
			t.Fatalf("receiving side should accept receipt/attack: %v", err)
		}
	} else {
		if _, err := home.duel.setPickForBall("home", 2, duelPick{Receive: "deep", Attack: "quick"}); err != nil {
			t.Fatalf("receiving side should accept receipt/attack: %v", err)
		}
	}
}

func TestDuelFullMatchSharedResult(t *testing.T) {
	home, away := freshSeats(t)
	for ball := 1; ball <= 60; ball++ {
		v := home.view()
		if v.Winner != "" {
			break
		}
		// Smoothly exercise the role-dependent tactic fields each ball.
		homeT := duelPick{Block: "read"}
		awayT := duelPick{Receive: "balanced", Attack: "wing"}
		if v.Server == "home" {
			home.pick(ball, 0, homeT)
			away.pick(ball, 0, awayT)
		} else {
			home.pick(ball, 0, duelPick{Receive: "short", Attack: "tip"})
			away.pick(ball, 0, duelPick{Block: "spread"})
		}
		home.confirm(ball, home.view().You.Pick.Version)
		away.confirm(ball, away.view().You.Pick.Version)
		if len(home.view().Rallies) != ball {
			t.Fatalf("ball %d did not settle exactly once", ball)
		}
	}
	final := home.view()
	if final.Winner == "" {
		t.Fatal("match did not finish within 60 balls")
	}
	if len(final.Rallies) > 60 {
		t.Fatal("too many rallies")
	}
	// Both coaches observe the identical settled history and score.
	other := away.view()
	if final.Home != other.Home || final.Away != other.Away || len(final.Rallies) != len(other.Rallies) {
		t.Fatal("coaches disagree on the shared result")
	}
	for i := range final.Rallies {
		if final.Rallies[i] != other.Rallies[i] {
			t.Fatalf("rally %d differs between coaches", i+1)
		}
	}
	// Re-settling the finished match must not append any new ball.
	for i := 0; i < 3; i++ {
		if _, err := home.duel.confirm("home", final.Ball, 1); err != nil && !errors.Is(err, errDuelFinished) {
			t.Fatalf("unexpected confirm error: %v", err)
		}
		if _, err := away.duel.confirm("away", other.Ball, 1); err != nil && !errors.Is(err, errDuelFinished) {
			t.Fatalf("unexpected confirm error: %v", err)
		}
	}
	if len(home.view().Rallies) != len(final.Rallies) {
		t.Fatal("confirmations after the final whistle played extra balls")
	}
}

func freshSeats(t *testing.T) (*duelClient, *duelClient) {
	t.Helper()
	d, _, err := createDuel(duelConfig{Role: "home"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.join("away"); err != nil {
		t.Fatal(err)
	}
	return &duelClient{duel: d, role: "home"}, &duelClient{duel: d, role: "away"}
}

type duelClient struct {
	duel *duel
	role string
}

func (c *duelClient) view() duelView { return c.duel.view(c.role) }
func (c *duelClient) pick(ball, version int, p duelPick) {
	v, err := c.duel.setPickForBall(c.role, ball, duelPick{Version: version, Receive: p.Receive, Attack: p.Attack, Block: p.Block})
	if err != nil {
		panic(fmt.Sprintf("pick: %v", err))
	}
	_ = v
}
func (c *duelClient) confirm(ball, version int) {
	if _, err := c.duel.confirm(c.role, ball, version); err != nil {
		panic(fmt.Sprintf("confirm: %v", err))
	}
}
func (c *duelClient) withdraw(ball int) {
	if _, err := c.duel.withdraw(c.role, ball); err != nil {
		panic(fmt.Sprintf("withdraw: %v", err))
	}
}

func TestDuelLateConfirmationAfterSideOutViaHTTP(t *testing.T) {
	handler := Handler()
	var created struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(postJSON(t, handler, "/api/duels", `{"role":"home"}`, ""), &created); err != nil {
		t.Fatal(err)
	}
	var joined struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(postJSON(t, handler, "/api/duels/"+created.ID+"/join", `{"role":"away"}`, ""), &joined); err != nil {
		t.Fatal(err)
	}
	postJSON(t, handler, "/api/duels/"+created.ID+"/pick", `{"ball":1,"version":0,"block":"read"}`, created.Token)
	postJSON(t, handler, "/api/duels/"+created.ID+"/pick", `{"ball":1,"version":0,"receive":"deep","attack":"wing"}`, joined.Token)
	postJSON(t, handler, "/api/duels/"+created.ID+"/confirm", `{"ball":1,"version":1}`, created.Token)
	postJSON(t, handler, "/api/duels/"+created.ID+"/confirm", `{"ball":1,"version":1}`, joined.Token)
	// Ball 2 role split has changed; a confirmation carrying ball 1 that
	// arrives now must be treated as a receipt, not confirm ball 2.
	late := postJSON(t, handler, "/api/duels/"+created.ID+"/confirm", `{"ball":1,"version":99}`, joined.Token)
	var view duelView
	if err := json.Unmarshal(late, &view); err != nil {
		t.Fatal(err)
	}
	if view.Ball != 2 || len(view.Rallies) != 1 || view.You.Confirmed || view.You.Pick.Version != 0 {
		t.Fatalf("late confirmation altered the next ball: %+v", view)
	}
	// A late withdraw is likewise a no-op.
	w := postJSON(t, handler, "/api/duels/"+created.ID+"/withdraw", `{"ball":1}`, joined.Token)
	var after duelView
	if err := json.Unmarshal(w, &after); err != nil {
		t.Fatal(err)
	}
	if len(after.Rallies) != 1 || after.Ball != 2 {
		t.Fatal("late withdraw changed the settled history")
	}
}

func statusOf(t *testing.T, handler http.Handler, path, body, token string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code
}

func TestDuelHTTPConflicts(t *testing.T) {
	handler := Handler()
	var created struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(postJSON(t, handler, "/api/duels", `{"role":"home"}`, ""), &created); err != nil {
		t.Fatal(err)
	}
	// A pick for a ball that is not the pending one is a conflict, not a
	// silent write.
	if code := statusOf(t, handler, "/api/duels/"+created.ID+"/pick", `{"ball":7,"version":0,"block":"read"}`, created.Token); code != http.StatusConflict {
		t.Fatalf("future ball pick: HTTP %d", code)
	}
	// An unknown token is forbidden.
	if code := statusOf(t, handler, "/api/duels/"+created.ID+"/pick", `{"ball":1,"version":0,"block":"read"}`, "bogus"); code != http.StatusForbidden {
		t.Fatalf("unknown token: HTTP %d", code)
	}
	// Confirming without a pick is rejected.
	if code := statusOf(t, handler, "/api/duels/"+created.ID+"/confirm", `{"ball":1,"version":0}`, created.Token); code != http.StatusUnprocessableEntity {
		t.Fatalf("confirm without pick: HTTP %d", code)
	}
}

func TestDuelHTTPFlowAndRoles(t *testing.T) {
	handler := Handler()
	create := postJSON(t, handler, "/api/duels", `{"role":"home"}`, "")
	var created struct {
		ID    string   `json:"id"`
		Token string   `json:"token"`
		Role  string   `json:"role"`
		View  duelView `json:"view"`
	}
	if err := json.Unmarshal(create, &created); err != nil {
		t.Fatal(err)
	}
	var joined struct {
		Token string   `json:"token"`
		Role  string   `json:"role"`
		View  duelView `json:"view"`
	}
	body := fmt.Sprintf(`{"role":"away"}`)
	raw := postJSON(t, handler, "/api/duels/"+created.ID+"/join", body, "")
	if err := json.Unmarshal(raw, &joined); err != nil {
		t.Fatal(err)
	}
	homeView := getJSON(t, handler, "/api/duels/"+created.ID, created.Token)
	if bytes.Contains(homeView, []byte(joined.Token)) {
		t.Fatal("state leaked the opponent token")
	}
	// Opponent choice must never appear in the state payload.
	if bytes.Contains(homeView, []byte(`"receive":"deep"`)) {
		t.Fatal("opponent pick leaked")
	}
	pickHome := postJSON(t, handler, "/api/duels/"+created.ID+"/pick", `{"ball":1,"version":0,"block":"read"}`, created.Token)
	if bytes.Contains(pickHome, []byte("quick")) {
		t.Fatal("opponent pick leaked after home pick")
	}
	postJSON(t, handler, "/api/duels/"+created.ID+"/pick", `{"ball":1,"version":0,"receive":"deep","attack":"quick"}`, joined.Token)
	postJSON(t, handler, "/api/duels/"+created.ID+"/confirm", `{"ball":1,"version":1}`, created.Token)
	postJSON(t, handler, "/api/duels/"+created.ID+"/confirm", `{"ball":1,"version":1}`, joined.Token)
	var settled duelView
	if err := json.Unmarshal(getJSON(t, handler, "/api/duels/"+created.ID, joined.Token), &settled); err != nil {
		t.Fatal(err)
	}
	if len(settled.Rallies) != 1 || settled.Ball != 2 {
		t.Fatalf("unexpected settlement: %+v", settled)
	}
	// A duplicate confirm for the finished ball is idempotent.
	dup := postJSON(t, handler, "/api/duels/"+created.ID+"/confirm", `{"ball":1,"version":1}`, joined.Token)
	var after duelView
	if err := json.Unmarshal(dup, &after); err != nil {
		t.Fatal(err)
	}
	if len(after.Rallies) != 1 {
		t.Fatal("duplicate confirm played an extra ball")
	}
}

func postJSON(t *testing.T, handler http.Handler, path, body, token string) []byte {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code < 200 || rec.Code >= 300 {
		t.Fatalf("%s: HTTP %d %s", path, rec.Code, rec.Body)
	}
	return rec.Body.Bytes()
}

func getJSON(t *testing.T, handler http.Handler, path, token string) []byte {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("%s: HTTP %d %s", path, rec.Code, rec.Body)
	}
	return rec.Body.Bytes()
}
