package main

import (
	"log"
	"net/http"
	"time"

	"github.com/YBekmoldauly/go-shortener/internal/handler"
	"github.com/YBekmoldauly/go-shortener/internal/repository"
)

func main() {
	repo := repository.NewMemoryRepo()
	h := handler.NewShortener(repo, "http://localhost:8080")

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("listening on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
