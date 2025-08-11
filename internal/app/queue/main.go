package app

import (
	"context"
	"waitingRoom/internal/domain/repository"
	"waitingRoom/internal/domain/usecase"
	valueObject "waitingRoom/internal/domain/valueObject"

	"github.com/google/uuid"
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

func (u *queueUsecase) ClientEntry(ctx context.Context, command usecase.ClientInfoCommand) (string, error) {
	domain, err := u.systemRepo.GetDomain(ctx, command.Domain())
	if err != nil {
		return "", err
	}

	if domain.Excessed() {
		queue, err := u.systemRepo.GetSetup(ctx, command.Domain())
		if err != nil {
			return "", err
		}

		clientId := uuid.NewString()
		if err := u.queueRepo.NewClient(ctx, &valueObject.ClientInfo{
			Id:     clientId,
			Domain: command.Domain(),
			Path:   command.Path(),
		}, float64(queue.AccessPerMinute)); err != nil {
			return "", err
		}

		if err := u.systemRepo.DomainCountIncrement(ctx, command.Domain()); err != nil {
			return "", err
		}

		return clientId, nil
	}

	return "", nil
}

func (u *queueUsecase) ClientInfo(ctx context.Context, clientId string) (*valueObject.ClientInfo, error) {
	return u.queueRepo.ClientInfo(ctx, clientId)
}

func (u *queueUsecase) ClientPosition(ctx context.Context, command usecase.ClientInfoCommand) (float64, error) {
	queue, err := u.systemRepo.GetSetup(ctx, command.Domain())
	if err != nil {
		return 0, err
	}

	position, err := u.queueRepo.ClientPosition(ctx, &valueObject.ClientInfo{
		Id:     command.Id(),
		Domain: command.Domain(),
		Path:   command.Path(),
	})
	if err != nil {
		return 0, err
	}

	if position-float64(queue.AccessPerMinute) <= float64(queue.AccessPerMinute) {
		return -1, nil
	}

	return position - float64(queue.AccessPerMinute), nil
}
