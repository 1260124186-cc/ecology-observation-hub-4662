package main

import (
	"log"
	"net/http"
	"time"

	"example.com/ecology-observation-hub/internal/catalog"
	"example.com/ecology-observation-hub/internal/httpapi"
	"example.com/ecology-observation-hub/internal/service"
)

func main() {
	application := service.NewApplication(catalog.NewMemoryStore(), service.SystemClock{})
	if err := application.SeedForestExample(); err != nil {
		log.Fatal(err)
	}
	if _, err := application.EnsureForestSample(); err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              "127.0.0.1:18091",
		Handler:           httpapi.NewServer(application).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("ecology observation hub listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
