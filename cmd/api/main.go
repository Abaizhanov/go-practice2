package main

import (
	"log"
	"net/http"

	"go-practice2/internal/handlers"
	"go-practice2/internal/middleware"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/user", handlers.UserHandler)

	app := middleware.Auth(mux)

	log.Println("Listening on :8080")
	if err := http.ListenAndServe(":8080", app); err != nil {
		log.Fatal(err)
	}
}
