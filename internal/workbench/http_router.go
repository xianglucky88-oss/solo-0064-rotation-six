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
	mux.HandleFunc("POST /api/duels", duelCreateHTTP)
	mux.HandleFunc("POST /api/duels/{id}/join", duelJoinHTTP)
	mux.HandleFunc("GET /api/duels/{id}", duelStateHTTP)
	mux.HandleFunc("PUT /api/duels/{id}/pick", duelPickHandler)
	mux.HandleFunc("POST /api/duels/{id}/pick", duelPickHandler)
	mux.HandleFunc("POST /api/duels/{id}/confirm", duelConfirmHandler)
	mux.HandleFunc("POST /api/duels/{id}/withdraw", duelWithdrawHandler)
	mux.Handle("GET /", http.FileServer(http.FS(ui)))
	return mux
}
