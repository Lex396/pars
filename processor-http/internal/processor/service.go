package processor

import (
	"context"
	"fmt"
	"parser/shared/models"
)

type Service struct {
	p *Processor
}

func NewService(p *Processor) *Service { return &Service{p: p} }

func (s *Service) Process(ctx context.Context, task models.ProcessorTask) (models.ProcessorResult, error) {
	depth := task.Depth
	if depth <= 0 {
		depth = 1
	}

	// Fetch HTML
	html, err := s.p.FetchData(ctx, task.URL)
	if err != nil {
		return models.ProcessorResult{}, err
	}

	// Prepare cmdData
	cmdData := &models.CommandData{JobInfo: task.JobInfo}
	cmdData.WorkResult.RawHTML = html
	cmdData.WorkResult.Data = []map[string]interface{}{
		{"html": html},
	}

	// Match pattern
	commands, patternID, requiresHeadless, err := s.p.SelectPattern(cmdData, task.SiteID, depth, 0)
	if err != nil {
		return models.ProcessorResult{}, err
	}
	if requiresHeadless {
		return models.ProcessorResult{}, fmt.Errorf("headless is required for siteID=%d (not implemented in processor-http)", task.SiteID)
	}

	//  Execute commands
	ctx = context.WithValue(ctx, "siteID", task.SiteID)

	resultChan := make(chan models.ProcessResult, 256)
	updateChan := make(chan string, 256)
	errorChan := make(chan error, 16)

	for _, cmd := range commands {
		exec, err := s.p.GetCommandExecutor(cmd.OrderIndex, patternID, depth, cmd.Name, cmd.ForTableName)
		if err != nil {
			return models.ProcessorResult{}, err
		}

		exec.Execute(ctx, updateChan, errorChan, resultChan, cmdData, 0)

		for {
			select {
			case r := <-resultChan:
				applyProcessResult(cmdData, r)
			default:
				goto drainedResults
			}
		}
	drainedResults:

		select {
		case e := <-errorChan:
			return models.ProcessorResult{}, e
		default:
		}
	}

	if !task.DebugWS {
		cmdData.WorkResult.RawHTML = ""
		cmdData.WorkResult.GeneralData = nil
		cmdData.WorkResult.Data = nil
		cmdData.WorkResult.Filtered = nil
		cmdData.WorkResult.DataDuplicate = nil
	}

	return models.ProcessorResult{
		JobInfo:    cmdData.JobInfo,
		WorkResult: cmdData.WorkResult,
		NextURLs:   cmdData.NewRequests,
	}, nil
}

// applyProcessResult применяет единичный результат выполнения команды к cmdData.WorkResult
func applyProcessResult(cmdData *models.CommandData, r models.ProcessResult) {
	ensure := func(idx int) {
		if idx >= len(cmdData.WorkResult.Data) {
			newData := make([]map[string]interface{}, idx+1)
			copy(newData, cmdData.WorkResult.Data)
			cmdData.WorkResult.Data = newData
		}
		if cmdData.WorkResult.Data[idx] == nil {
			cmdData.WorkResult.Data[idx] = make(map[string]interface{})
		}
	}

	switch r.Type {
	case models.HTMLResult:
		ensure(r.Index)
		cmdData.WorkResult.Data[r.Index][r.Trigger] = r.HTML

	case models.DataResult:
		ensure(r.Index)
		for k, v := range r.Data {
			cmdData.WorkResult.Data[r.Index][k] = v
		}
	}

	if r.Ack != nil {
		select {
		case r.Ack <- struct{}{}:
		default:
		}
	}
}
