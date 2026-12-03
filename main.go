package main

import (
	"log"
	"net/http"
	"os/exec"

	"groupie-tracker/handlers"
)

func main() {
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/artist", handlers.ArtistHandler)
	mux.HandleFunc("/search", handlers.SearchHandler)

	log.Println("Server running on http://localhost:8080")

	exec.Command("cmd", "/c", "start", "http://localhost:8080").Start()

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
