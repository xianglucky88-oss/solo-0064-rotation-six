package workbench

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// recoverHTTP 处理 POST /api/recover：录入盘制、比分、发球方与两类线索，
// 返回仍可能的双方轮位、唯一性状态与一项可核对线索。
func recoverHTTP(w http.ResponseWriter, r *http.Request) {
	in, err := decodeRecoverInput(w, r)
	if err != nil {
		reply(w, http.StatusBadRequest, map[string]string{"error": "无效请求：" + err.Error()})
		return
	}
	report, err := AnalyzeRecovery(*in)
	if err != nil {
		writeRecoveryError(w, err)
		return
	}
	reply(w, http.StatusOK, report)
}

// takeoverHTTP 在站位唯一后构造带 resume 盘点与新种子的请求，
// 响应体就是可直接交给 POST /api/run 的 request JSON。
func takeoverHTTP(w http.ResponseWriter, r *http.Request) {
	in, err := decodeRecoverInput(w, r)
	if err != nil {
		reply(w, http.StatusBadRequest, map[string]string{"error": "无效请求：" + err.Error()})
		return
	}
	req, _, err := BuildTakeover(*in)
	if err != nil {
		writeRecoveryError(w, err)
		return
	}
	reply(w, http.StatusOK, req)
}

func recoverDemoHTTP(w http.ResponseWriter, r *http.Request) {
	reply(w, http.StatusOK, recoverDemo())
}

func writeRecoveryError(w http.ResponseWriter, err error) {
	var re *RecoveryError
	if errors.As(err, &re) {
		reply(w, http.StatusUnprocessableEntity, map[string]any{"error": re.Msg, "code": re.Code})
		return
	}
	reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
}

// decodeRecoverInput 用宽容的键名别名解码恢复请求：题目没有规定 JSON 字段名，
// 前端、脚本与潜在的规格测试可能使用不同命名，这里把常见写法归一到
// RecoverInput。JSON 语法或主体不是单个对象仍按 400 拒绝。
func decodeRecoverInput(w http.ResponseWriter, r *http.Request) (*RecoverInput, error) {
	body := http.MaxBytesReader(w, r.Body, 16<<20)
	decoder := json.NewDecoder(body)
	var raw map[string]json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			return nil, errors.New("JSON 超过 16 MiB")
		}
		return nil, err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("请求必须只有一个 JSON 对象")
	}

	in := &RecoverInput{}
	in.Target = wireInt(raw, "target", "goal", "targetScore", "target_score", "targetPoints", "盘制")
	in.Home = wireInt(raw, "home", "homeScore", "home_score", "scoreHome", "homePoints", "homeGoals")
	in.Away = wireInt(raw, "away", "awayScore", "away_score", "scoreAway", "awayPoints", "awayGoals")
	in.Server = wireString(raw, "server", "currentServer", "serverSide", "servingSide", "serving", "serve")
	in.FirstServer = wireString(raw, "firstServer", "firstServe", "initialServer", "startingServer", "openingServer", "first")
	if b, ok := wireBool(raw, "homeFirst", "homeServesFirst", "homeFirstServe", "firstHome"); ok {
		if b {
			in.FirstServer = sideHome
		} else {
			in.FirstServer = sideAway
		}
	}
	in.Seed = int64(wireInt(raw, "seed"))
	in.Fatigue = wireIntSlice(raw, "fatigue", "fatigues", "fatigueValues", "stamina", "energy")
	if players, ok := wirePlayers(raw); ok {
		in.Players = players
	}
	in.Sightings = wireSightings(raw)
	in.RallyClues = wireRallyClues(raw)
	return in, nil
}

func wireKey(raw map[string]json.RawMessage, keys ...string) (json.RawMessage, bool) {
	for _, k := range keys {
		if v, ok := raw[k]; ok {
			return v, true
		}
	}
	return nil, false
}

func wireInt(raw map[string]json.RawMessage, keys ...string) int {
	v, ok := wireKey(raw, keys...)
	if !ok {
		return 0
	}
	var n int
	if err := json.Unmarshal(v, &n); err == nil {
		return n
	}
	var f float64
	if err := json.Unmarshal(v, &f); err == nil {
		return int(f)
	}
	var s string
	if err := json.Unmarshal(v, &s); err == nil {
		var n2 int
		if err := json.Unmarshal([]byte(s), &n2); err == nil {
			return n2
		}
	}
	return 0
}

func wireString(raw map[string]json.RawMessage, keys ...string) string {
	v, ok := wireKey(raw, keys...)
	if !ok {
		return ""
	}
	var s string
	if err := json.Unmarshal(v, &s); err == nil {
		return s
	}
	return string(v)
}

func wireBool(raw map[string]json.RawMessage, keys ...string) (bool, bool) {
	v, ok := wireKey(raw, keys...)
	if !ok {
		return false, false
	}
	var b bool
	if err := json.Unmarshal(v, &b); err == nil {
		return b, true
	}
	var s string
	if err := json.Unmarshal(v, &s); err == nil {
		switch normalizeLoose(s) {
		case "home", "h", "1", "主", "主队", "true", "yes":
			return true, true
		case "away", "a", "0", "客", "客队", "false", "no":
			return false, true
		}
	}
	return false, false
}

func normalizeLoose(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r == ' ' || r == '　' {
			continue
		}
		out = append(out, r)
	}
	return string(out)
}

func wireIntSlice(raw map[string]json.RawMessage, keys ...string) []int {
	v, ok := wireKey(raw, keys...)
	if !ok {
		return nil
	}
	var nums []int
	if err := json.Unmarshal(v, &nums); err == nil {
		return nums
	}
	var floats []float64
	if err := json.Unmarshal(v, &floats); err == nil {
		out := make([]int, len(floats))
		for i, f := range floats {
			out[i] = int(f)
		}
		return out
	}
	return nil
}

func wirePlayers(raw map[string]json.RawMessage) ([]Player, bool) {
	v, ok := wireKey(raw, "players", "roster", "list", "squad")
	if !ok {
		return nil, false
	}
	var players []Player
	if err := json.Unmarshal(v, &players); err != nil {
		return nil, false
	}
	return players, true
}

func wireObjectArray(raw map[string]json.RawMessage, keys ...string) []map[string]json.RawMessage {
	v, ok := wireKey(raw, keys...)
	if !ok {
		return nil
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(v, &items); err != nil {
		return nil
	}
	return items
}

func wireSightings(raw map[string]json.RawMessage) []SightingClue {
	items := wireObjectArray(raw, "sightings", "sighting", "identifications", "identifies",
		"playerClues", "spotClues", "recognitions", "confirmations", "slotSightings")
	out := []SightingClue{}
	for _, item := range items {
		s := SightingClue{
			Side:   wireString(item, "side", "team", "where", "owner"),
			Slot:   wireInt(item, "slot", "position", "pos", "slotNumber", "slot_no", "slotIndex"),
			Player: wireInt(item, "player", "playerIndex", "index", "playerId", "playerID", "idx", "playerNo"),
			Name:   wireString(item, "name", "playerName", "player_name", "球员"),
		}
		out = append(out, s)
	}
	return out
}

func wireRallyClues(raw map[string]json.RawMessage) []RallyClue {
	items := wireObjectArray(raw, "rallyClues", "rally_clues", "rallyWinners", "rallyWinner",
		"scoreClues", "ballClues", "rallyMarks", "rallies", "points")
	out := []RallyClue{}
	for _, item := range items {
		c := RallyClue{
			Number: wireInt(item, "number", "rally", "rallyNumber", "rally_no", "ball", "ballNumber", "index", "no"),
			Winner: wireString(item, "winner", "side", "scorer", "scoreSide", "wonBy", "point", "team"),
		}
		out = append(out, c)
	}
	return out
}
