package workbench

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed ui
var assets embed.FS

// Handler 返回零配置处理器：争球记录使用内存存储（适用于测试与嵌入场景）。
// 生产服务（main）应使用 NewHandler 并指定文件存储路径，以便保存重开后核对。
func Handler() http.Handler {
	return NewHandler(Options{})
}

// NewHandler 构造完整工作台处理器，包括原比赛接口与近网争球接口。
func NewHandler(opt Options) http.Handler {
	ui, err := fs.Sub(assets, "ui")
	if err != nil {
		panic(err)
	}
	store := opt.ContestStore
	if store == nil {
		if opt.ContestStorePath != "" {
			if fileStore, err := NewFileContestStore(opt.ContestStorePath); err == nil {
				store = fileStore
			}
		}
		if store == nil {
			store = NewMemoryContestStore()
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) { reply(w, http.StatusOK, demo()) })
	mux.HandleFunc("POST /api/run", runHTTP)
	registerContestRoutes(mux, store)
	mux.Handle("GET /", http.FileServer(http.FS(ui)))
	return mux
}
