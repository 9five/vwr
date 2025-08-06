package app

import (
	"context"
	"waitingRoom/internal/domain/repository"
	"waitingRoom/internal/domain/usecase"
	valueObject "waitingRoom/internal/domain/valueObject"
)

type queueUsecase struct {
	systemRepo repository.SystemRepository
	queueRepo  repository.QueueRepository
}

func NewQueueUsecase(systemRepo repository.SystemRepository, queueRepo repository.QueueRepository) usecase.QueueUsecase {
	return &queueUsecase{
		systemRepo: systemRepo,
		queueRepo:  queueRepo,
	}
}

func (u *queueUsecase) ClientEntry(ctx context.Context, command usecase.ClientInfoCommand) error {
	domain, err := u.systemRepo.GetDomain(ctx, command.Domain())
	if err != nil {
		return err
	}

	if domain.Excessed() {
		if err := u.systemRepo.DomainCountIncrement(ctx, command.Domain()); err != nil {
			return err
		}

		return u.queueRepo.NewClient(ctx, &valueObject.ClientInfo{
			Id:     command.Id(),
			Domain: command.Domain(),
			Path:   command.Path(),
		})
	}

	return nil
}

func (u *queueUsecase) ClientPosition(ctx context.Context, command usecase.ClientInfoCommand) (float64, error) {
	return u.queueRepo.ClientPosition(ctx, &valueObject.ClientInfo{
		Id:     command.Id(),
		Domain: command.Domain(),
		Path:   command.Path(),
	})
}
