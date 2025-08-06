package redis

import (
	"context"
	"fmt"
	"waitingRoom/internal/domain/repository"
	valueObject "waitingRoom/internal/domain/valueObject"

	"github.com/redis/go-redis/v9"
)

type redisQueueRepository struct {
	rdb                *redis.Client
	keysForDomainCount string
}

func NewRedisQueueRepository(rdb *redis.Client) repository.QueueRepository {
	return &redisQueueRepository{
		rdb: rdb,
	}
}

func (r *redisQueueRepository) NewClient(ctx context.Context, ci *valueObject.ClientInfo) error {
	var score float64 = 1
	lastInLine, err := r.rdb.ZRevRangeWithScores(ctx, ci.Domain, 0, 0).Result()
	if err != nil {
		return err
	}

	if len(lastInLine) != 0 {
		score += lastInLine[0].Score
	}

	if _, err := r.rdb.ZAdd(ctx, ci.Domain, redis.Z{Member: fmt.Sprintf("%s:%s", ci.Id, ci.Path), Score: score}).Result(); err != nil {
		return err
	}

	return nil
}

func (r *redisQueueRepository) ClientPosition(ctx context.Context, ci *valueObject.ClientInfo) (float64, error) {
	return r.rdb.ZScore(ctx, ci.Domain, fmt.Sprintf("%s:%s", ci.Id, ci.Path)).Result()
}

func (r *redisQueueRepository) ClientAccess(ctx context.Context, ci []*valueObject.ClientInfo) error {
	return nil
}
