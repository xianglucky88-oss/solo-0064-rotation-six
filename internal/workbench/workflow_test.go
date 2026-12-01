package workbench

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPWorkflow(t *testing.T) {
	handler := Handler()
	for _, path := range []string{"/", "/app.js", "/endgame.js", "/endgame-controls.js", "/trial-actions.js", "/api/demo"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != 200 || response.Body.Len() == 0 {
			t.Fatalf("%s: HTTP %d", path, response.Code)
		}
	}
	sample, err := json.Marshal(demo())
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(sample)))
	if response.Code != 200 {
		t.Fatalf("run: HTTP %d %s", response.Code, response.Body)
	}
	var out result
	if err := json.NewDecoder(response.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Lineup) != 6 || len(out.Bench) != 2 || out.Server != "home" {
		t.Fatalf("bad setup: %+v", out)
	}
	bad := httptest.NewRecorder()
	handler.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewBufferString(`{"unexpected":true}`)))
	if bad.Code != 400 {
		t.Fatalf("invalid input: HTTP %d", bad.Code)
	}
}

func TestReplayAndRotation(t *testing.T) {
	input := demo()
	input.Target = 5
	for i := 0; i < 20; i++ {
		old, err := run(input)
		if err != nil {
			t.Fatal(err)
		}
		if old.Winner != "" {
			break
		}
		input.Actions = append(input.Actions, Action{Receive: "balanced", Attack: "wing", Block: "read"})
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
	if first.Winner == "" || !bytes.Equal(a, b) || first.Home+first.Away != len(first.Rallies) {
		t.Fatal("invalid deterministic result")
	}
	m := newMatch(input)
	m.award("away")
	m.award("home")
	if m.line[0] != 1 || m.awayLine[0] != 1 {
		t.Fatal("side-out did not rotate")
	}
}
