package app

import (
	"context"
	"fmt"
	"parser/shared/logger"
	"parser/shared/models"
)

// dispatchTask публикует задачу в нужную очередь (http или headless)в зависимости от RequiresHeadless.
func (s *Service) dispatchTask(ctx context.Context, task interface{}) error {

	t, ok := task.(models.ProcessorTask)
	if !ok {
		return fmt.Errorf("dispatchTask: invalid task type %T", task)
	}

	queue := models.QueueHTTPRequests
	if t.RequiresHeadless {
		queue = models.QueueHeadlessRequests
	}

	logger.InfoF("orchestrator: publish next task",
		logger.FieldF("job_id", t.JobID),
		logger.FieldF("site_id", t.SiteID),
		logger.FieldF("depth", t.Depth),
		logger.FieldF("queue", queue),
		logger.FieldF("url", t.URL),
		logger.FieldF("pattern_id", t.PatternID),
	)

	return s.producer.PublishTask(ctx, queue, t)
}
