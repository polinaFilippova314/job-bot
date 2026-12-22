package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/polinaFilippova314/job-bot/internal/filter"
	"github.com/polinaFilippova314/job-bot/internal/job"
	"github.com/polinaFilippova314/job-bot/internal/sources/himalayas"
	"github.com/polinaFilippova314/job-bot/internal/storage"
)

var searchQueries = []string{"fullstack", "frontend", "react", "golang", "python", "junior developer"}

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data/jobs.db"
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}

	store, err := storage.Open(dbPath)
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer store.Close()

	// Collect from all queries, removing duplicates between queries.
	seen := make(map[string]job.Job)
	fetched := 0
	for _, query := range searchQueries {
		jobs, err := himalayas.Fetch(query)
		if err != nil {
			log.Printf("%v", err)
			continue
		}
		fetched += len(jobs)
		for _, j := range jobs {
			seen[j.ID] = j
		}
	}

	// Keep only vacancies that fit: not too senior and open to Finland.
	kept := make([]job.Job, 0, len(seen))
	rejected := make(map[filter.Reason]int)
	for _, j := range seen {
		if reason := filter.Check(j); reason != filter.Keep {
			rejected[reason]++
			continue
		}
		kept = append(kept, j)
	}

	newCount, err := store.SaveNew(kept)
	if err != nil {
		log.Fatalf("save jobs: %v", err)
	}

	unsent, err := store.Unsent()
	if err != nil {
		log.Fatalf("load unsent: %v", err)
	}

	log.Printf("fetched: %d, unique: %d, kept: %d, rejected: %v, new: %d, waiting to be sent: %d",
		fetched, len(seen), len(kept), rejected, newCount, len(unsent))
}
