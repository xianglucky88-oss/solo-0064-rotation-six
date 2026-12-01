package workbench

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
)

// servePlanHTTP handles POST /api/serve-plan: deterministic aim analysis over
// the listed offset multiset. It never touches the formal match RNG.
func servePlanHTTP(w http.ResponseWriter, r *http.Request) {
	var req ServePlanRequest
	body := http.MaxBytesReader(w, r.Body, 16<<20)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			reply(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "JSON 超过 16 MiB"})
			return
		}
		reply(w, http.StatusBadRequest, map[string]string{"error": "无效请求：" + err.Error()})
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		reply(w, http.StatusBadRequest, map[string]string{"error": "请求必须只有一个 JSON 对象"})
		return
	}
	out, err := SolveServePlan(req)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	reply(w, http.StatusOK, out)
}

// servePlanExampleHTTP returns the canonical worked scenario from the brief.
// ?variant=sideline restricts the aim to the left court edge.
func servePlanExampleHTTP(w http.ResponseWriter, r *http.Request) {
	variant := r.URL.Query().Get("variant")
	reply(w, http.StatusOK, TextbookServeRequest(variant))
}

// serveVerifyHTTP returns the two-ball both-sides settlement cross-check.
func serveVerifyHTTP(w http.ResponseWriter, r *http.Request) {
	seed := int64(20261201)
	if raw := r.URL.Query().Get("seed"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 1 || v > 99999999 {
			reply(w, http.StatusBadRequest, map[string]string{"error": "seed 必须是 1–99999999 的整数"})
			return
		}
		seed = v
	}
	report, err := BuildServeVerification(seed)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	reply(w, http.StatusOK, report)
}
