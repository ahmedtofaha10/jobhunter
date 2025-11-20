package providers

import (
	"context"
	"fmt"
	"jobhunter/internal/config"
	"jobhunter/internal/models"
	"net/url"
	"strings"

	"github.com/mmcdole/gofeed"
)

// --- 1. We Work Remotely ---
type WeWorkRemotely struct{}

func (w *WeWorkRemotely) Name() string { return "WeWorkRemotely" }
func (w *WeWorkRemotely) Fetch(ctx context.Context) ([]models.Job, error) {
	fp := NewParser()
	feed, err := fp.ParseURLWithContext("https://weworkremotely.com/categories/remote-back-end-programming-jobs.rss", ctx)
	if err != nil {
		return nil, err
	}
	return mapItemsToJobs(feed.Items, w.Name(), "Unknown"), nil
}

// --- 2. RemoteOK ---
type RemoteOK struct{}

func (r *RemoteOK) Name() string { return "RemoteOK" }
func (r *RemoteOK) Fetch(ctx context.Context) ([]models.Job, error) {
	fp := NewParser()
	feed, err := fp.ParseURLWithContext("https://remoteok.com/remote-jobs.rss", ctx)
	if err != nil {
		return nil, err
	}
	return mapItemsToJobs(feed.Items, r.Name(), "RemoteOK"), nil
}

// --- 3. Freelancer.com ---
type Freelancer struct{ Cfg *config.Config }

func (f *Freelancer) Name() string { return "Freelancer.com" }
func (f *Freelancer) Fetch(ctx context.Context) ([]models.Job, error) {
	fp := NewParser()
	query := strings.Join(f.Cfg.Keywords, " ")
	rssURL := fmt.Sprintf("https://www.freelancer.com/rss.xml?q=%s", url.QueryEscape(query))

	feed, err := fp.ParseURLWithContext(rssURL, ctx)
	if err != nil {
		return nil, err
	}
	return mapItemsToJobs(feed.Items, f.Name(), "Freelancer User"), nil
}

// --- 4. HackerNews (Who is hiring) ---
type HackerNews struct{ Cfg *config.Config }

func (h *HackerNews) Name() string { return "HackerNews" }
func (h *HackerNews) Fetch(ctx context.Context) ([]models.Job, error) {
	fp := NewParser()
	query := strings.Join(h.Cfg.Keywords, " OR ")
	rssURL := fmt.Sprintf("https://hnrss.org/whoishiring/jobs?q=%s", url.QueryEscape(query))

	feed, err := fp.ParseURLWithContext(rssURL, ctx)
	if err != nil {
		return nil, err
	}
	return mapItemsToJobs(feed.Items, h.Name(), "YCombinator"), nil
}

// Helper to map gofeed items to our Job model
func mapItemsToJobs(items []*gofeed.Item, source, defaultCompany string) []models.Job {
	var jobs []models.Job
	for _, item := range items {
		jobs = append(jobs, models.Job{
			Title:       item.Title,
			Company:     defaultCompany,
			URL:         item.Link,
			PublishedAt: *item.PublishedParsed,
			Source:      source,
			Tags:        item.Categories,
		})
	}
	return jobs
}
