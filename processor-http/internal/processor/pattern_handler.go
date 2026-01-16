package processor

import (
	"fmt"
	"parser/shared/logger"
	"parser/shared/models"
	"parser/shared/storage"
	"strings"
)

func (p *Processor) prepareCommands(
	cmdData *models.CommandData,
	siteID int,
	currentDepth int,
	indexMap int,
) ([]storage.Command, int, bool, error) {
	commands, patternID, requiresHeadless, err := p.SelectPattern(cmdData, siteID, currentDepth, indexMap)
	if err != nil {
		return nil, 0, false, fmt.Errorf("ошибка выбора паттерна: %w", err)
	}
	return commands, patternID, requiresHeadless, nil
}

// SelectPattern получает список команд для выполнения в зависимости от паттерна и глубины
func (p *Processor) SelectPattern(cmdData *models.CommandData, siteID, currentDepth, indexMap int) ([]storage.Command, int, bool, error) {
	logger.Info(fmt.Sprintf("SelectPattern: поиск паттерна для siteID=%d, depth=%d", siteID, currentDepth))

	// Получаем флаг headless из базы данных
	requiresHeadless, err := p.DbSettings.GetSiteHeadlessMode(siteID)
	if err != nil {
		logger.ErrorMsg("Ошибка при получении режима headless", err)
		return nil, 0, false, fmt.Errorf("ошибка получения headless режима: %w", err)
	}

	// Если требуется headless режим - сразу возвращаем
	if requiresHeadless {
		logger.Info(fmt.Sprintf("Сайт %d требует headless режима", siteID))
		return nil, 0, requiresHeadless, nil
	}

	// если pattern уже известен не матчим, берём команды по глубине
	if cmdData.PatternID != 0 {
		commands, err := p.DbSettings.GetCommandsByPatternAndDepth(cmdData.PatternID, currentDepth)
		if err != nil {
			logger.ErrorMsg("Ошибка при получении команд по PatternID", err)
			return nil, cmdData.PatternID, requiresHeadless, err
		}
		return commands, cmdData.PatternID, requiresHeadless, nil
	}

	// матчим паттерн (только на depth=1)
	patterns, err := p.DbSettings.GetPatternsBySiteAndDepth(siteID)
	if err != nil {
		logger.ErrorMsg("Ошибка при получении паттернов", err)
		return nil, 0, requiresHeadless, err
	}

	if indexMap < 0 || indexMap >= len(cmdData.Data) {
		err := fmt.Errorf("SelectPattern: indexMap %d вне диапазона Data", indexMap)
		logger.ErrorMsg(err.Error(), nil)
		return nil, 0, requiresHeadless, err
	}

	htmlData, ok := cmdData.Data[indexMap]["html"].(string)
	if !ok {
		err := fmt.Errorf("SelectPattern: отсутствует поле 'html' или неверный тип в cmdData.Data[%d]", indexMap)
		logger.ErrorMsg(err.Error(), nil)
		return nil, 0, requiresHeadless, err
	}

	var matchedPatternID int
	matchCount := 0
	for _, pattern := range patterns {
		if strings.Contains(htmlData, pattern.Value) {
			matchedPatternID = pattern.ID
			matchCount++
		}
	}

	if matchCount == 0 {
		err := fmt.Errorf("не найдено подходящих паттернов для siteID=%d, depth=%d", siteID, currentDepth)
		logger.ErrorMsg(err.Error(), nil)
		return nil, 0, requiresHeadless, err
	}
	if matchCount > 1 {
		err := fmt.Errorf("найдено несколько паттернов (%d) для siteID=%d, depth=%d", matchCount, siteID, currentDepth)
		logger.ErrorMsg(err.Error(), nil)
		return nil, 0, requiresHeadless, err
	}

	logger.Info(fmt.Sprintf("Выбран паттерн ID=%d", matchedPatternID))

	cmdData.PatternID = matchedPatternID

	commands, err := p.DbSettings.GetCommandsByPatternAndDepth(matchedPatternID, currentDepth)
	if err != nil {
		logger.ErrorMsg("Ошибка при получении команд", err)
		return nil, 0, requiresHeadless, err
	}

	return commands, matchedPatternID, requiresHeadless, nil
}
