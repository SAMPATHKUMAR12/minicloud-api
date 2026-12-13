package main

import (
	"log"
	"net/http"

	"github.com/SAMPATHKUMAR12/minicloud-api/internal/api"
	"github.com/SAMPATHKUMAR12/minicloud-api/internal/store"
)

func main() {
	st := store.NewMemoryStore() // create the dependency
	h := api.NewHandler(st)      // inject it into the handler

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", h.Routes()))
}
