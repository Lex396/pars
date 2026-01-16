package settings

import "fmt"

// LoadSettings загружает общие настройки
func (s *SettingsProvider) LoadSettings(siteID int) (SettingsData, error) {
	settings := SettingsData{}

	siteRequests, err := s.db.GetSiteRequestsBySite(siteID)
	if err != nil {
		return settings, err
	}
	settings.Requests = siteRequests

	period, err := s.db.GetRequestPeriod(siteID)
	if err != nil {
		return settings, err
	}
	settings.Period = period

	return settings, nil
}

// LoadCommandParams загружает параметры для команды
func (s *SettingsProvider) LoadCommandParams(orderIndex, patternID, currentDepth int, name, tableCommand string) (CommandParams, error) {
	params, match, err := s.db.GetCommandParams(tableCommand, patternID, orderIndex, currentDepth)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, fmt.Errorf("не найдены параметры команды order_index=%d для pattern_id=%d на глубине %d", orderIndex, patternID, currentDepth)
	}
	return ConvertToCommandParams(params, tableCommand), nil
}

// ConvertToCommandParams конвертирует map[string]interface{} в нужную структуру
func ConvertToCommandParams(params map[string]interface{}, table string) CommandParams {
	switch table {
	case "settings_command_marker_extract":
		return MarkerExtractParams{
			PatternID:  params["pattern_name_id"].(int64),
			OrderIndex: params["order_index_id"].(int64),
			Trigger:    params["trigger"].(string),
			Start:      params["start"].(string),
			Ending:     params["ending"].(string),
			Depth:      params["depth"].(int64),
		}
	case "settings_command_parsing_rules":
		return ParsingRulesParams{
			PatternID:  params["pattern_name_id"].(int64),
			OrderIndex: params["order_index_id"].(int64),
			Trigger:    params["trigger"].(string),
			Depth:      params["depth"].(int64),
			JSONB:      params["jsonb"].([]byte),
		}
	case "settings_command_filtering_options":
		return FilteringOptionsParams{
			PatternID:  params["pattern_name_id"].(int64),
			OrderIndex: params["order_index_id"].(int64),
			Trigger:    params["trigger"].(string),
			Value:      params["value"].(string),
			Depth:      params["depth"].(int64),
		}
	case "settings_command_generate_requests":
		return GenerateRequestsParams{
			PatternID:      params["pattern_name_id"].(int64),
			OrderIndex:     params["order_index_id"].(int64),
			Quantity:       params["quantity"].(int64),
			LinkOrder:      params["link_order"].(string),
			LinkStruct:     params["link_struct"].(string),
			TriggerValue:   params["trigger_value"].(string),
			TriggerUrl:     params["trigger_url"].(string),
			Depth:          params["depth"].(int64),
			TriggerBrowser: params["trigger_browser"].(string),
		}
	case "settings_command_return_value":
		return ReturnValue{
			PatternID:  params["pattern_name_id"].(int64),
			OrderIndex: params["order_index_id"].(int64),
			Value:      params["value"].(string),
			Depth:      params["depth"].(int64),
		}
	default:
		return nil
	}
}
