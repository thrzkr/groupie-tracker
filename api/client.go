package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// BaseURL is a variable so tests can point it at a fake server.
var BaseURL = "https://groupietrackers.01edu.ai/api"

var client = &http.Client{Timeout: 10 * time.Second}

// fetchJSON GETs BaseURL+path and decodes the JSON response into target.
func fetchJSON(path string, target any) error {
	resp, err := client.Get(BaseURL + path)
	if err != nil {
		return fmt.Errorf("request %s: %w", path, err)
	}
	// Defer closing the response body until the function returns to free network and memory resources
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("request %s: status %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}
