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

On Windows, your default browser should open automatically to:

```text
http://localhost:8080
```

You can also open any browser and navigate directly to:

```text
http://localhost:8080
```

### Run tests

To run the automated search test suite:

```bash
go test ./api -v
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
- Resilience: the application detects missing query parameters, invalid IDs, unknown routes, and external API failures, returning suitable HTTP status codes such as `400 Bad Request`, `404 Not Found`, `405 Method Not Allowed`, `500 Internal Server Error`, and `502 Bad Gateway`, rendered through the error page.
