package processor

import (
	"context"
	"fmt"
	"parser/shared/logger"
	"parser/shared/models"
	"time"
)

func (p *Processor) CollectResults(
	ctx context.Context,
	resultChan <-chan models.ProcessResult,
	updatesChan <-chan string,
	errorChan <-chan error,
	cmdData *models.CommandData,
) {
	defer p.logCompletion()
	p.initDataStructures(cmdData)

	for {
		select {
		case <-ctx.Done():
			logger.Warn("CollectResults: отмена по контексту")
			return

		case result, ok := <-resultChan:
			if !ok {
				return
			}
			p.processResult(result, cmdData)

		case update, ok := <-updatesChan:
			if !ok {
				return
			}
			logger.Info(fmt.Sprintf("CollectResults: обновление %v", update))

		case err, ok := <-errorChan:
			if !ok {
				return
			}
			logger.ErrorMsg("CollectResults: ошибка обработки", err)
		}
	}
}

func (p *Processor) initDataStructures(cmdData *models.CommandData) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if cmdData.WorkResult.Data == nil {
		cmdData.WorkResult.Data = make([]map[string]interface{}, 0)
	}
	if cmdData.WorkResult.DataDuplicate == nil {
		cmdData.WorkResult.DataDuplicate = make(map[string]interface{})
	}
}

func (p *Processor) processResult(result models.ProcessResult, cmdData *models.CommandData) {
	p.mu.Lock()
	defer p.mu.Unlock()

	switch result.Type {
	case models.HTMLResult:
		p.handleHTMLResult(result, cmdData)
	case models.DataResult:
		p.handleDataResult(result, cmdData)
	case models.DataDuplicateResult:
		p.handleDuplicateResult(result, cmdData)
	default:
		logger.Warn(fmt.Sprint("CollectResults: ", "неизвестный тип результата - ", result.Type))
	}

	p.sendAckIfNeeded(result.Ack)
}

func (p *Processor) handleHTMLResult(result models.ProcessResult, cmdData *models.CommandData) {
	p.ensureDataCapacity(result.Index, cmdData)

	if cmdData.WorkResult.Data[result.Index] == nil {
		cmdData.WorkResult.Data[result.Index] = make(map[string]interface{})
	}

	cmdData.WorkResult.Data[result.Index][result.Trigger] = result.HTML
}

func (p *Processor) handleDataResult(result models.ProcessResult, cmdData *models.CommandData) {
	p.ensureDataCapacity(result.Index, cmdData)

	if cmdData.WorkResult.Data[result.Index] == nil {
		cmdData.WorkResult.Data[result.Index] = make(map[string]interface{})
	}

	for k, v := range result.Data {
		cmdData.WorkResult.Data[result.Index][k] = v
	}
}

func (p *Processor) handleDuplicateResult(result models.ProcessResult, cmdData *models.CommandData) {
	for key, val := range result.Data {
		switch key {
		case "RawDuplicates", "ProcessedDuplicates":
			p.processDetailDuplicates(cmdData, key, val)
		case "GlobalDuplicates":
			p.processGlobalDuplicates(cmdData, key, val)
		}
	}
}

func (p *Processor) ensureDataCapacity(index int, cmdData *models.CommandData) {
	if index >= len(cmdData.WorkResult.Data) {
		newData := make([]map[string]interface{}, index+1)
		copy(newData, cmdData.WorkResult.Data)
		cmdData.WorkResult.Data = newData
	}
}

func (p *Processor) processDetailDuplicates(cmdData *models.CommandData, key string, val interface{}) {
	if _, ok := cmdData.WorkResult.DataDuplicate[key]; !ok {
		cmdData.WorkResult.DataDuplicate[key] = make(map[string][]string)
	}
	dest := cmdData.WorkResult.DataDuplicate[key].(map[string][]string)
	for detailName, list := range val.(map[string][]string) {
		dest[detailName] = list
	}
}

func (p *Processor) processGlobalDuplicates(cmdData *models.CommandData, key string, val interface{}) {
	if _, ok := cmdData.WorkResult.DataDuplicate[key]; !ok {
		cmdData.WorkResult.DataDuplicate[key] = []string{}
	}
	cmdData.WorkResult.DataDuplicate[key] = val.([]string)
}

func (p *Processor) sendAckIfNeeded(ackChan chan struct{}) {
	if ackChan == nil {
		return
	}

	select {
	case ackChan <- struct{}{}:
	case <-time.After(time.Second):
		logger.Warn("CollectResults: таймаут отправки ACK")
	}
}

func (p *Processor) logCompletion() {
	logger.Info("CollectResults: завершение обработки результатов")
}
