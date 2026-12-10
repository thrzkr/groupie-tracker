package api

import (
	"testing"

	"groupie-tracker/models"
)

func TestSearch(t *testing.T) {
	artists := []models.Artist{
		{ID: 1, Name: "Queen", Members: []string{"Freddie Mercury"}, CreationDate: 1970, FirstAlbum: "14-12-1973"},
		{ID: 2, Name: "Juice Wrld", Members: []string{" Jarad Higgins"}, CreationDate: 2015, FirstAlbum: "23-05-2018"},
	}
	rels := map[int]models.Relation{
		1: {ID: 1, DatesLocations: map[string][]string{"north_carolina-usa": {"14-02-2020"}}},
	}

	tests := []struct {
		name  string
		query string
		want  int
	}{
		{"by name", "queen", 1},
		{"case insensitive", "QUEEN", 1},
		{"partial name", "que", 1},
		{"member with stray space", "jarad", 1},
		{"creation year", "1970", 1},
		{"first album year", "1973", 1},
		{"location", "north carolina", 1},
		{"location as displayed", "North Carolina, USA", 1},
		{"no match", "zzzz", 0},
		{"empty query returns all", "", 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Search(artists, rels, tc.query)
			if len(got) != tc.want {
				t.Errorf("Search(%q) returned %d results, want %d", tc.query, len(got), tc.want)
			}
		})
	}
}
