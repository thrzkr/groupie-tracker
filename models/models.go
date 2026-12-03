package models

import (
	"fmt"
	"strings"
	"time"
)

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}
type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
}

type Dates struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

// FormatDate converts an API date (DD-MM-YYYY) to a readable date.
func FormatDate(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "*")

	date, err := time.Parse("02-01-2006", value)
	if err != nil {
		return value
	}

	day := date.Day()
	suffix := "th"
	if day%100 < 11 || day%100 > 13 {
		switch day % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}

	return fmt.Sprintf("%d%s %s, %d", day, suffix, date.Month(), date.Year())
}

// FormatLocation converts an API location (place-country) to a readable name.
func FormatLocation(value string) string {
	parts := strings.SplitN(strings.TrimSpace(value), "-", 2)
	if len(parts) != 2 {
		return titleLocationWords(parts[0])
	}

	return titleLocationWords(parts[0]) + ", " + titleCountry(parts[1])
}

func titleLocationWords(value string) string {
	words := strings.Fields(strings.ReplaceAll(value, "_", " "))
	for i, word := range words {
		if word == "" {
			continue
		}
		words[i] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
	}
	return strings.Join(words, " ")
}

func titleCountry(value string) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "_", " "))
	if len(strings.ReplaceAll(value, " ", "")) <= 3 {
		return strings.ToUpper(value)
	}
	return titleLocationWords(value)
}
