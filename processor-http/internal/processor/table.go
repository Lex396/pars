package processor

import (
	"fmt"
	"parser/shared/logger"
	"strings"
	"unicode"
)

// DataProcessing обрабатывает входные строки, извлекает информацию, формирует таблицу
func (p *Processor) DataProcessing(lines []string) map[string]interface{} {
	logger.Info("Начата обработка данных")

	processedData := []map[string]string{}
	sortedData := make(map[string][]string)

	for _, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			logger.Warn("Пропущена строка: недостаточно данных")
			continue
		}

		model := strings.TrimSpace(parts[0])
		modification := strings.TrimSpace(parts[1])
		modif := p.extractModif(modification)
		body := p.extractBody(model)
		source := body + modif

		engineCode, err := p.DbCodeGetter.GetEngineCode(source)
		if err != nil {
			logger.WarnF("Ошибка поиска engine_code",
				logger.FieldF("err", err),
			)
			engineCode = "N/A"
		}

		processedData = append(processedData, map[string]string{
			"Модель":        model,
			"Модификация":   modification,
			"Модиф":         modif,
			"Кузов":         body,
			"Источник":      source,
			"Код двигателя": engineCode,
		})

		validEngineCodes := p.filterEngineCodes(engineCode, modification)

		for _, validCode := range validEngineCodes {
			sortedData[validCode] = p.appendUnique(sortedData[validCode], body)
		}
	}

	sortedList := p.formatSortedData(sortedData)

	logger.Info(fmt.Sprintf("Обработка завершена: %d записей", len(processedData)))

	return map[string]interface{}{
		"sorted":    sortedList,
		"processed": processedData,
	}
}

// appendUnique добавляет элемент в слайс, если его там еще нет.
func (p *Processor) appendUnique(slice []string, item string) []string {
	for _, v := range slice {
		if v == item {
			return slice
		}
	}
	return append(slice, item)
}

// formatSortedData форматирует отсортированные данные в список карт.
func (p *Processor) formatSortedData(data map[string][]string) []map[string]string {
	var sortedList []map[string]string
	for engineCode, bodies := range data {
		sortedList = append(sortedList, map[string]string{
			"Код двигателя": engineCode,
			"Кузова":        strings.Join(bodies, " "),
		})
	}
	return sortedList
}

// extractModif извлекает модификацию из model.
func (p *Processor) extractModif(modification string) string {
	parts := strings.Fields(modification)
	if len(parts) > 1 && unicode.IsDigit(rune(parts[0][0])) {
		return parts[0]
	}
	if len(parts) > 1 && unicode.IsLetter(rune(parts[0][0])) {
		return parts[1]
	}
	return modification
}

// extractBody извлекает кузов из modification.
func (p *Processor) extractBody(model string) string {
	parts := strings.Fields(model)
	if len(parts) > 1 {
		return parts[1]
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return ""
}

// filterEngineCodes фильтрует engineCode на основе modification
func (p *Processor) filterEngineCodes(engineCode, modification string) []string {
	parts := strings.Fields(modification)
	if len(parts) > 1 {
		lastWord := parts[len(parts)-1]
		if prefix := p.extractPrefix(lastWord); prefix != "" {
			return p.filterByPrefix(engineCode, prefix)
		}
	}
	return strings.Fields(engineCode)
}

// extractPrefix извлекает допустимый префикс серии двигателя
func (p *Processor) extractPrefix(word string) string {
	if len(word) == 3 && unicode.IsLetter(rune(word[0])) && unicode.IsDigit(rune(word[1])) && unicode.IsDigit(rune(word[2])) {
		return word
	}
	if len(word) == 4 && unicode.IsLetter(rune(word[0])) && unicode.IsDigit(rune(word[1])) && unicode.IsDigit(rune(word[2])) && unicode.IsLetter(rune(word[3])) {
		return word[:3]
	}
	return ""
}

// filterByPrefix оставляет только те коды, которые начинаются с заданного префикса
func (p *Processor) filterByPrefix(engineCode, prefix string) []string {
	words := strings.Fields(engineCode)
	var result []string
	for _, word := range words {
		if strings.HasPrefix(word, prefix) {
			result = append(result, word)
		}
	}
	return result
}
