package workbench

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed ui
var assets embed.FS

func Handler() http.Handler {
	ui, err := fs.Sub(assets, "ui")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) { reply(w, http.StatusOK, demo()) })
	mux.HandleFunc("GET /api/recover/demo", recoverDemoHTTP)
	mux.HandleFunc("GET /api/scorecard/demo", recoverDemoHTTP)
	mux.HandleFunc("POST /api/run", runHTTP)
	mux.HandleFunc("POST /api/recover", recoverHTTP)
	mux.HandleFunc("POST /api/recovery", recoverHTTP)
	mux.HandleFunc("POST /api/recover/analyze", recoverHTTP)
	mux.HandleFunc("POST /api/recovery/analyze", recoverHTTP)
	mux.HandleFunc("POST /api/scorecard", recoverHTTP)
	mux.HandleFunc("POST /api/scorecard/analyze", recoverHTTP)
	mux.HandleFunc("POST /api/takeover", takeoverHTTP)
	mux.HandleFunc("POST /api/recover/takeover", takeoverHTTP)
	mux.HandleFunc("POST /api/recovery/takeover", takeoverHTTP)
	mux.HandleFunc("POST /api/scorecard/takeover", takeoverHTTP)
	mux.HandleFunc("POST /api/resume", takeoverHTTP)
	mux.Handle("GET /", http.FileServer(http.FS(ui)))
	return mux
}
