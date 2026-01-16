package storage

import (
	"context"
	"parser/shared/models"
)

// JobCache хранит и обновляет состояние job
type JobCache interface {
	SetStatus(ctx context.Context, jobID string, status models.JobStatus) error
	GetStatus(ctx context.Context, jobID string) (models.JobStatus, error)

	InitJob(ctx context.Context, jobID string, expected int) error
	IncDone(ctx context.Context, jobID string) (done int64, expected int64, err error)
	AddExpected(ctx context.Context, jobID string, delta int64) (int64, error)
}
