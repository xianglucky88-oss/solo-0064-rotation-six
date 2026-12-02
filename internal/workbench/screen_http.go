package workbench

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// screenHTTP 处理发球掩护的查看与试选：复现比赛后评估下一球，但不打球。
func screenHTTP(w http.ResponseWriter, r *http.Request) {
	var req screenRequest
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
	if decoder.Decode(new(any)) != io.EOF {
		reply(w, http.StatusBadRequest, map[string]string{"error": "请求必须只有一个 JSON 对象"})
		return
	}
	m, err := playTo(req.request)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	if m.winner != "" {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": "比赛已结束"})
		return
	}
	if err := m.checkScreen(&req.Screen); err != nil {
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	reply(w, http.StatusOK, m.screenView(&req.Screen))
}
