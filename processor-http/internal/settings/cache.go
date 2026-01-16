package settings

import (
	"fmt"
	"strings"
	"sync"
)

type Cache struct {
	settingsData  map[string]SettingsData
	commandParams map[string]CommandParams
	mu            sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		settingsData:  make(map[string]SettingsData),
		commandParams: make(map[string]CommandParams),
	}
}

// Для общих настроек

// Получение ID паттерна из кэша
func (c *Cache) GetPatternID(siteID int) (int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := fmt.Sprintf("patternID:%d", siteID)
	if settings, ok := c.settingsData[key]; ok {
		return settings.PatternID, true
	}
	return 0, false
}

// Сохранение ID паттерна в кэш
func (c *Cache) SetPatternID(siteID, patternID int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := fmt.Sprintf("patternID:%d", siteID)
	settiings := c.settingsData[key]

	settiings.PatternID = patternID
	c.settingsData[key] = settiings
}

func (c *Cache) GetSettings(siteID int) (SettingsData, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	//key := generateCacheKey(siteID)
	key := fmt.Sprintf("site:%d", siteID)
	settings, found := c.settingsData[key]
	return settings, found
}

func (c *Cache) SetSettings(siteID int, settings SettingsData) {
	c.mu.Lock()
	defer c.mu.Unlock()

	//key := generateCacheKey(userID, patternID)
	key := fmt.Sprintf("site:%d", siteID)
	c.settingsData[key] = settings
}

// Для параметров команд
func (c *Cache) GetCommandParams(patternID, iteration, orderIndex int, commandName string) (CommandParams, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	key := fmt.Sprintf("cmd:%d:%s:%d:%d", patternID, commandName, iteration, orderIndex)
	params, found := c.commandParams[key]
	return params, found
}

func (c *Cache) SetCommandParams(patternID, iteration, orderIndex int, commandName string, params CommandParams) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := fmt.Sprintf("cmd:%d:%s:%d:%d", patternID, commandName, iteration, orderIndex)
	c.commandParams[key] = params
}

func generateCacheKey(userID, patternID int) string {
	return fmt.Sprintf("%d-%d", userID, patternID)
}

func (c *Cache) Clear(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for key := range c.settingsData {
		if strings.HasPrefix(key, "patternID:") {
			delete(c.settingsData, key)
		}
	}
}
