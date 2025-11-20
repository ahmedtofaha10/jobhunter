package providers

import (
	"context"
	"jobhunter/internal/config"
	"jobhunter/internal/models"
	"strings"
)

type Provider interface {
	Name() string
	Fetch(ctx context.Context) ([]models.Job, error)
}

// Filter helps us check if a job matches keywords/blocklist
func Filter(job models.Job, cfg *config.Config) bool {
	titleLower := strings.ToLower(job.Title)

	// 1. Check Blocklist
	for _, blocked := range cfg.Blocklist {
		if strings.Contains(titleLower, strings.ToLower(blocked)) {
			return false
		}
	}

	// 2. If searching via keyword is strict (optional logic),
	// currently we assume RSS feeds are already filtered or we accept all
	// but let's double check keywords to be safe
	matched := false
	for _, keyword := range cfg.Keywords {
		if strings.Contains(titleLower, strings.ToLower(keyword)) {
			matched = true
			break
		}
	}

	return matched
}
