package handlers

import (
	"html/template"
	"net/http"
	"strings"

	"groupie-tracker/api"
)

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		RenderError(w, http.StatusMethodNotAllowed,
			"405 Method Not Allowed")
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))

	if query == "" {
		RenderError(w, http.StatusBadRequest,
			"400 Bad Request: Empty search query")
		return
	}

	artists, err := api.GetArtists()
	if err != nil {
		RenderError(w, http.StatusBadGateway,
			"Artist data is temporarily unavailable. Please try again later.")
		return
	}

	relations, err := api.GetAllRelations()
	if err != nil {
		RenderError(w, http.StatusBadGateway,
			"Concert information is temporarily unavailable. Please try again later.")
		return
	}

	matches := api.Search(artists, relations, query)
	
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		RenderError(w, http.StatusInternalServerError,
			"500 Internal Server Error")
		return
	}

	data := map[string]any{
		"Query":   query,
		"Artists": matches,
		"View":    validView(r.URL.Query().Get("view")),
	}

	if err := tmpl.Execute(w, data); err != nil {
		RenderError(w, http.StatusInternalServerError,
			"500 Internal Server Error")
		return
	}
}
