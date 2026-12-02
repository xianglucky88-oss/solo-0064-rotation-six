package workbench

import (
	"embed"
	"io/fs"
	"net/http"

	"example.com/rotation-six/internal/walltrain"
)

//go:embed ui
var assets embed.FS

func Handler() http.Handler {
	ui, err := fs.Sub(assets, "ui")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "仅支持 GET", http.StatusMethodNotAllowed)
			return
		}
		reply(w, http.StatusOK, demo())
	})
	mux.HandleFunc("/api/run", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "仅支持 POST", http.StatusMethodNotAllowed)
			return
		}
		runHTTP(w, r)
	})
	mux.Handle("/trainer/", walltrain.Handler("/trainer/"))
	mux.Handle("/", http.FileServer(http.FS(ui)))
	return mux
}
