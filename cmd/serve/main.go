package main

import (
	"bandapp/internal/server"
	"bandapp/internal/store"
	"log"
)

func main() {
	store, err := store.NewStore("app.db")
	if err != nil {
		log.Fatal(err)
	}
	if err := server.Serve(store, ":8080"); err != nil {
		log.Fatal(err)
	}
}
