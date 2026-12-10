package api

import (
	"strconv"
	"strings"

	"groupie-tracker/models"
)

// normalize makes comparison case-insensitive and ignores stray spaces and commas.
// It turns both "north_carolina-usa" and "North Carolina, USA" into "north carolina usa".
func normalize(s string) string {
	s = strings.NewReplacer("_", " ", "-", " ", ",", " ").Replace(strings.ToLower(s))
	return strings.Join(strings.Fields(s), " ")
}

func matches(a models.Artist, rel models.Relation, q string) bool {
	if strings.Contains(normalize(a.Name), q) {
		return true
	}
	for _, m := range a.Members {
		if strings.Contains(normalize(m), q) {
			return true
		}
	}
	if strings.Contains(strconv.Itoa(a.CreationDate), q) {
		return true
	}
	if strings.Contains(a.FirstAlbum, q) {
		return true
	}
	for loc := range rel.DatesLocations {
		if strings.Contains(normalize(loc), q) {
			return true
		}
	}
	return false
}

// Search returns the artists matching query, keeping the original order.
// An empty query returns everyone.
func Search(artists []models.Artist, rels map[int]models.Relation, query string) []models.Artist {
	q := normalize(query)
	if q == "" {
		return artists
	}
	var out []models.Artist
	for _, a := range artists {
		if matches(a, rels[a.ID], q) {
			out = append(out, a)
		}
	}
	return out
}
