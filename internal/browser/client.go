package browser

import (
	"context"
	"log"

	"github.com/chromedp/chromedp"
)

// FetchHTML uses a headless browser to visit a URL and return the rendered HTML
// It waits for a specific selector to ensure the page is loaded.
func FetchData(ctx context.Context, url string, waitSelector string, action func(context.Context) error) error {
	// Configure Chrome to run headless (invisible) but look like a real window
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
		chromedp.WindowSize(1920, 1080),
		// chromedp.Flag("headless", true), // Set to false if you want to see the browser open (debugging)
		// chromedp.Flag("disable-gpu", true),
		// chromedp.Flag("no-sandbox", true),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	// Create context
	ctx, cancel = chromedp.NewContext(allocCtx, chromedp.WithLogf(log.Printf))
	defer cancel()

	// Run the tasks
	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitVisible(waitSelector, chromedp.ByQuery), // Wait for the list to load
		chromedp.ActionFunc(action),                          // Execute the scraping logic
	)

	return err
}
