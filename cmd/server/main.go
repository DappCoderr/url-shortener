package main

import (
	"log"
	"net/http"

	"github.com/DappCoderr/url-shortener/internal/handler"
	"github.com/DappCoderr/url-shortener/internal/repository"
	"github.com/DappCoderr/url-shortener/internal/service"
)

func main() {
	log.Println("Starting URL Shortener server...")

	connString := "postgres://admin:password@localhost:5432/urlshortener"

	dbPool := repository.NewPostgresPool(connString)
	defer dbPool.Close()

	// Wire repository -> service -> handler
	urlRepo := repository.NewURLRepository(dbPool)
	urlSvc := service.NewURLService(urlRepo)
	urlHandler := handler.NewURLHandler(urlSvc)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	http.HandleFunc("/api/v1/shorten", urlHandler.Shorten)

	log.Fatal(http.ListenAndServe(":8080", nil))
}