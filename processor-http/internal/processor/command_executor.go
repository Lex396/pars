package processor

import (
	"context"
	"parser/shared/logger"
	"parser/shared/models"
	"parser/shared/storage"
)

// ExecuteCommands выполняет цепочку команд
func (p *Processor) ExecuteCommands(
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
	logger.Info("ExecuteCommands: выполнение команд")

	for _, cmd := range commands {
		select {
		case <-ctx.Done():
			logger.Warn("ExecuteCommands: контекст отменен")
			return
		default:
			logger.Info("ExecuteCommands: выполняется команда " + cmd.Name)

			commandExecutor, err := p.GetCommandExecutor(cmd.OrderIndex, patternID, currentDepth, cmd.Name, cmd.ForTableName)
			if err != nil {
				logger.ErrorMsg("ExecuteCommands: неизвестная команда "+cmd.Name, err)
				errorChan <- err
				continue
			}

			commandExecutor.Execute(ctx, updatesChan, errorChan, resultChan, cmdData, indexMap)
			logger.Info("ExecuteCommands: команда " + cmd.Name + " выполнена")

			if len(cmdData.Data) == 0 || cmdData.Data == nil {
				logger.Info("ExecuteCommands: данные уже получены, остановка выполнения команд")
				return
			}
		}
	}

	logger.Info("ExecuteCommands: все команды выполнены, отправка результатов")
}
