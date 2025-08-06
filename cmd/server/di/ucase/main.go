package ucase

import (
	"waitingRoom/cmd/server/di/repo"
	_queueUsecase "waitingRoom/internal/app/queue"
	_systemUsecase "waitingRoom/internal/app/system"
	"waitingRoom/internal/domain/usecase"
)

type UcasePool struct {
	SystemUsecase usecase.SystemUsecase
	QueueUsecase  usecase.QueueUsecase
}

func NewUcasePool(rp repo.RepoPool) UcasePool {
	return UcasePool{
		SystemUsecase: _systemUsecase.NewSystemUsecase(rp.SystemRepo),
		QueueUsecase:  _queueUsecase.NewQueueUsecase(rp.SystemRepo, rp.QueueRepo),
	}
}
