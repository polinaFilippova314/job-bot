// Package job holds the common vacancy model shared by all sources.
package job

import "time"

// Job is one vacancy in a source-independent format.
// Every source (Himalayas, Remote OK, email alerts...) converts its own
// data into this struct, so storage, matching and Telegram only know about Job.
type Job struct {
	ID          string // unique across all sources, e.g. "himalayas:<guid>"
	Source      string // where the vacancy came from, e.g. "himalayas"
	Title       string
	Company     string
	Description string   // full text, used for matching with the resume
	Seniority   []string // may be empty: level not specified
	Locations   []string // countries where the job can be done; empty means anywhere
	Remote      bool     // true if the job can be done fully remotely
	URL         string   // link to apply
	PublishedAt time.Time
	SalaryMin   *float64 // nil when the source does not publish salary
}
