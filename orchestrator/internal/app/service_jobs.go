package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"

	ws "parser/orchestrator/internal/api/websocket"
	"parser/orchestrator/internal/storage"
	"parser/orchestrator/internal/transport/rabbitmq"
	"parser/shared/logger"
	"parser/shared/models"
	sharedStorage "parser/shared/storage"
)

type jobProgress struct {
	Expected int
	Done     int
}

type Service struct {
	db       *sql.DB
	cache    storage.JobCache
	producer rabbitmq.Producer
	wsHub    *ws.Hub

	mu       sync.Mutex
	progress map[string]*jobProgress
}

func NewService(db *sql.DB, cache storage.JobCache, producer rabbitmq.Producer, hub *ws.Hub) *Service {
	return &Service{
		db:       db,
		cache:    cache,
		producer: producer,
		wsHub:    hub,
		progress: make(map[string]*jobProgress),
	}
}

// pushWS - вспомогательный метод для отправки сообщений в websocket
func (s *Service) pushWS(jobID string, payload any) {
	if s.wsHub == nil {
		return
	}

	b, err := json.Marshal(payload)
	if err != nil {
		logger.ErrorMsg("orchestrator: failed to marshal WS payload", err)
		return
	}

	s.wsHub.Push(jobID, b)
}

// StartJob — создаёт новую задачу и отправляет её в очередь процессора.
func (s *Service) StartJob(ctx context.Context, req models.JobRequest) (string, error) {
	jobID := uuid.New().String()

	if len(req.SiteIDs) == 0 {
		return "", fmt.Errorf("no sites selected")
	}

	// URL задан пользователем (или Link)
	userURL := strings.TrimSpace(req.URL)
	if userURL == "" && strings.TrimSpace(req.Link) != "" {
		userURL = strings.TrimSpace(req.Link)
	}

	if err := s.cache.InitJob(ctx, jobID, len(req.SiteIDs)); err != nil {
		logger.ErrorMsg("orchestrator: cache InitJob failed", err)
		return "", fmt.Errorf("cache InitJob failed: %w", err)
	}

	st := &sharedStorage.DBStorage{Db: s.db}

	brandMap, err := st.GetBrandNames(req.BrandIDs)
	if err != nil {
		logger.ErrorMsg("orchestrator: failed to get brand names", err)
		_ = s.cache.SetStatus(ctx, jobID, models.JobStatusFailed)
		return "", fmt.Errorf("failed to get brand names: %w", err)
	}

	brands := make([]string, 0, len(req.BrandIDs))
	for _, id := range req.BrandIDs {
		if name, ok := brandMap[id]; ok {
			brands = append(brands, name)
		}
	}

	for _, siteID := range req.SiteIDs {
		headlessMode, err := st.GetSiteHeadlessMode(siteID)
		if err != nil {
			return "", err
		}

		queue := models.QueueHTTPRequests
		if headlessMode {
			queue = models.QueueHeadlessRequests
		}

		taskURL := strings.TrimSpace(req.URL)
		if taskURL == "" && strings.TrimSpace(req.Link) != "" {
			taskURL = strings.TrimSpace(req.Link)
		}
		if taskURL == "" {
			taskURL, err = buildURLForSiteNumber(st, siteID, req.Number)
			if err != nil {
				return "", err
			}
		}

		task := models.ProcessorTask{
			JobInfo: models.JobInfo{
				TaskID:  uuid.New().String(),
				JobID:   jobID,
				SiteID:  siteID,
				URL:     taskURL,
				Number:  req.Number,
				Brands:  brands,
				Depth:   1,
				DebugWS: req.DebugWS,
			},
			RequiresHeadless: headlessMode,
		}

		logger.InfoF("orchestrator: publish initial task",
			logger.FieldF("job_id", jobID),
			logger.FieldF("site_id", siteID),
			logger.FieldF("queue", queue),
			logger.FieldF("url", taskURL),
		)

		if err := s.producer.PublishTask(ctx, queue, task); err != nil {
			logger.ErrorMsg("orchestrator: failed to publish task", err)
			_ = s.cache.SetStatus(ctx, jobID, models.JobStatusFailed)
			return "", err
		}
	}

	if err := s.cache.SetStatus(ctx, jobID, models.JobStatusRunning); err != nil {
		logger.ErrorMsg("orchestrator: cache SetStatus(running) failed", err)
	}

	s.pushWS(jobID, map[string]any{
		"type":     "progress",
		"progress": 0,
		"message":  "job started",
	})

	return jobID, nil
}

// GetStatus — возвращает статус джобы по её id.
func (s *Service) GetStatus(ctx context.Context, jobID string) (models.JobStatus, error) {
	return s.cache.GetStatus(ctx, jobID)
}
