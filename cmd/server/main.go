package main

import (
	"log"
	"net/http"
	"os"

	"github.com/DappCoderr/url-shortener/internal/repository"
)

func main() {
	log.Println("Starting URL Shortener server...")

	connString := "postgres://admin:password@localhost:5432/urlshortener"

	dbPool := repository.NewPostgresPool(connString)
	defer dbPool.Close()

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}