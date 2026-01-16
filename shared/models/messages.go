package models

type ProcessorTask struct {
	JobInfo
	RequiresHeadless bool `json:"requires_headless,omitempty"`
}

type ProcessorResult struct {
	JobInfo
	WorkResult
	NextURLs []string `json:"next_urls,omitempty"`
}
