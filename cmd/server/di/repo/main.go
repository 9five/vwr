package repo

import (
	"waitingRoom/internal/domain/repository"
	_queueRepo "waitingRoom/internal/infrastructure/redis/queue"
	_systemRepo "waitingRoom/internal/infrastructure/redis/system"

	"github.com/redis/go-redis/v9"
)

type RepoPool struct {
	SystemRepo repository.SystemRepository
	QueueRepo  repository.QueueRepository
}

func NewRepoPool(rdb *redis.Client) RepoPool {
	return RepoPool{
		SystemRepo: _systemRepo.NewRedisSystemRepository(rdb),
		QueueRepo:  _queueRepo.NewRedisQueueRepository(rdb),
	}
}
