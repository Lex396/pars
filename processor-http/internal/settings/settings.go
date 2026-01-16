package settings

import (
	"fmt"
	"parser/shared/logger"
	"parser/shared/storage"
	"sync"
)

type SettingsProvider struct {
	db    storage.CommandParamsStorage
	cache *Cache
	mu    sync.RWMutex
}

func NewSettingsProvider(db storage.CommandParamsStorage) *SettingsProvider {
	return &SettingsProvider{
		db:    db,
		cache: NewCache(),
	}
}

func (s *SettingsProvider) GetPatternID(siteID, depth int) (int, bool) {
	return s.cache.GetPatternID(siteID)
}

func (s *SettingsProvider) SetPatternID(siteID, patternID int) {
	s.cache.SetPatternID(siteID, patternID)
}

// GetSettings получает настройки для паттерна.
func (s *SettingsProvider) GetSettings(siteID int) (SettingsData, error) {
	if cached, found := s.cache.GetSettings(siteID); found {
		return cached, nil
	}

	settings, err := s.LoadSettings(siteID)
	if err != nil {
		return SettingsData{}, err
	}

	s.cache.SetSettings(siteID, settings)
	return settings, nil
}

func (s *SettingsProvider) GetSiteRequest(siteID int) ([]storage.SiteRequest, error) {
	logger.Debug(fmt.Sprintf("SettingsProvider: %+v", s.cache))

	settings, found := s.cache.GetSettings(siteID)
	if !found {
		var err error
		settings, err = s.LoadSettings(siteID)
		if err != nil {
			return nil, fmt.Errorf("ошибка загрузки настроек для сайта %d: %v", siteID, err)
		}

		s.cache.SetSettings(siteID, settings)
	}

	return settings.Requests, nil
}

func (s *SettingsProvider) GetRequestPeriod(siteID int) (storage.RequestPeriod, error) {
	settings, found := s.cache.GetSettings(siteID)
	if !found {
		var err error
		settings, err = s.LoadSettings(siteID)
		if err != nil {
			return storage.RequestPeriod{}, err
		}
		s.cache.SetSettings(siteID, settings)
	}

	return settings.Period, nil
}

// Получение параметров команды
func (s *SettingsProvider) GetCommandParams(orderIndex, patternID, currentDepth int, name, tableCommand string) (CommandParams, error) {
	settings, found := s.cache.GetCommandParams(patternID, currentDepth, orderIndex, name)
	if !found {
		var err error
		settings, err = s.LoadCommandParams(orderIndex, patternID, currentDepth, name, tableCommand)
		if err != nil {
			return nil, err
		}
		s.cache.SetCommandParams(patternID, currentDepth, orderIndex, name, settings)
	}
	return settings, nil
}

func (s *SettingsProvider) ClearCache(key string) {
	s.cache.Clear(key)
}
