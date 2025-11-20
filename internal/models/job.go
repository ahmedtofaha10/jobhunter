package models

import "time"

type Job struct {
	Title       string
	Company     string
	URL         string
	PublishedAt time.Time
	Source      string
	Tags        []string
}