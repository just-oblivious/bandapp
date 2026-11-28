package server

import (
	"bandapp/internal/store"
	"embed"
	"net/http"
)

//go:embed static/*

var static embed.FS

func Serve(store *store.Store, addr string) error {
	http.Handle("/static/", http.FileServerFS(static))

	return http.ListenAndServe(addr, nil)
}
