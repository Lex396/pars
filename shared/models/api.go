package models

type JobRequest struct {
	RequestID string `json:"request_id"`
	SiteIDs   []int  `json:"site_ids"`
	BrandIDs  []int  `json:"brand_ids"`
	Number    string `json:"number"`
	URL       string `json:"url"`
	Link      string `json:"link"`
	DebugWS   bool   `json:"debug_ws,omitempty"`
}

type JobResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
	WSURL  string `json:"ws_url,omitempty"`
}
