package processor

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"parser/processor-http/internal/settings"
	"parser/shared/logger"
	"parser/shared/models"
	"strings"
)

// Интерфейс команд
type Commands interface {
	Execute(ctx context.Context, updateChan chan string, errorChan chan error, resultChan chan models.ProcessResult, cmdData *models.CommandData, indexMap int)
}

// Команды с параметрами
type ExtractHtmlItems struct {
	Settings settings.CommandParams
	svc      *Processor
}

type ExtractData struct {
	Settings settings.CommandParams
	svc      *Processor
}

type FilterData struct {
	Settings settings.CommandParams
	svc      *Processor
}

type GenerateNewRequests struct {
	Settings settings.CommandParams
	svc      *Processor
}

type ReturnValue struct {
	Settings settings.CommandParams
	svc      *Processor
}

// Реализация команд
func (c *ExtractHtmlItems) Execute(ctx context.Context, updateChan chan string, errorChan chan error, resultChan chan models.ProcessResult, cmdData *models.CommandData, indexMap int) {
	//updateChan <- fmt.Sprintf("ExtractHtmlItems: %v", c.Settings)
	logger.Info(fmt.Sprintf("ExtractHtmlItems: Тип c.Settings: %T\n", c.Settings))

	var params settings.ParsingRule
	var trigger string

	if settingsData, ok := c.Settings.(settings.ParsingRulesParams); ok {
		trigger = settingsData.Trigger
		err := json.Unmarshal(settingsData.JSONB, &params)
		if err != nil {
			logger.ErrorMsg("ExtractHtmlItems: Ошибка при разборе JSONB:", err)
			return
		}
		logger.DebugF("ExtractHtmlItems: Распарсенные данные",
			logger.FieldF("type", params),
		)
	}

	switch params.Type {
	case "list":
		htmlList(cmdData, params, errorChan, indexMap, trigger, resultChan)
	case "table":
		htmlTable(cmdData, params, errorChan, indexMap, c.svc, trigger)
	default:
		err := fmt.Errorf("ExtractHtmlItems: неизвестный тип парсинга: %s", params.Type)
		logger.ErrorMsg("ExtractHtmlItems: ", err)
		errorChan <- err
	}
}

func (c *ExtractData) Execute(ctx context.Context, updateChan chan string, errorChan chan error, resultChan chan models.ProcessResult, cmdData *models.CommandData, indexMap int) {

	params, ok := c.Settings.(settings.MarkerExtractParams)
	if !ok {
		logger.Warn("ExtractData: invalid settings type")
		return
	}

	if indexMap < 0 || indexMap >= len(cmdData.Data) {
		err := fmt.Errorf("ExtractData: indexMap %d вне диапазона Data (%d)", indexMap, len(cmdData.Data))
		logger.ErrorMsg("ExtractData: invalid index", err)
		errorChan <- err
		return
	}

	raw, exists := cmdData.Data[indexMap]["html"]
	html, ok := raw.(string)
	if !exists || !ok || strings.TrimSpace(html) == "" {
		err := fmt.Errorf("ExtractData: html отсутствует или неверного типа в Data[%d]", indexMap)
		logger.ErrorMsg("ExtractData: missing html", err)
		errorChan <- err
		return
	}

	start := strings.Index(html, params.Start)
	end := strings.LastIndex(html, params.Ending)
	if start == -1 || end == -1 {
		err := fmt.Errorf("ExtractData: не удалось найти JSON данные (start=%d, end=%d)", start, end)
		logger.ErrorMsg("ExtractData: markers not found", err)
		errorChan <- err
		return
	}
	end += len(params.Ending)

	jsonData := html[start:end]

	var rawArray []map[string]interface{}
	if err := json.Unmarshal([]byte(jsonData), &rawArray); err != nil {
		logger.ErrorMsg("ExtractData: JSON unmarshal failed", err)
		errorChan <- err
		return
	}

	cmdData.GeneralData = make([]map[string]interface{}, 0, len(rawArray))
	cmdData.Data = make([]map[string]interface{}, 0, len(rawArray))

	for _, item := range rawArray {
		filtered := make(map[string]interface{}, 16)

		for _, key := range []string{
			"CatalogName", "CatalogId", "IsOriginal", "BlockText", "ProdUrl",
			"ProductIdEnc", "PartNumber", "Description", "InfoHTML",
		} {
			if val, ok := item[key]; ok {
				filtered[key] = val
			}
		}

		cmdData.GeneralData = append(cmdData.GeneralData, item)
		cmdData.Data = append(cmdData.Data, filtered)
	}

	logger.Info(fmt.Sprintf("ExtractData: успешно извлечено %d записей", len(cmdData.Data)))
}

func (c *FilterData) Execute(ctx context.Context, updateChan chan string, errorChan chan error,
	resultChan chan models.ProcessResult, cmdData *models.CommandData, indexMap int) {

	logger.Info("FilterData: Фильтрация данных")
	logger.Info(fmt.Sprintf("FilterData: До фильтрации: %d элементов", len(cmdData.Data)))

	opts, ok := c.Settings.(settings.FilteringOptionsParams)
	if !ok {
		logger.Warn("FilterData: invalid settings type")
		return
	}

	if len(cmdData.Data) == 0 {
		logger.Warn("FilterData: нет данных для фильтрации")
		return
	}

	triggers := splitCSV(opts.Trigger)
	values := splitCSV(opts.Value)

	filtered := make([]map[string]interface{}, 0, len(cmdData.Data))
	for _, d := range cmdData.Data {

		// парный AND: triggers == values
		if len(triggers) > 1 && len(triggers) == len(values) {
			okAll := true
			for i := 0; i < len(triggers); i++ {
				if !fieldContains(d, triggers[i], values[i]) {
					okAll = false
					break
				}
			}
			if okAll {
				filtered = append(filtered, d)
			}
			continue
		}

		// один TRIGGER, много values => OR
		if len(triggers) == 1 && len(values) > 1 {
			if anyValueMatches(d, triggers[0], values) {
				filtered = append(filtered, d)
			}
			continue
		}

		// гибкий OR: любой trigger содержит любое value
		if len(triggers) == 0 {
			// если trigger пустой — ничего не фильтруем
			filtered = append(filtered, d)
			continue
		}
		if len(values) == 0 {
			// если value пустой — ничего не фильтруем
			filtered = append(filtered, d)
			continue
		}

		matched := false
		for _, t := range triggers {
			if anyValueMatches(d, t, values) {
				matched = true
				break
			}
		}
		if matched {
			filtered = append(filtered, d)
		}
	}

	cmdData.Data = filtered
	logger.Info(fmt.Sprintf("FilterData: После фильтрации: %d элементов", len(cmdData.Data)))
}

func (c *GenerateNewRequests) Execute(ctx context.Context, updateChan chan string, errorChan chan error, resultChan chan models.ProcessResult, cmdData *models.CommandData, indexMap int) {
	gr, ok := c.Settings.(settings.GenerateRequestsParams)
	if !ok {
		logger.Warn("GenerateNewRequests: invalid settings type")
		return
	}

	triggerValue := gr.TriggerValue
	triggerUrl := gr.TriggerUrl
	depthNext := gr.Depth + 1
	quantity := gr.Quantity

	siteID, ok := ctx.Value("siteID").(int)
	if !ok {
		logger.Warn("GenerateNewRequests: siteID missing in context")
		return
	}

	count := 0
	for _, d := range cmdData.Data {
		if quantity > 0 && count >= int(quantity) {
			break
		}

		triggerValues, err := extractTriggerValue(d, triggerValue)
		if err != nil {
			continue
		}

		for _, trigVal := range triggerValues {
			url := buildURL(c.svc.Cfg, depthNext, siteID, trigVal, gr.LinkOrder, gr.LinkStruct, triggerUrl)
			if url == "" {
				continue
			}
			cmdData.NewRequests = append(cmdData.NewRequests, url)
		}

		count++
	}

	updateChan <- fmt.Sprintf("GenerateNewRequests: generated=%d", len(cmdData.NewRequests))
}

func (c *ReturnValue) Execute(ctx context.Context, updateChan chan string, errorChan chan error, resultChan chan models.ProcessResult, cmdData *models.CommandData, indexMap int) {
	rv, ok := c.Settings.(settings.ReturnValue)
	if !ok {
		err := fmt.Errorf("ReturnValue: неверный тип параметра: %T", c.Settings)
		logger.ErrorMsg("ReturnValue.Execute: ", err)
		errorChan <- err
		return
	}

	if len(cmdData.Data) == 0 {
		cmdData.Data = append(cmdData.Data, map[string]interface{}{})
	}

	cmdData.Data[indexMap]["not_found"] = rv.Value
}

// Фабрика команд
var commandRegistry = map[string]func(params settings.CommandParams, svc *Processor) Commands{
	"ExtractHtmlItems": func(params settings.CommandParams, svc *Processor) Commands {
		return &ExtractHtmlItems{Settings: params, svc: svc}
	},
	"ExtractData": func(params settings.CommandParams, svc *Processor) Commands {
		return &ExtractData{Settings: params, svc: svc}
	},
	"FilterData": func(params settings.CommandParams, svc *Processor) Commands {
		return &FilterData{Settings: params, svc: svc}
	},
	"GenerateNewRequests": func(params settings.CommandParams, svc *Processor) Commands {
		return &GenerateNewRequests{Settings: params, svc: svc}
	},
	"ReturnValue": func(params settings.CommandParams, svc *Processor) Commands {
		return &ReturnValue{Settings: params, svc: svc}
	},
}

// Создание команды
func (p *Processor) GetCommandExecutor(orderIndex, patternID, currentDepth int, name string, tableCommand string) (Commands, error) {
	settingsData, err := p.Cfg.GetCommandParams(orderIndex, patternID, currentDepth, name, tableCommand)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить параметры: %v", err)
	}

	if factory, exists := commandRegistry[name]; exists {
		return factory(settingsData, p), nil
	}
	return nil, fmt.Errorf("команда %s не найдена", name)
}

// htmlList извлекает данные из html
func htmlList(cmdData *models.CommandData, rule settings.ParsingRule, errs chan<- error, indexMap int, trigger string, resultChan chan models.ProcessResult) {
	if len(cmdData.WorkResult.Data) <= indexMap {
		errs <- fmt.Errorf("htmlList: indexMap %d вне диапазона Data", indexMap)
		return
	}

	htmlStr, ok := cmdData.WorkResult.Data[indexMap]["html"].(string)
	if !ok || htmlStr == "" {
		err := fmt.Errorf("html по индексу %d отсутствует", indexMap)
		logger.ErrorMsg("htmlList: ", err)
		errs <- err
		return
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		err = fmt.Errorf("ошибка при создании документа: %w", err)
		logger.ErrorMsg("htmlList: ", err)
		errs <- err
		return
	}

	var selection *goquery.Selection
	if rule.Selector != "" {
		selection = doc.Find(rule.Selector)
		if selection.Length() == 0 {
			err = fmt.Errorf("htmlList: селектор %s не найден", rule.Selector)
			logger.ErrorMsg("htmlList: ", err)
			errs <- err
			return
		}

		if attr, ok := rule.Attributes["selector"]; ok {
			attrValue := selection.AttrOr(attr, "")
			if attrValue == "" {
				err = fmt.Errorf("атрибут %s не найден в selector %s", attr, rule.Selector)
				logger.ErrorMsg("htmlList: ", err)
				errs <- err
				return
			}

			if cmdData.WorkResult.Data[indexMap] == nil {
				cmdData.WorkResult.Data[indexMap] = make(map[string]interface{})
			}
			cmdData.WorkResult.Data[indexMap]["Selector"] = attrValue
			logger.DebugF(fmt.Sprintf("htmlList: поле Selector обновлено в Data[%d]", indexMap))
		}
	} else {
		selection = doc.Selection
	}

	if rule.Container != "" {
		selection = doc.Find(rule.Container)
		if selection.Length() == 0 {
			err = fmt.Errorf("контейнер %s не найден", rule.Container)
			logger.ErrorMsg("htmlList: ", err)
			errs <- err
			return
		}
	}

	var container []map[string]string

	for _, itemSelector := range rule.Items {
		selection.Find(itemSelector).Each(func(i int, s *goquery.Selection) {
			newEntry := make(map[string]string)

			for field, selector := range rule.Fields {
				var value string

				if selector == itemSelector {
					value = s.Text()
				} else {
					value = s.Find(selector).Text()
				}

				if attr, ok := rule.Attributes[field]; ok {
					value = s.Find(selector).AttrOr(attr, "")
				}

				newEntry[field] = strings.TrimSpace(value)
				logger.DebugF(fmt.Sprintf("htmlList: установлено поле %s = %s", field, value))
			}

			container = append(container, newEntry)
		})
	}

	if cmdData.WorkResult.Data[indexMap] == nil {
		cmdData.WorkResult.Data[indexMap] = make(map[string]interface{})
	}
	cmdData.WorkResult.Data[indexMap]["container"] = container

	if trigger == "catalog" {
		containerData, ok := cmdData.WorkResult.Data[indexMap]["container"].([]map[string]string)
		if !ok {
			errs <- fmt.Errorf("не удалось привести container к нужному типу")
			return
		}

		for i, entry := range containerData {
			newIndex := i
			data := make(map[string]interface{})
			for k, v := range entry {
				data[k] = v
			}
			resultChan <- models.ProcessResult{
				Type:  models.ResultTypeData,
				Index: newIndex,
				Data:  data,
			}
		}

	}
}

// htmlTable извлекает табличные данные о применимости.
func htmlTable(cmdData *models.CommandData, rule settings.ParsingRule, errs chan<- error, indexMap int, svc *Processor, trigger string) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(cmdData.WorkResult.Data[indexMap]["html"].(string)))
	if err != nil {
		err = fmt.Errorf("ошибка при создании документа: %w", err)
		logger.ErrorMsg("htmlTable: ", err)
		errs <- err
		return
	}

	var tableData strings.Builder
	doc.Find(rule.Selector).Find("tr").Each(func(i int, s *goquery.Selection) {
		if i == 0 {
			return
		}
		var rowData []string
		s.Find("td").Each(func(j int, td *goquery.Selection) {
			rowData = append(rowData, strings.TrimSpace(td.Text()))
		})
		tableData.WriteString(strings.Join(rowData, "\t") + "\n")
	})

	if cmdData.WorkResult.DataCode == nil {
		cmdData.WorkResult.DataCode = make(map[string]interface{})
	}

	tableString := tableData.String()

	if trigger == "tableCatalog" {
		tableMap, ok := cmdData.DataCode["TableString"].(map[int]string)
		if !ok {
			tableMap = make(map[int]string)
			cmdData.DataCode["TableString"] = tableMap
		}

		tableMap[indexMap] = tableString
		return
	}

	cmdData.WorkResult.DataCode["TableString"] = tableString
	logger.DebugF("htmlTable: данные таблицы успешно извлечены и записаны в структуру")

	if strings.TrimSpace(tableString) == "" {
		logger.Warn("htmlTable: таблица пуста — пропускаем DataProcessing")
		return
	}

	blockTextRaw, ok := cmdData.WorkResult.Data[indexMap]["BlockText"]
	if !ok || blockTextRaw == nil {
		return
	}

	if strings.Contains(cmdData.WorkResult.Data[indexMap]["BlockText"].(string), "Запрошенный артикул") {
		logger.DebugF("htmlTable: передача данных в DataProcessing")
		result := svc.DataProcessing(strings.Split(tableString, "\n"))
		cmdData.WorkResult.DataCode["ProcessedData"] = result["processed"]
		cmdData.WorkResult.DataCode["SortedData"] = result["sorted"]
	}
}

// buildURL составляет url
func buildURL(provider *settings.SettingsProvider, depth int64, siteID int, triggerValue, linkOrder, linkStruct, triggerUrl string) string {
	var url string
	request, err := provider.GetSiteRequest(siteID)

	if err != nil {
		logger.ErrorMsg("buildURL: ошибка получения site request", err)
		return ""
	}

	var urlBase string
	for _, r := range request {
		if r.Name == triggerUrl {
			urlBase = r.Value
			break
		}
	}

	if urlBase == "" {
		logger.Warn("buildURL: base_url не найден")
		return ""
	}

	if linkOrder == "" && linkStruct == "" {
		url = urlBase + triggerValue
		return url
	}

	if linkOrder != "" {
		orderParts := strings.Split(linkOrder, "/")
		for i, part := range orderParts {
			if part == "{trigger}" {
				orderParts[i] = triggerValue
			}
		}
		url = strings.Join(append([]string{urlBase}, orderParts...), "/")
	} else {
		url = urlBase
	}

	// GET-параметры
	if linkStruct != "" {
		url += "?" + linkStruct
	}

	return url
}

func extractTriggerValue(data map[string]interface{}, key string) ([]string, error) {

	if val, ok := data[key]; ok {
		if str, ok := val.(string); ok {
			return []string{str}, nil
		}
	}

	for _, v := range data {
		switch typed := v.(type) {
		case []map[string]string:
			var result []string
			for _, item := range typed {
				if link, ok := item[key]; ok {
					result = append(result, link)
				}
			}
			if len(result) > 0 {
				return result, nil
			}
		case []interface{}:
			var result []string
			for _, item := range typed {
				if m, ok := item.(map[string]interface{}); ok {
					if linkRaw, ok := m[key]; ok {
						if link, ok := linkRaw.(string); ok {
							result = append(result, link)
						}
					}
				}
			}
			if len(result) > 0 {
				return result, nil
			}
		}
	}

	return nil, fmt.Errorf("ключ %s не найден", key)
}

func splitCSV(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// вспомогательные методы для FilterData
func fieldContains(d map[string]interface{}, field, substr string) bool {
	v, exists := d[field]
	if !exists {
		return false
	}
	sv, ok := v.(string)
	if !ok {
		return false
	}
	return strings.Contains(sv, substr)
}

func anyValueMatches(d map[string]interface{}, field string, values []string) bool {
	v, exists := d[field]
	if !exists {
		return false
	}
	sv, ok := v.(string)
	if !ok {
		return false
	}
	for _, val := range values {
		if val != "" && strings.Contains(sv, val) {
			return true
		}
	}
	return false
}
