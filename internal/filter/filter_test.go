package filter

import (
	"testing"

	"github.com/polinaFilippova314/job-bot/internal/job"
)

func TestCheck(t *testing.T) {
	tests := []struct {
		name string
		job  job.Job
		want Reason
	}{
		{"junior remote worldwide", job.Job{Title: "Junior Go Developer", Remote: true}, Keep},
		{"remote, Finland in list", job.Job{Title: "Fullstack Developer", Remote: true, Locations: []string{"Sweden", "Finland"}}, Keep},
		{"mid-level is kept", job.Job{Title: "React Developer", Remote: true, Seniority: []string{"Mid-level"}}, Keep},
		{"senior by field", job.Job{Title: "Go Developer", Remote: true, Seniority: []string{"Senior"}}, TooSenior},
		{"senior by title only", job.Job{Title: "Senior / Fullstack Developer (Go)", Remote: true}, TooSenior},
		{"tech lead in title", job.Job{Title: "Frontend Tech Lead", Remote: true}, TooSenior},
		{"word inside another word is not a match", job.Job{Title: "Leadership Platform Developer", Remote: true}, Keep},

		// Location rule.
		{"office job in Finland", job.Job{Title: "Junior Developer", Locations: []string{"Finland"}}, Keep},
		{"office job abroad", job.Job{Title: "Junior Developer", Locations: []string{"Germany"}}, NotAllowed},
		{"office job, location unknown", job.Job{Title: "Junior Developer"}, NotAllowed},
		{"remote but US only", job.Job{Title: "Python Developer", Remote: true, Locations: []string{"United States"}}, NotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Check(tt.job); got != tt.want {
				t.Errorf("Check(%q) = %q, want %q", tt.job.Title, got, tt.want)
			}
		})
	}
}
