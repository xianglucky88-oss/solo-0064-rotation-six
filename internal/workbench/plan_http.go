package workbench

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// planRequest 在完整回放请求之上携带尚未写入动作序列的死球伤退登记
// 与教练当前草稿，供前端“从任一缺位开始选”时查询每缺位的可行候补。
type planRequest struct {
	request
	Injuries   []int         `json:"injuries,omitempty"`
	Draft      map[int]int   `json:"draft,omitempty"`
	DraftFills []Fill        `json:"draftFills,omitempty"`
	Choices    []Fill        `json:"choices,omitempty"`
	Picks      []Replacement `json:"picks,omitempty"`
	Selections []Replacement `json:"selections,omitempty"`
	// Remaining 可选地覆盖按回放重算出的剩余名额（纯规划/测试用）。
	Remaining *int `json:"remaining,omitempty"`
}

type planResponse struct {
	Plan
	Home           int    `json:"home"`
	Away           int    `json:"away"`
	Server         string `json:"server"`
	Swaps          int    `json:"swaps"`
	MaxSwaps       int    `json:"maxSwaps"`
	RemainingSwaps int    `json:"remainingSwaps"`
	AfterRally     int    `json:"afterRally"`
}

func decodeStrict(w http.ResponseWriter, r *http.Request, dst any) bool {
	body := http.MaxBytesReader(w, r.Body, 16<<20)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			reply(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "JSON 超过 16 MiB"})
		} else {
			reply(w, http.StatusBadRequest, map[string]string{"error": "无效请求：" + err.Error()})
		}
		return false
	}
	if decoder.Decode(new(any)) != io.EOF {
		reply(w, http.StatusBadRequest, map[string]string{"error": "请求必须只有一个 JSON 对象"})
		return false
	}
	return true
}

func runPlanHTTP(w http.ResponseWriter, r *http.Request) {
	var pr planRequest
	if !decodeStrict(w, r, &pr) {
		return
	}
	pr.request.normalize()
	if err := validate(pr.request); err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	m, err := replay(pr.request)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	if m.winner != "" {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": "比赛已结束，不能再登记伤退补位"})
		return
	}

	draft := []Fill{}
	for slot, player := range pr.Draft {
		draft = append(draft, Fill{Slot: slot, Player: player})
	}
	draft = append(draft, pr.DraftFills...)
	draft = append(draft, pr.Choices...)
	for _, group := range [][]Replacement{pr.Picks, pr.Selections} {
		for _, rr := range group {
			f, err := m.resolveFill(rr)
			if err != nil {
				reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
				return
			}
			draft = append(draft, f)
		}
	}

	plan, _, err := m.planPending(pr.Injuries, draft, pr.Remaining)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	reply(w, http.StatusOK, planResponse{
		Plan:           *plan,
		Home:           m.home,
		Away:           m.away,
		Server:         m.server,
		Swaps:          m.swaps,
		MaxSwaps:       m.maxSwaps,
		RemainingSwaps: m.remainingSwaps(),
		AfterRally:     len(m.rallies),
	})
}
