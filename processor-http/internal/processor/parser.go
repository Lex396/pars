package processor

import (
	"context"
	"fmt"
	"parser/shared/logger"
	"parser/shared/models"
	"time"
)

func (p *Processor) ProcessRequest(
	ctx context.Context,
	url string,
	siteID int,
	resultChan chan models.ProcessResult,
	updatesChan chan string,
	errorChan chan error,
	currentDepth int,
	cmdData *models.CommandData,
	triggerBrowser string,
	indexMap int,
) {
	logger.Info("ProcessRequest: обработка запроса " + url)

	commands, patternID, requiresHeadless, err := p.prepareCommands(cmdData, siteID, currentDepth, indexMap)
	if err != nil {
		p.sendError(errorChan, err)
		return
	}

	if requiresHeadless {
		p.sendError(errorChan, p.processHeadlessIfNeeded(cmdData, url))
		return
	}

	html, err := p.fetchHTML(ctx, url, triggerBrowser)
	if err != nil {
		p.sendError(errorChan, fmt.Errorf("ошибка получения HTML: %w", err))
		return
	}

	if !p.sendHTMLResult(ctx, html, indexMap, resultChan, errorChan) {
		return
	}

	p.executeCommandPipeline(ctx, commands, patternID, resultChan, updatesChan, errorChan, currentDepth, cmdData, indexMap)
}

func (p *Processor) fetchHTML(ctx context.Context, url string, triggerBrowser string) (string, error) {
	switch triggerBrowser {
	case "", "fetch":
		return p.FetchData(ctx, url)
	default:
		return "", fmt.Errorf("неизвестный trigger: %s", triggerBrowser)
	}
}

func (p *Processor) sendError(errorChan chan error, err error) {
	select {
	case errorChan <- err:
	default:
		logger.ErrorMsg("Не удалось отправить ошибку", err)
	}
}

func (p *Processor) sendHTMLResult(
	ctx context.Context,
	html string,
	indexMap int,
	resultChan chan models.ProcessResult,
	errorChan chan error,
) bool {
	ack := make(chan struct{})
	result := models.ProcessResult{
		Type:    models.HTMLResult,
		HTML:    html,
		Index:   indexMap,
		Trigger: "html",
		Ack:     ack,
	}

	select {
	case resultChan <- result:
	case <-ctx.Done():
		return false
	}

	select {
	case <-ack:
		return true
	case <-time.After(5 * time.Second):
		p.sendError(errorChan, fmt.Errorf("timeout ожидания ACK"))
		return false
	case <-ctx.Done():
		return false
	}
}
