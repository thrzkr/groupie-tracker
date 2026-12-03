package api

import (
	"fmt"

	"groupie-tracker/models"
)

// GetLocations returns the concert locations for one artist.
func GetLocations(id int) (models.Location, error) {
	var locations models.Location
	if err := fetchJSON(fmt.Sprintf("/locations/%d", id), &locations); err != nil {
		return models.Location{}, err
	}
	return locations, nil
}

// GetDates returns the concert dates for one artist.
func GetDates(id int) (models.Dates, error) {
	var dates models.Dates
	if err := fetchJSON(fmt.Sprintf("/dates/%d", id), &dates); err != nil {
		return models.Dates{}, err
	}
	return dates, nil
}
