package settings

import (
	"parser/shared/storage"
)

type SettingsData struct {
	Site      storage.Site
	Patterns  []storage.Pattern
	Commands  []storage.CommandData
	Requests  []storage.SiteRequest
	Period    storage.RequestPeriod
	PatternID int
}

type CommandParams interface{}

// settings_command_marker_extract
type MarkerExtractParams struct {
	PatternID  int64
	OrderIndex int64
	Trigger    string
	Start      string
	Ending     string
	Depth      int64
}

// settings_command_parsing_rules
type ParsingRulesParams struct {
	PatternID  int64
	OrderIndex int64
	Trigger    string
	Depth      int64
	JSONB      []byte
}

// settings_command_filtering_options
type FilteringOptionsParams struct {
	PatternID  int64
	OrderIndex int64
	Trigger    string
	Value      string
	Depth      int64

	IsOriginal  bool `json:"isOriginal"`
	IsDuplicate bool `json:"isDuplicate"`
}

// settings_command_generate_requests
type GenerateRequestsParams struct {
	PatternID      int64
	OrderIndex     int64
	Quantity       int64
	LinkOrder      string
	LinkStruct     string
	TriggerValue   string
	TriggerUrl     string
	Depth          int64
	TriggerBrowser string
}

// settings_command_return_value
type ReturnValue struct {
	PatternID  int64
	OrderIndex int64
	Value      string
	Depth      int64
}

type ParsingRule struct {
	Type       string            `json:"Type"`
	Container  string            `json:"Container,omitempty"`
	Items      []string          `json:"Items,omitempty"`
	Selector   string            `json:"Selector,omitempty"`
	Fields     map[string]string `json:"Fields"`
	Attributes map[string]string `json:"Attributes,omitempty"`
}
