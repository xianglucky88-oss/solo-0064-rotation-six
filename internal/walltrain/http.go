package walltrain

import (
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed ui
var trainerAssets embed.FS

// Handler 挂载借墙一攻训练台的 API 与静态页面。prefix 为外层剥掉的路径前缀
// （例如 "/trainer/"），API 按完整路径注册。
func Handler(prefix string) http.Handler {
	sub, err := fs.Sub(trainerAssets, "ui")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc(prefix+"api/trainer/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "仅支持 GET", http.StatusMethodNotAllowed)
			return
		}
		replyTrainer(w, http.StatusOK, Demo())
	})
	mux.HandleFunc(prefix+"api/trainer/demo-slanted", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "仅支持 GET", http.StatusMethodNotAllowed)
			return
		}
		replyTrainer(w, http.StatusOK, DemoSlanted())
	})
	mux.HandleFunc(prefix+"api/trainer/run", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "仅支持 POST", http.StatusMethodNotAllowed)
			return
		}
		runHTTP(w, r)
	})
	mux.Handle(prefix, http.StripPrefix(strings.TrimSuffix(prefix, "/"), http.FileServer(http.FS(sub))))
	return mux
}

func runHTTP(w http.ResponseWriter, r *http.Request) {
	var in Session
	body := http.MaxBytesReader(w, r.Body, 16<<20)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&in); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			replyTrainer(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "JSON 超过 16 MiB"})
			return
		}
		replyTrainer(w, http.StatusBadRequest, map[string]string{"error": "无效请求：" + err.Error()})
		return
	}
	if decoder.Decode(new(any)) != io.EOF {
		replyTrainer(w, http.StatusBadRequest, map[string]string{"error": "请求必须只有一个 JSON 对象"})
		return
	}
	out, err := Run(in)
	if err != nil {
		replyTrainer(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	replyTrainer(w, http.StatusOK, out)
}

func replyTrainer(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
