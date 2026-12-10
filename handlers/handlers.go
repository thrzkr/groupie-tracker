package handlers

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"groupie-tracker/api"
	"groupie-tracker/models"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		RenderError(w, http.StatusNotFound, "404 Page Not Found")
		return
	}

	if r.Method != http.MethodGet {
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}

	artists, err := api.GetArtists()
	if err != nil {
		RenderError(w, http.StatusBadGateway,
			"Artist data is temporarily unavailable. Please try again later.")
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		RenderError(w, http.StatusInternalServerError,
			"500 Internal Server Error")
		return
	}

	data := map[string]any{
		"Artists": artists,
	}

	if err := tmpl.Execute(w, data); err != nil {
		RenderError(w, http.StatusInternalServerError,
			"500 Internal Server Error")
	}
}

type artistPageData struct {
	Artist    models.Artist
	Concerts  []models.Concert
	Locations []string
	Dates     []string
	Query     string
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		RenderError(w, http.StatusMethodNotAllowed,
			"405 Method Not Allowed")
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		RenderError(w, http.StatusBadRequest,
			"400 Bad Request: Missing artist ID")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		RenderError(w, http.StatusBadRequest,
			"400 Bad Request: Invalid artist ID")
		return
	}

	artist, err := api.GetArtist(id)
	if errors.Is(err, api.ErrNotFound) {
		RenderError(w, http.StatusNotFound, "404 Artist Not Found")
		return
	}
	if err != nil {
		RenderError(w, http.StatusBadGateway,
			"Artist data is temporarily unavailable. Please try again later.")
		return
	}

	relation, err := api.GetRelation(id)
	if err != nil {
		RenderError(w, http.StatusBadGateway,
			"Concert information is temporarily unavailable. Please try again later.")
		return
	}

	locations, err := api.GetLocations(id)
	if err != nil {
		RenderError(w, http.StatusBadGateway,
			"Concert locations are temporarily unavailable. Please try again later.")
		return
	}

	dates, err := api.GetDates(id)
	if err != nil {
		RenderError(w, http.StatusBadGateway,
			"Concert dates are temporarily unavailable. Please try again later.")
		return
	}

	tmpl, err := template.New("artist.html").Funcs(template.FuncMap{
		"formatDate":     models.FormatDate,
		"formatLocation": models.FormatLocation,
		"countryCode":    models.CountryCode,
	}).ParseFiles("templates/artist.html")
	if err != nil {
		RenderError(w, http.StatusInternalServerError,
			"500 Internal Server Error")
		return
	}

	data := artistPageData{
		Artist:    artist,
		Concerts:  models.Concerts(relation),
		Locations: locations.Locations,
		Dates:     dates.Dates,
		Query:     strings.TrimSpace(r.URL.Query().Get("q")),
	}

	if err := tmpl.Execute(w, data); err != nil {
		RenderError(w, http.StatusInternalServerError,
			"500 Internal Server Error")
	}
}
