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
	mux.HandleFunc("GET /api/demo/injury-plan", demoInjuryPlanHTTP)
	mux.HandleFunc("GET /api/demo/injury-replay", demoInjuryReplayHTTP)
	mux.HandleFunc("POST /api/run", runHTTP)
	mux.HandleFunc("POST /api/plan", runPlanHTTP)
	mux.HandleFunc("POST /api/injury/plan", runPlanHTTP)
	mux.HandleFunc("POST /api/injuries/plan", runPlanHTTP)
	mux.HandleFunc("POST /api/substitutions/plan", runPlanHTTP)
	mux.Handle("GET /", http.FileServer(http.FS(ui)))
	return mux
}
