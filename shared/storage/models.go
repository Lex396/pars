package storage

type Site struct {
	ID       int    `json:"id"`
	SiteName string `json:"site_name"`
	Headless bool   `json:"headless"`
}

type Brand struct {
	ID    int    `json:"id"`
	Brand string `json:"brand"`
}

type RequestPeriod struct {
	SiteNameID int    `json:"site_name_id"`
	From       string `json:"from"`
	To         string `json:"to"`
}

type SiteRequest struct {
	ID         int    `json:"id"`
	SiteNameID int    `json:"site_name_id"`
	Name       string `json:"name"`
	Value      string `json:"value"`
	Depth      string `json:"depth"`
}

type CommandData map[int]interface{}

type Pattern struct {
	ID         int         `json:"id"`
	SiteNameID int         `json:"site_name_id"`
	Name       string      `json:"name"`
	Value      string      `json:"value"`
	Depth      string      `json:"depth"`
	Commands   CommandData `json:"commands,omitempty"`
}

type CommandsPattern struct {
	ID            int `json:"id"`
	PatternNameID int `json:"pattern_id"`
	CommandID     int `json:"command_id"`
	OrderIndex    int `json:"order_index"`
}

type Command struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Label        string `json:"label"`
	ForTableName string `json:"for_table_name"`
	OrderIndex   int    `json:"order_index"`
}
