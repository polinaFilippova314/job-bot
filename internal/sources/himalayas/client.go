package himalayas

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/polinaFilippova314/job-bot/internal/job"
)

const baseURL = "https://himalayas.app/jobs/api/search"

// Fetch returns one page of Himalayas search results for the given query,
// already converted to the common job.Job model.
func Fetch(query string) ([]job.Job, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("country", "Finland")
	params.Set("sort", "recent")
	fullURL := baseURL + "?" + params.Encode()

	resp, err := http.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("fetch %q: %w", query, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %q: unexpected status %d", query, resp.StatusCode)
	}

	var allJobs SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&allJobs); err != nil {
		return nil, fmt.Errorf("fetch %q: decode json: %w", query, err)
	}
	jobs := make([]job.Job, 0, len(allJobs.Jobs))
	for _, j := range allJobs.Jobs {
		jobs = append(jobs, j.toJob())
	}
	return jobs, nil
}
