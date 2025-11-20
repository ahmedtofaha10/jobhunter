package providers

import (
	"net/http"
	"time"

	"github.com/mmcdole/gofeed"
)

func NewParser() *gofeed.Parser {
	fp := gofeed.NewParser()
	fp.Client = &http.Client{
		Timeout:   10 * time.Second,
		Transport: &headerTransport{T: http.DefaultTransport},
	}
	return fp
}

type headerTransport struct {
	T http.RoundTripper
}

func (h *headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	return h.T.RoundTrip(req)
}
