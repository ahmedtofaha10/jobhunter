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

type Mostaql struct {
	Cfg *config.Config
}

func (m *Mostaql) Name() string {
	return "Mostaql"
}

func (m *Mostaql) Fetch(ctx context.Context) ([]models.Job, error) {
	// Join keywords to search effectively inside Mostaql
	// We grab the first few keywords or search broadly
	searchQ := ""
	if len(m.Cfg.Keywords) > 0 {
		searchQ = m.Cfg.Keywords[0] // Mostaql search works best with single broad topic
	}

	targetURL := fmt.Sprintf("https://mostaql.com/projects?keyword=%s&sort=latest", url.QueryEscape(searchQ))

	var nodes []*cdp.Node
	var jobs []models.Job

	// Define the scraping action
	scrapeAction := func(ctx context.Context) error {
		// Select all project rows
		if err := chromedp.Nodes(`tr.project-row`, &nodes, chromedp.ByQueryAll).Do(ctx); err != nil {
			return err
		}

		// Iterate over nodes to extract details
		for _, node := range nodes {
			var title, link, company string

			// Run sub-queries on the node
			// Note: We use run-time evaluation for robustness or specific selectors
			err := chromedp.Run(ctx,
				chromedp.Text(`h2.project-title a`, &title, chromedp.ByQuery, chromedp.FromNode(node)),
				chromedp.AttributeValue(`h2.project-title a`, "href", &link, nil, chromedp.ByQuery, chromedp.FromNode(node)),
				chromedp.Text(`td.project-owner`, &company, chromedp.ByQuery, chromedp.FromNode(node)),
			)
			if err != nil {
				continue // Skip bad rows
			}

			// Clean up strings
			title = strings.TrimSpace(title)
			company = strings.TrimSpace(company)

			jobs = append(jobs, models.Job{
				Title:       title,
				Company:     company,
				URL:         link,       // Mostaql links are relative usually, but scraper often gets full
				PublishedAt: time.Now(), // Real-time scrape implies "now"
				Source:      m.Name(),
			})
		}
		return nil
	}

	// Use our browser helper. Wait for the table to appear.
	err := browser.FetchData(ctx, targetURL, "table.table", scrapeAction)
	if err != nil {
		return nil, err
	}

	return jobs, nil
}
