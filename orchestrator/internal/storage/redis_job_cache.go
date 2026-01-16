package storage

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"

	"parser/shared/models"
)

type RedisJobCache struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewRedisJobCache(rdb *redis.Client) *RedisJobCache {
	return &RedisJobCache{
		rdb: rdb,
		ttl: 24 * time.Hour,
	}
}

func (c *RedisJobCache) InitJob(ctx context.Context, jobID string, expected int) error {
	pipe := c.rdb.TxPipeline()
	pipe.Set(ctx, c.statusKey(jobID), string(models.JobStatusPending), c.ttl)
	pipe.Set(ctx, c.expectedKey(jobID), expected, c.ttl)
	pipe.Set(ctx, c.doneKey(jobID), 0, c.ttl)
	_, err := pipe.Exec(ctx)
	return err
}

func (c *RedisJobCache) statusKey(jobID string) string {
	return "job:" + jobID + ":status"
}

func (c *RedisJobCache) expectedKey(jobID string) string {
	return "job:" + jobID + ":expected"
}

func (c *RedisJobCache) doneKey(jobID string) string {
	return "job:" + jobID + ":done"
}

// SetStatus устанавливает статус job
func (c *RedisJobCache) SetStatus(ctx context.Context, jobID string, status models.JobStatus) error {
	return c.rdb.Set(ctx, c.statusKey(jobID), string(status), c.ttl).Err()
}

// GetStatus возвращает текущий статус job
func (c *RedisJobCache) GetStatus(ctx context.Context, jobID string) (models.JobStatus, error) {
	v, err := c.rdb.Get(ctx, c.statusKey(jobID)).Result()
	if err == redis.Nil {
		return models.JobStatusPending, nil
	}
	if err != nil {
		return "", err
	}
	return models.JobStatus(v), nil
}

// IncDone атомарно увеличивает done на 1 и возвращает
func (c *RedisJobCache) IncDone(ctx context.Context, jobID string) (done int64, expected int64, err error) {
	pipe := c.rdb.TxPipeline()
	doneCmd := pipe.Incr(ctx, c.doneKey(jobID))
	expCmd := pipe.Get(ctx, c.expectedKey(jobID))
	pipe.Expire(ctx, c.doneKey(jobID), c.ttl)
	pipe.Expire(ctx, c.expectedKey(jobID), c.ttl)

	if _, err := pipe.Exec(ctx); err != nil {
		return 0, 0, err
	}

	exp, err := expCmd.Int64()
	if err != nil {
		return 0, 0, err
	}

	return doneCmd.Val(), exp, nil
}

// AddExpected увеличивает expected на delta
func (c *RedisJobCache) AddExpected(ctx context.Context, jobID string, delta int64) (int64, error) {
	v, err := c.rdb.IncrBy(ctx, c.expectedKey(jobID), delta).Result()
	if err != nil {
		return 0, err
	}
	_ = c.rdb.Expire(ctx, c.expectedKey(jobID), c.ttl).Err()
	return v, nil
}
