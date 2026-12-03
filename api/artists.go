package api

import (
	"errors"
	"fmt"

	"groupie-tracker/models"
)

// ErrNotFound lets other packages tell "no such artist" apart from "API is down".
var ErrNotFound = errors.New("not found")

// GetArtists returns every artist from the API.
func GetArtists() ([]models.Artist, error) {
	var artists []models.Artist
	if err := fetchJSON("/artists", &artists); err != nil {
		return nil, err
	}
	return artists, nil
}

// GetArtist returns one artist by ID, or ErrNotFound.
func GetArtist(id int) (models.Artist, error) {
	artists, err := GetArtists()
	if err != nil {
		return models.Artist{}, err
	}
	for _, a := range artists {
		if a.ID == id {
			return a, nil
		}
	}
	return models.Artist{}, fmt.Errorf("artist %d: %w", id, ErrNotFound)
}
