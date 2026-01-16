package storage

type CodeGetter interface {
	GetEngineCode(source string) (string, error)
}

type SettingsStorage interface {
	GetPatternsBySiteAndDepth(siteID int) ([]Pattern, error)
	GetCommandsByPatternAndDepth(patternID, depth int) ([]Command, error)
	GetSiteHeadlessMode(siteID int) (bool, error)
	GetBrandNames(brandIDs []int) (map[int]string, error)
}

type CommandParamsStorage interface {
	GetCommandParams(table string, patternID, orderIndex, currentDepth int) (map[string]interface{}, bool, error)
	GetCommandPattern(patternID, cmdID int) (*CommandsPattern, error)
	GetCommandsPattern(patternID, cmdID int) ([]CommandsPattern, error)
	GetSiteRequestsBySite(siteID int) ([]SiteRequest, error)
	GetRequestPeriod(siteID int) (RequestPeriod, error)
}
