package redis

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

func (r *redisQueueRepository) NewClient(ctx context.Context, ci *valueObject.ClientInfo, score float64) error {
	lastInLine, err := r.rdb.ZRevRangeWithScores(ctx, ci.Domain, 0, 0).Result()
	if err != nil {
		return err
	}

	if len(lastInLine) != 0 {
		score = lastInLine[0].Score + 1
	}

	if _, err := r.rdb.ZAdd(ctx, ci.Domain, redis.Z{Member: ci.Id, Score: score}).Result(); err != nil {
		return err
	}

	if _, err := r.rdb.Set(ctx, ci.Id, fmt.Sprintf("%s:%s", ci.Domain, ci.Path), 0).Result(); err != nil {
		return err
	}

	return nil
}

func (r *redisQueueRepository) ClientInfo(ctx context.Context, clientId string) (*valueObject.ClientInfo, error) {
	result, err := r.rdb.Get(ctx, clientId).Result()
	if err != nil {
		return nil, err
	}

	info := strings.Split(result, ":")
	if len(info) < 1 {
		return nil, errors.New("incomplete info")
	}

	return &valueObject.ClientInfo{Id: clientId, Domain: info[0], Path: info[1]}, nil
}

func (r *redisQueueRepository) ClientPosition(ctx context.Context, ci *valueObject.ClientInfo) (float64, error) {
	return r.rdb.ZScore(ctx, ci.Domain, fmt.Sprintf("%s:%s", ci.Id, ci.Path)).Result()
}

func (r *redisQueueRepository) ClientAccess(ctx context.Context, ci []*valueObject.ClientInfo) error {
	return nil
}
