// Package filter decides which vacancies are worth sending at all.
package filter

import (
	"regexp"
	"strings"

	"github.com/polinaFilippova314/job-bot/internal/job"
)

// HomeCountry is the country the candidate works from.
const HomeCountry = "Finland"

// tooSeniorLevels are seniority values from the source that we skip.
// Compared in lower case. Empty seniority is kept on purpose:
// many vacancies simply don't state a level.
var tooSeniorLevels = map[string]bool{
	"senior":    true,
	"lead":      true,
	"staff":     true,
	"principal": true,
	"director":  true,
	"executive": true,
	"manager":   true,
}

// tooSeniorTitle catches level words in the title, because some sources
// leave seniority empty but write "Senior ..." in the title.
var tooSeniorTitle = regexp.MustCompile(`(?i)\b(senior|sr\.?|lead|staff|principal|head of|director|architect|manager)\b`)

// Reason explains why a job was rejected; empty means the job is kept.
type Reason string

const (
	Keep       Reason = ""
	TooSenior  Reason = "too senior"
	NotAllowed Reason = "not open to " + HomeCountry
)

// Check returns Keep if the job passes all filters, or the reason it was rejected.
func Check(j job.Job) Reason {
	if isTooSenior(j) {
		return TooSenior
	}
	if !openToHomeCountry(j) {
		return NotAllowed
	}
	return Keep
}

func isTooSenior(j job.Job) bool {
	for _, level := range j.Seniority {
		if tooSeniorLevels[strings.ToLower(strings.TrimSpace(level))] {
			return true
		}
	}
	return tooSeniorTitle.MatchString(j.Title)
}

// openToHomeCountry implements the location rule:
//   - a job in Finland fits in any format (office, hybrid, remote);
//   - a job elsewhere fits only if it is remote and not limited to other countries.
//
// Empty Locations means "anywhere", which only makes sense for remote jobs;
// an office job with an unknown location is rejected.
func openToHomeCountry(j job.Job) bool {
	for _, c := range j.Locations {
		if strings.EqualFold(strings.TrimSpace(c), HomeCountry) {
			return true
		}
	}
	return j.Remote && len(j.Locations) == 0
}
