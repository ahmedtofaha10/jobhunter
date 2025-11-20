package main

import (
	"context"
	"jobhunter/internal/config"
	"jobhunter/internal/engine"
	"jobhunter/internal/models"
	"jobhunter/internal/providers"
	"jobhunter/internal/ui"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/pterm/pterm"
)

func main() {
	// 1. Load Config
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	ui.PrintHeader()

	// Channel to receive jobs from ALL sources
	jobChan := make(chan models.Job)
	var wg sync.WaitGroup

	// --- PART A: RSS PROVIDERS (Fast) ---
	rssSources := []providers.Provider{
		&providers.WeWorkRemotely{},
		&providers.RemoteOK{},
		&providers.Freelancer{Cfg: cfg},
		&providers.HackerNews{Cfg: cfg},
	}

	for _, p := range rssSources {
		wg.Add(1)
		go func(provider providers.Provider) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			pterm.Info.Println("Scanning RSS: " + provider.Name())
			jobs, err := provider.Fetch(ctx)
			if err != nil {
				pterm.Warning.Printf("⚠️ RSS Error (%s): %v\n", provider.Name(), err)
				return
			}

			for _, job := range jobs {
				// Filter RSS jobs because they might be broad
				if providers.Filter(job, cfg) {
					jobChan <- job
				}
			}
		}(p)
	}

	// --- PART B: BROWSER ENGINE (Slow but Powerful) ---
	// Only if keywords exist (Mostaql/Upwork need search terms)
	if len(cfg.Keywords) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()

			pterm.Info.Println("Starting Browser Engine for Mostaql & Upwork...")

			// Initialize Chrome
			scraper, cancel := engine.NewScrapeManager(cfg)
			defer cancel()

			// 1. Scrape Mostaql
			pterm.Info.Println("Browser: Navigating to Mostaql...")
			mJobs, err := scraper.ScrapeMostaql()
			if err != nil {
				pterm.Warning.Printf("⚠️ Mostaql Error: %v\n", err)
			} else {
				for _, j := range mJobs {
					jobChan <- j
				}
			}

			// 2. Scrape Upwork
			// pterm.Info.Println("Browser: Navigating to Upwork...")
			// uJobs, err := scraper.ScrapeUpwork()
			// if err != nil {
			// 	pterm.Warning.Printf("⚠️ Upwork Error: %v\n", err)
			// } else {
			// 	for _, j := range uJobs {
			// 		jobChan <- j
			// 	}
			// }
		}()
	}

	// --- PART C: CLOSER ---
	go func() {
		wg.Wait()
		close(jobChan)
		pterm.Success.Println("All scanners finished!")
	}()

	// --- PART D: UI LOOP ---
	// We start a spinner just to look cool while waiting for first result
	spinner, _ := pterm.DefaultSpinner.Start("Waiting for incoming jobs...")

	totalFound := 0
	firstJob := true

	for job := range jobChan {
		if firstJob {
			spinner.Stop()
			firstJob = false
		}

		totalFound++

		// Double check filter (Browser scraper already filtered by search, but safe to re-check)
		if !isBlocked(job, cfg) {
			ui.PrintJob(job)
			time.Sleep(50 * time.Millisecond) // Nice visual pop-in effect
		}
	}

	if firstJob {
		spinner.Stop() // Stop if no jobs found at all
	}
	ui.PrintSummary(totalFound)
}

func isBlocked(job models.Job, cfg *config.Config) bool {
	titleLower := strings.ToLower(job.Title)
	for _, blocked := range cfg.Blocklist {
		if strings.Contains(titleLower, strings.ToLower(blocked)) {
			return true
		}
	}
	return false
}
