package himalayas

import (
	"time"

	"github.com/polinaFilippova314/job-bot/internal/job"
)

const sourceName = "himalayas"

// toJob converts a Himalayas vacancy into the common job.Job model.
func (j Job) toJob() job.Job {
	return job.Job{
		ID:          sourceName + ":" + j.GUID,
		Source:      sourceName,
		Title:       j.Title,
		Company:     j.CompanyName,
		Description: j.Description,
		Seniority:   j.Seniority,
		Locations:   j.LocationRestrictions,
		Remote:      true, // Himalayas lists remote jobs only
		URL:         j.ApplicationLink,
		PublishedAt: time.Unix(j.PubDate, 0),
		SalaryMin:   j.MinSalary,
	}
}
