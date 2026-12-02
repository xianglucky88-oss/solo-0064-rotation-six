package main

import (
	"example.com/rotation-six/internal/workbench"
	"flag"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	address := flag.String("addr", "127.0.0.1:8164", "listen address")
	defaultStore := os.Getenv("ROTATION_SIX_CONTEST_STORE")
	if defaultStore == "" {
		defaultStore = "data/contest-records.json"
	}
	contestStore := flag.String("contest-store", defaultStore, "争球记录保存文件（置空则仅用内存存储）")
	flag.Parse()

	options := workbench.Options{}
	if *contestStore != "" {
		options.ContestStorePath = *contestStore
	}
	server := &http.Server{Addr: *address, Handler: workbench.NewHandler(options), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 45 * time.Second}
	log.Printf("Open http://%s", *address)
	log.Printf("Contest records store: %s", storeDescription(*contestStore))
	log.Fatal(server.ListenAndServe())
}

func storeDescription(path string) string {
	if path == "" {
		return "memory only"
	}
	return path
}
