package providers

import (
	"context"
	"fmt"
	"jobhunter/internal/browser"
	"jobhunter/internal/config"
	"jobhunter/internal/models"
	"net/url"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
)

type Upwork struct {
	Cfg *config.Config
}

func (u *Upwork) Name() string {
	return "Upwork"
}

func (u *Upwork) Fetch(ctx context.Context) ([]models.Job, error) {
	// Build Upwork Search Query
	query := strings.Join(u.Cfg.Keywords, " OR ")
	targetURL := fmt.Sprintf("https://www.upwork.com/nx/search/jobs/?q=%s&sort=recency", url.QueryEscape(query))

	var nodes []*cdp.Node
	var jobs []models.Job

	scrapeAction := func(ctx context.Context) error {
		// Upwork usually uses 'article' tags for job cards or specific section classes
		// Using a broad selector to be safe against class name changes
		if err := chromedp.Nodes(`article.job-tile`, &nodes, chromedp.ByQueryAll).Do(ctx); err != nil {
			return err
		}

		for _, node := range nodes {
			var title, link string

			// Extract Title
			// Upwork titles are usually in h2 or h3
			if err := chromedp.Text(`h2`, &title, chromedp.ByQuery, chromedp.FromNode(node)).Do(ctx); err != nil {
				continue
			}

			// Extract Link
			// Usually inside the h2 > a
			if err := chromedp.AttributeValue(`h2 a`, "href", &link, nil, chromedp.ByQuery, chromedp.FromNode(node)).Do(ctx); err != nil {
				// Try finding link directly on article if h2 fails
				continue
			}

			// Fix relative link
			if !strings.HasPrefix(link, "http") {
				link = "https://www.upwork.com" + link
			}

			jobs = append(jobs, models.Job{
				Title:       strings.TrimSpace(title),
				Company:     "Upwork Client",
				URL:         link,
				PublishedAt: time.Now(),
				Source:      u.Name(),
			})
		}
		return nil
	}

	// Wait for the job tile list to appear
	// We increase timeout tolerance for Upwork as it's heavy
	err := browser.FetchData(ctx, targetURL, "div[data-test='job-tile-list']", scrapeAction)
	if err != nil {
		return nil, err
	}

	return jobs, nil
}
