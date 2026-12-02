package workbench

// 近网争球的 HTTP 入口：
//
//	GET  /api/contest/demo      完整示例情景
//	POST /api/contest/recommend 试算推荐（只读，原球路与状态不变）
//	POST /api/contest/play      实战核算（触球时刻/触数/得分/轮转）
//	POST /api/contest/saves     保存一条核对记录
//	GET  /api/contest/saves     已存记录列表
//	GET  /api/contest/saves/{id} 重开后取回完整记录
//	DELETE /api/contest/saves/{id}
//
// 所有接口返回 JSON；业务错误返回 422 与 {"error": ...}，请求格式错误返回 400。

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
)

const contestMaxBody = 4 << 20

// Options 配置 workbench Handler 的争球存储等可选项。
type Options struct {
	ContestStore     ContestRecordStore
	ContestStorePath string // 当 ContestStore 为空时，用此路径构造文件存储
}

func registerContestRoutes(mux *http.ServeMux, store ContestRecordStore) {
	mux.HandleFunc("GET /api/contest/demo", func(w http.ResponseWriter, r *http.Request) {
		reply(w, http.StatusOK, contestDemo(r.URL.Query().Get("case")))
	})
	mux.HandleFunc("POST /api/contest/recommend", contestRecommendHTTP)
	mux.HandleFunc("POST /api/contest/play", contestPlayHTTP)
	mux.HandleFunc("POST /api/contest/saves", contestSaveHTTP(store))
	mux.HandleFunc("GET /api/contest/saves", contestListHTTP(store))
	mux.HandleFunc("GET /api/contest/saves/{id}", contestGetHTTP(store))
	mux.HandleFunc("DELETE /api/contest/saves/{id}", contestDeleteHTTP(store))
}

func decodeContestBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	body := http.MaxBytesReader(w, r.Body, contestMaxBody)
	dec := json.NewDecoder(body)
	if err := dec.Decode(dst); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			reply(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "JSON 超过 4 MiB"})
			return false
		}
		reply(w, http.StatusBadRequest, map[string]string{"error": "无效请求：" + err.Error()})
		return false
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		reply(w, http.StatusBadRequest, map[string]string{"error": "请求必须只有一个 JSON 对象"})
		return false
	}
	return true
}

func contestRecommendHTTP(w http.ResponseWriter, r *http.Request) {
	var in ContestInput
	if !decodeContestBody(w, r, &in) {
		return
	}
	out, err := recommend(in)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	reply(w, http.StatusOK, out)
}

func contestPlayHTTP(w http.ResponseWriter, r *http.Request) {
	var req ContestPlayRequest
	if !decodeContestBody(w, r, &req) {
		return
	}
	rec, err := ResolveContest(req)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	// 附上同一情景的推荐，方便核对实战选择与推荐是否一致。
	if rec.Recommendation == nil {
		if rec2, err := recommend(req.Scenario); err == nil {
			rec.Recommendation = rec2.Recommendation
		}
	}
	reply(w, http.StatusOK, rec)
}

func contestSaveHTTP(store ContestRecordStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var rec ContestRecord
		if !decodeContestBody(w, r, &rec) {
			return
		}
		if len(rec.Contacts) == 0 && rec.Outcome == "" {
			reply(w, http.StatusUnprocessableEntity, map[string]string{"error": "没有可保存的核算记录，请先执行实战核算"})
			return
		}
		saved, err := store.Save(&rec)
		if err != nil {
			reply(w, http.StatusInternalServerError, map[string]string{"error": "保存失败：" + err.Error()})
			return
		}
		reply(w, http.StatusOK, saved)
	}
}

func contestListHTTP(store ContestRecordStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := store.List()
		if err != nil {
			reply(w, http.StatusInternalServerError, map[string]string{"error": "读取记录列表失败：" + err.Error()})
			return
		}
		reply(w, http.StatusOK, map[string]any{"records": list})
	}
}

func contestGetHTTP(store ContestRecordStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		rec, err := store.Get(id)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				reply(w, http.StatusNotFound, map[string]string{"error": "记录不存在：" + id})
				return
			}
			reply(w, http.StatusInternalServerError, map[string]string{"error": "读取记录失败：" + err.Error()})
			return
		}
		reply(w, http.StatusOK, rec)
	}
}

func contestDeleteHTTP(store ContestRecordStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := store.Delete(id); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				reply(w, http.StatusNotFound, map[string]string{"error": "记录不存在：" + id})
				return
			}
			reply(w, http.StatusInternalServerError, map[string]string{"error": "删除失败：" + err.Error()})
			return
		}
		reply(w, http.StatusOK, map[string]string{"ok": "true", "id": id})
	}
}
