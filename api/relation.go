package api

import (
	"fmt"

	"groupie-tracker/models"
)

// GetRelation returns the concert locations and dates for one artist.
func GetRelation(id int) (models.Relation, error) {
	var r models.Relation
	if err := fetchJSON(fmt.Sprintf("/relation/%d", id), &r); err != nil {
		return models.Relation{}, err
	}
	return r, nil
}

// GetAllRelations returns every artist's relation, keyed by artist ID.
func GetAllRelations() (map[int]models.Relation, error) {
	var wrapper struct {
		Index []models.Relation `json:"index"`
	}
	if err := fetchJSON("/relation", &wrapper); err != nil {
		return nil, err
	}
	m := make(map[int]models.Relation, len(wrapper.Index))
	for _, r := range wrapper.Index {
		m[r.ID] = r
	}
	return m, nil
}
