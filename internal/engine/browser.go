package engine

import (
	"context"
	"fmt"
	"jobhunter/internal/config"
	"jobhunter/internal/models"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
)

type ScrapeManager struct {
	ParentCtx context.Context
	Cfg       *config.Config
}

func NewScrapeManager(cfg *config.Config) (*ScrapeManager, context.CancelFunc) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false), // Keep false to debug
		chromedp.Flag("disable-gpu", false),
		chromedp.Flag("start-maximized", true),
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	)

	allocCtx, _ := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(allocCtx, chromedp.WithLogf(log.Printf))

	// Launch browser
	if err := chromedp.Run(ctx, chromedp.Navigate("about:blank")); err != nil {
		log.Fatal(err)
	}

	return &ScrapeManager{ParentCtx: ctx, Cfg: cfg}, cancel
}

// --- MOSTAQL SCRAPER (FIXED BASED ON YOUR HTML) ---
func (sm *ScrapeManager) ScrapeMostaql() ([]models.Job, error) {
	ctx, cancel := chromedp.NewContext(sm.ParentCtx)
	defer cancel()
	// Mostaql can be slow, give it time
	ctx, cancel = context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	searchQ := "برمجة"
	if len(sm.Cfg.Keywords) > 0 {
		searchQ = sm.Cfg.Keywords[0]
	}
	targetURL := fmt.Sprintf("https://mostaql.com/projects?keyword=%s&sort=latest", url.QueryEscape(searchQ))

	var nodes []*cdp.Node
	var jobs []models.Job

	err := chromedp.Run(ctx,
		chromedp.Navigate(targetURL),
		// 1. Wait for the specific row class found in your HTML
		chromedp.WaitVisible(`tr.project-row`, chromedp.ByQuery),
		// 2. Select all rows
		chromedp.Nodes(`tr.project-row`, &nodes, chromedp.ByQueryAll),
	)

	if err != nil {
		return nil, err
	}

	fmt.Printf("Mostaql: Found %d rows. Extracting data...\n", len(nodes))

	for _, node := range nodes {
		var title, link, company string

		// Run selectors on the specific node
		err := chromedp.Run(ctx,
			// Title is inside h2 > a
			chromedp.Text(`h2 a`, &title, chromedp.ByQuery, chromedp.FromNode(node)),

			// Link is href of h2 > a
			chromedp.AttributeValue(`h2 a`, "href", &link, nil, chromedp.ByQuery, chromedp.FromNode(node)),

			// Company/User is inside the meta list in a <bdi> tag
			// Your HTML: <ul class="project__meta ..."> ... <bdi>User Name</bdi>
			chromedp.Text(`.project__meta bdi`, &company, chromedp.ByQuery, chromedp.FromNode(node)),
		)

		if err != nil {
			log.Printf("Error parsing row: %v", err)
			continue
		}

		// Validation
		if title != "" {
			jobs = append(jobs, models.Job{
				Title:       strings.TrimSpace(title),
				Company:     strings.TrimSpace(company),
				URL:         link,
				PublishedAt: time.Now(),
				Source:      "Mostaql",
			})
		}
	}
	return jobs, nil
}

// --- UPWORK SCRAPER (Standard) ---
func (sm *ScrapeManager) ScrapeUpwork() ([]models.Job, error) {
	ctx, cancel := chromedp.NewContext(sm.ParentCtx)
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	query := strings.Join(sm.Cfg.Keywords, " OR ")
	targetURL := fmt.Sprintf("https://www.upwork.com/nx/search/jobs/?q=%s&sort=recency", url.QueryEscape(query))

	var nodes []*cdp.Node
	var jobs []models.Job
	var htmlDump string

	err := chromedp.Run(ctx,
		chromedp.Navigate(targetURL),
		chromedp.WaitVisible(`div[data-test='job-tile-list']`, chromedp.ByQuery),
		chromedp.Nodes(`section, article`, &nodes, chromedp.ByQueryAll),
		chromedp.OuterHTML(`html`, &htmlDump),
	)

	if err != nil {
		return nil, err
	}

	if len(nodes) == 0 {
		os.WriteFile("debug_upwork.html", []byte(htmlDump), 0644)
		return nil, fmt.Errorf("no jobs found (saved debug_upwork.html)")
	}

	for _, node := range nodes {
		var title, link string
		chromedp.Run(ctx,
			chromedp.Text(`h2.job-tile-title, h3.job-tile-title, a.up-n-link`, &title, chromedp.ByQuery, chromedp.FromNode(node)),
			chromedp.AttributeValue(`a[href^='/jobs/']`, "href", &link, nil, chromedp.ByQuery, chromedp.FromNode(node)),
		)

		if title != "" && link != "" {
			if !strings.HasPrefix(link, "http") {
				link = "https://www.upwork.com" + link
			}
			jobs = append(jobs, models.Job{
				Title:       strings.TrimSpace(title),
				Company:     "Upwork Client",
				URL:         link,
				PublishedAt: time.Now(),
				Source:      "Upwork",
			})
		}
	}
	return jobs, nil
}
