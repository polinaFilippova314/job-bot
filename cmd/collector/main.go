package main

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/polinaFilippova314/job-bot/internal/config"
	"github.com/polinaFilippova314/job-bot/internal/filter"
	"github.com/polinaFilippova314/job-bot/internal/job"
	"github.com/polinaFilippova314/job-bot/internal/sources/himalayas"
	"github.com/polinaFilippova314/job-bot/internal/storage"
	"github.com/polinaFilippova314/job-bot/internal/telegram"
)

var searchQueries = []string{"fullstack", "frontend", "react", "golang", "python", "junior developer"}

func main() {
	if err := config.LoadDotEnv(".env"); err != nil {
		log.Fatalf("%v", err)
	}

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

	sendToTelegram(store, unsent)
}

// sendToTelegram sends up to MAX_PER_RUN unsent jobs (newest first) and marks each one as sent.
// Without TELEGRAM_BOT_TOKEN / TELEGRAM_CHAT_ID it only prints what it would send.
func sendToTelegram(store *storage.Store, unsent []job.Job) {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")

	maxPerRun := 10
	if v := os.Getenv("MAX_PER_RUN"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			log.Fatalf("MAX_PER_RUN must be a non-negative number, got %q", v)
		}
		maxPerRun = n
	}
	if len(unsent) > maxPerRun {
		unsent = unsent[:maxPerRun]
	}

	if token == "" || chatID == "" {
		log.Printf("telegram not configured: dry run, %d messages would be sent", len(unsent))
		for _, j := range unsent {
			log.Printf("  would send: %s — %s", j.Title, j.Company)
		}
		return
	}

	tg := telegram.New(token, chatID)
	sent := 0
	for _, j := range unsent {
		if err := tg.Send(telegram.FormatJob(j)); err != nil {
			log.Printf("send %s: %v", j.ID, err)
			break // most likely a config or network problem: stop, try again next run
		}
		if err := store.MarkSent(j.ID); err != nil {
			log.Fatalf("%v", err) // sent but not marked: stop so it is not sent twice
		}
		sent++
		time.Sleep(1 * time.Second) // stay well under Telegram's per-chat limit
	}
	log.Printf("sent to telegram: %d", sent)
}
