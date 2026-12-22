package himalayas

// Job is one vacancy from the Himalayas search API.
type Job struct {
	Title                string   `json:"title"`
	CompanyName          string   `json:"companyName"`
	Excerpt              string   `json:"excerpt"`
	Description          string   `json:"description"`
	Seniority            []string `json:"seniority"`
	LocationRestrictions []string `json:"locationRestrictions"`
	ApplicationLink      string   `json:"applicationLink"`
	GUID                 string   `json:"guid"`
	PubDate              int64    `json:"pubDate"`
	MinSalary            *float64 `json:"minSalary"`
}

// SearchResponse is the whole response from /jobs/api/search.
type SearchResponse struct {
	TotalCount int   `json:"totalCount"`
	Jobs       []Job `json:"jobs"`
}
