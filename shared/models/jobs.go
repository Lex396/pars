package models

type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
)

type JobInfo struct {
	TaskID string   `json:"task_id"`
	JobID  string   `json:"job_id"`
	SiteID int      `json:"site_id"`
	URL    string   `json:"url"`
	Number string   `json:"number,omitempty"`
	Brands []string `json:"brands,omitempty"`
	Index  int      `json:"index,omitempty"`
	Depth  int      `json:"depth,omitempty"`

	PatternID int  `json:"pattern_id,omitempty"`
	DebugWS   bool `json:"debug_ws,omitempty"`
}

type WorkResult struct {
	RawHTML       string                   `json:"raw_html,omitempty"`
	GeneralData   []map[string]interface{} `json:"general_data,omitempty"`
	Data          []map[string]interface{} `json:"data,omitempty"`
	DataDuplicate map[string]interface{}   `json:"data_duplicate,omitempty"`
	Filtered      []map[string]interface{} `json:"filtered,omitempty"`
	NewRequests   []string                 `json:"new_requests,omitempty"`
	DataCode      map[string]interface{}   `json:"data_code,omitempty"`
}

type CommandData struct {
	JobInfo
	WorkResult
}

type ResultType string

const (
	ResultTypeHTML          ResultType = "html"
	ResultTypeData          ResultType = "data"
	ResultTypeDataDuplicate ResultType = "data_duplicate"

	HTMLResult          ResultType = ResultTypeHTML
	DataResult          ResultType = ResultTypeData
	DataDuplicateResult ResultType = ResultTypeDataDuplicate
)

type ProcessResult struct {
	Type    ResultType             `json:"type"`
	HTML    string                 `json:"html,omitempty"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Index   int                    `json:"index"`
	Trigger string                 `json:"trigger,omitempty"`

	Ack chan struct{} `json:"-"`
}
