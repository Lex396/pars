package processor

import (
	"context"
	"parser/shared/logger"
	"parser/shared/models"
	"parser/shared/storage"
)

// executeCommandPipeline последовательно выполняет команды паттерна одну за другой
func (p *Processor) executeCommandPipeline(
	ctx context.Context,
	commands []storage.Command,
	patternID int,
	resultChan chan models.ProcessResult,
	updatesChan chan string,
	errorChan chan error,
	currentDepth int,
	cmdData *models.CommandData,
	indexMap int,
) {
	for _, cmd := range commands {
		select {
		case <-ctx.Done():
			logger.Warn("executeCommandPipeline: контекст отменен")
			return
		default:
			p.ExecuteCommands(ctx, []storage.Command{cmd}, patternID, resultChan, updatesChan, errorChan, currentDepth, cmdData, indexMap)
		}
	}
}
