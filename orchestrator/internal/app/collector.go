package app

import (
	"context"
	"strings"

	"parser/shared/logger"
	"parser/shared/models"
	sharedStorage "parser/shared/storage"
)

// HandleProcessorCallback принимает результат от processor
func (s *Service) HandleProcessorCallback(ctx context.Context, res models.ProcessorResult) {
	logger.InfoF("orchestrator: received ProcessorResult",
		logger.FieldF("job_id", res.JobID),
		logger.FieldF("site_id", res.SiteID),
		logger.FieldF("depth", res.Depth),
		logger.FieldF("next_urls", len(res.NextURLs)),
	)

	debug := res.DebugWS
	failed := false

	if res.DataCode != nil {
		if _, ok := res.DataCode["error"]; ok {
			failed = true
			_ = s.cache.SetStatus(ctx, res.JobID, models.JobStatusFailed)

			s.pushWS(res.JobID, map[string]any{
				"type":    "error",
				"site_id": res.SiteID,
				"depth":   res.Depth,
				"data":    res.DataCode,
			})
		}
	}

	tableString := ""
	if res.DataCode != nil {
		if v, ok := res.DataCode["TableString"].(string); ok {
			tableString = strings.TrimSpace(v)
		}
	}

	//  FANOUT если есть nexturls публикуем продолжение job
	if !failed && len(res.NextURLs) > 0 {
		if _, err := s.cache.AddExpected(ctx, res.JobID, int64(len(res.NextURLs))); err != nil {
			logger.ErrorMsg("orchestrator: failed to add expected", err)
		}

		st := &sharedStorage.DBStorage{Db: s.db}
		headlessMode, hErr := st.GetSiteHeadlessMode(res.SiteID)
		if hErr != nil {
			logger.ErrorMsg("orchestrator: failed to get headless mode", hErr)
			headlessMode = false
		}

		for i, url := range res.NextURLs {
			nextTask := models.ProcessorTask{
				JobInfo: models.JobInfo{
					TaskID:    res.TaskID,
					JobID:     res.JobID,
					SiteID:    res.SiteID,
					URL:       url,
					Number:    res.Number,
					Brands:    res.Brands,
					Index:     i,
					Depth:     res.Depth + 1,
					PatternID: res.PatternID,
					DebugWS:   res.DebugWS,
				},
				RequiresHeadless: headlessMode,
			}

			if err := s.dispatchTask(ctx, nextTask); err != nil {
				logger.ErrorMsg("orchestrator: failed to dispatch next task", err)
				_, _ = s.cache.AddExpected(ctx, res.JobID, -1)
			} else {
				logger.InfoF("orchestrator: publish next task",
					logger.FieldF("job_id", res.JobID),
					logger.FieldF("site_id", res.SiteID),
					logger.FieldF("depth", res.Depth+1),
					logger.FieldF("pattern_id", res.PatternID),
					logger.FieldF("url", url),
				)
			}
		}
	}

	//  отмечаем текущую задачу выполненной
	done, expected, err := s.cache.IncDone(ctx, res.JobID)
	if err != nil {
		logger.ErrorMsg("orchestrator: failed to inc done", err)
		return
	}
	if expected <= 0 {
		expected = 1
	}

	progress := int(done * 100 / expected)
	if progress > 100 {
		progress = 100
	}

	//  WS DATA: сначала данные, потом progress

	//  DEBUG: всегда шлём промежуточный partial_result
	if debug {
		s.pushWS(res.JobID, map[string]any{
			"type":      "partial_result",
			"site_id":   res.SiteID,
			"depth":     res.Depth,
			"data":      res.WorkResult,
			"next_urls": res.NextURLs,
		})
	}

	//  table_result: если не failed и если nexturls пуст и если есть TableString
	if !failed && len(res.NextURLs) == 0 && tableString != "" {
		sorted, processed, e := s.FilterText(ctx, tableString)
		if e != nil {
			failed = true
			_ = s.cache.SetStatus(ctx, res.JobID, models.JobStatusFailed)

			logger.ErrorMsg("orchestrator: FilterText failed", e)
			s.pushWS(res.JobID, map[string]any{
				"type":    "error",
				"site_id": res.SiteID,
				"depth":   res.Depth,
				"data":    map[string]any{"error": e.Error()},
			})
		} else {
			payload := map[string]any{
				"type":      "table_result",
				"site_id":   res.SiteID,
				"depth":     res.Depth,
				"sorted":    sorted,
				"processed": processed,
			}
			if debug {
				payload["table_string"] = tableString
			}
			s.pushWS(res.JobID, payload)
		}
	}

	//  progress
	s.pushWS(res.JobID, map[string]any{
		"type":     "progress",
		"progress": progress,
	})

	//  completion
	if done >= expected {
		st, stErr := s.cache.GetStatus(ctx, res.JobID)
		if stErr != nil {
			logger.ErrorMsg("orchestrator: failed to get status", stErr)
			return
		}

		if st != models.JobStatusFailed {
			_ = s.cache.SetStatus(ctx, res.JobID, models.JobStatusCompleted)
		}

		s.pushWS(res.JobID, map[string]any{
			"type":   "completed",
			"status": string(st),
		})
	}
}
