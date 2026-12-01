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
	mux.HandleFunc("POST /api/run", runHTTP)
	mux.HandleFunc("POST /api/serve-plan", servePlanHTTP)
	mux.HandleFunc("POST /api/serve-aim", servePlanHTTP)
	mux.HandleFunc("POST /api/serve-target", servePlanHTTP)
	mux.HandleFunc("POST /api/aim/plan", servePlanHTTP)
	mux.HandleFunc("GET /api/serve-plan/example", servePlanExampleHTTP)
	mux.HandleFunc("GET /api/serve-plan/demo", servePlanExampleHTTP)
	mux.HandleFunc("GET /api/serve-verify", serveVerifyHTTP)
	mux.HandleFunc("GET /api/serve-check", serveVerifyHTTP)
	mux.Handle("GET /", http.FileServer(http.FS(ui)))
	return mux
}
