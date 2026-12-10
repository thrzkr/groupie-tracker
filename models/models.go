package models

import (
	"fmt"
	"sort"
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

// countryCodes maps the country part of an API location key
// (e.g. "new_zealand" in "dunedin-new_zealand") to its ISO 3166-1 alpha-2 code.
var countryCodes = map[string]string{
	"argentina":            "ar",
	"australia":            "au",
	"austria":              "at",
	"belarus":              "by",
	"belgium":              "be",
	"brasil":               "br",
	"brazil":               "br",
	"canada":               "ca",
	"chile":                "cl",
	"china":                "cn",
	"colombia":             "co",
	"costa_rica":           "cr",
	"curacao":              "cw",
	"czech_republic":       "cz",
	"denmark":              "dk",
	"finland":              "fi",
	"france":               "fr",
	"french_polynesia":     "pf",
	"germany":              "de",
	"greece":               "gr",
	"hungary":              "hu",
	"india":                "in",
	"indonesia":            "id",
	"ireland":              "ie",
	"italy":                "it",
	"japan":                "jp",
	"korea":                "kr",
	"mexico":               "mx",
	"netherlands":          "nl",
	"new_caledonia":        "nc",
	"new_zealand":          "nz",
	"norway":               "no",
	"peru":                 "pe",
	"philippine":           "ph",
	"philippines":          "ph",
	"poland":               "pl",
	"portugal":             "pt",
	"qatar":                "qa",
	"romania":              "ro",
	"saudi_arabia":         "sa",
	"slovakia":             "sk",
	"spain":                "es",
	"sweden":               "se",
	"switzerland":          "ch",
	"taiwan":               "tw",
	"thailand":             "th",
	"uk":                   "gb",
	"united_arab_emirates": "ae",
	"us":                   "us",
	"usa":                  "us",
}

// CountryCode returns the lowercase ISO country code for an API location key
// such as "dunedin-new_zealand", or "" when the country is unknown.
func CountryCode(location string) string {
	parts := strings.SplitN(strings.TrimSpace(location), "-", 2)
	if len(parts) != 2 {
		return ""
	}
	return countryCodes[strings.ToLower(parts[1])]
}

// Concert is a single show: one date in one location.
type Concert struct {
	Location string
	Date     string
}

// Concerts splits a relation into one Concert per date, oldest first.
// Shows on the same day are ordered by location.
func Concerts(relation Relation) []Concert {
	var concerts []Concert
	for location, dates := range relation.DatesLocations {
		for _, date := range dates {
			concerts = append(concerts, Concert{Location: location, Date: date})
		}
	}

	sort.Slice(concerts, func(i, j int) bool {
		a, b := parseDate(concerts[i].Date), parseDate(concerts[j].Date)
		if !a.Equal(b) {
			return a.Before(b)
		}
		return concerts[i].Location < concerts[j].Location
	})

	return concerts
}

// parseDate reads an API date (DD-MM-YYYY, sometimes with a leading "*").
// Unreadable dates return the zero time and sort first.
func parseDate(value string) time.Time {
	date, _ := time.Parse("02-01-2006", strings.TrimPrefix(strings.TrimSpace(value), "*"))
	return date
}
