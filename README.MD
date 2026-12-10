# Groupie Tracker

## Description

Groupie Tracker is a web application built with Go that consumes a RESTful API to display information about bands and artists, their past and upcoming concert dates, and tour locations. The application includes a dynamic search system that allows users to search by artist or band name, member names, creation dates, first album releases, and concert locations.

The project is built with server-side rendering using Go templates (`html/template`) and standard HTTP client-server interactions, with no JavaScript required.

## Authors

- Hiba
- Zahra
- Taher

## Usage

Follow these steps to run the application locally on your machine:

### Prerequisites

Make sure you have Go installed on your system.

### Clone the repository

```bash
git clone <repository-url>
cd groupie-tracker
```

### Run the server

Execute the following command in the project root:

```bash
go run .
```

### Access the application

The server starts on port `8080`.

Open any browser and go to:

```text
http://localhost:8080
```

### Run tests

To run all the automated tests (search, date formatting and the concert list):

```bash
go test ./... -v
```

## Features

- **Artist grid:** every artist as a card with a round image, name and “Band” or “Solo artist”. Cards zoom slightly on hover, and the name is underlined when you point at it.
- **Search:** one search bar for artists, members, creation dates, first albums and concert locations, with a result count and a friendly message when nothing matches.
- **Artist page:** a banner tinted by the artist's own image, the formation year, first album and member count, the members, a numbered list of concerts (one row per date and city, oldest first, each with the country's square flag), and all locations and dates.
- **Error page:** a large status code, the reason, and a button back to the artists.
- **Responsive:** 4 columns on wide screens, 3 on tablets and 2 on phones; the header, banner and concert list shrink to fit small screens.
- **Liquid glass header:** the logo and search bar are frosted glass, and the header stays pinned to the top while scrolling.
- **Easy navigation:** `Alt+S` focuses the search bar, concert cities link to related artists, and the artist page remembers the search you came from (breadcrumb).

## Shneiderman's 8 Golden Rules

| Rule | How Groupie Tracker follows it |
|---|---|
| **Strive for consistency** | Every page (home, search, artist, error) shares the same header, search bar, footer, colours, fonts and button styles from `static/styles.css`. |
| **Enable frequent users to use shortcuts** | `Alt+S` jumps to the search bar (`accesskey`). Concert cities are links that search for related artists in one click. |
| **Offer informative feedback** | Hover, focus and pressed states on every card, link and button; the search bar border turns green while typing; result counts (“2 artists”, “19 concerts”). |
| **Design dialogue to yield closure** | A search ends on a page titled with the query and the number of results; an artist page shows a breadcrumb (Artists › Results for “query” › Artist) so the user always knows where they are. |
| **Offer simple error handling** | The search box can't be submitted empty; a search with no matches explains what to try and offers “Show all artists”; invalid pages show a clear error page with a way back. Searches ignore case, extra spaces and commas, so “Lyon, France” works. |
| **Permit easy reversal of actions** | “Clear search” on every results page; the artist page's breadcrumb returns to the search results the user came from (or to all artists). |
| **Support internal locus of control** | Nothing happens without the user's action: no pop-ups, redirects or auto-playing content, no browser autocomplete dropdown, and no overscroll bounce. |
| **Reduce short-term memory load** | The query stays in the search bar on the results and artist pages; the breadcrumb names the previous page; concerts list the city and date together in one row. |

## Project Structure

```text
main.go                 server setup and routes
api/                    API client, data fetching and search
handlers/               page handlers and the error page
models/                 data types, date/location formatting, concerts and country codes
templates/              index.html, artist.html, error.html
static/styles.css       shared styles for every page
static/index.css        home and search page
static/artist.css       artist page
static/error.css        error page
```

## Implementation Details

### 1. Data Fetching and Decoding Architecture

- HTTP Client: a unified HTTP client with a 10-second timeout (`api/client.go`) communicates with the external Groupie Tracker REST API.
- Decoding: responses in JSON format are unmarshaled directly into Go structs (`models/models.go`) using `json.NewDecoder`.
- Struct tags such as `json:"datesLocations"` map camelCase API keys to exported Go fields.

### 2. Search and Normalization Algorithm

The search feature in `api/search.go` filters artists based on user input using the following logic:

#### Query normalization (`normalize`)

- Removes leading and trailing whitespace with `strings.TrimSpace()`.
- Converts the query to lowercase with `strings.ToLower()` for case-insensitive matching.
- Replaces underscores (`_`) and hyphens (`-`) with spaces to normalize concert-location names.

Example:

```text
north_carolina-usa
```

becomes:

```text
north carolina usa
```

#### Matching evaluation (`matches`)

The normalized query is checked against the following fields for each artist:

- artist or band name
- any member name in the `Members` slice
- band creation year (`CreationDate`, converted to string using `strconv.Itoa`)
- first album release year/date (`FirstAlbum`)
- any concert location present as keys in `Relation.DatesLocations`

#### Filtering

- If the query is empty, the complete artist list is returned.
- If a search query is provided, only artists matching at least one criterion are included, while preserving the original order.

### 3. Server-Side Rendering and Error Handling

- Routing: handled with Go's `http.ServeMux` for `/`, `/artist`, and `/search`.
- Template execution: views are compiled on request from the `templates/` directory (`index.html`, `artist.html`, and `error.html`).
- Static files: stylesheets and the favicon are served from `static/` under `/static/`.
- Resilience: the application detects missing query parameters, invalid IDs, unknown routes, and external API failures, returning suitable HTTP status codes such as `400 Bad Request`, `404 Not Found`, `405 Method Not Allowed`, `500 Internal Server Error`, and `502 Bad Gateway`, rendered through the error page.

### 4. Concert List and Country Flags

- The API groups concert dates by location. `models.Concerts` splits them into one `Concert` (a location and a date) per show and sorts them by date, oldest first; shows on the same day are ordered by location.
- `models.CountryCode` turns a location key such as `dunedin-new_zealand` into its two-letter country code (`nz`). It covers every country spelling used by the API, including `usa`/`us`, `brasil`/`brazil` and `uk`.
- The artist page shows each country's square flag using the open-source [flag-icons](https://github.com/lipis/flag-icons) stylesheet, loaded from the jsDelivr CDN. Without an internet connection the flags (like the artist images) don't load; unknown countries show a pin instead.

### 5. Styling

- Plain CSS only, with no frameworks. Every page loads the shared `styles.css`, then its own stylesheet (`index.css`, `artist.css` or `error.css`).
- Shared colours are CSS variables in `styles.css` (for example `--accent`, `--muted`, `--panel`, `--tile`).
- The header uses `position: sticky` and `backdrop-filter` for the glass effect; the artist banner blurs the artist's image, passed to CSS as `--hero-image`; the concert list is numbered with CSS counters.
- Breakpoints at 1000px, 760px and 460px adapt the layout to tablets and phones. Overscroll bounce is turned off.
