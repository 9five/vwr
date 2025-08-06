package app

import (
	"context"
	"errors"
	"waitingRoom/internal/domain/repository"
	"waitingRoom/internal/domain/usecase"
	valueObject "waitingRoom/internal/domain/valueObject"
)

type systemUsecase struct {
	systemRepo repository.SystemRepository
}

func NewSystemUsecase(systemRepo repository.SystemRepository) usecase.SystemUsecase {
	return &systemUsecase{
		systemRepo: systemRepo,
	}
}

func (u *systemUsecase) AddDomainToList(ctx context.Context, command usecase.QueueSetupCommand) error {
	if exist, err := u.systemRepo.DomainExists(ctx, command.Domain()); err != nil {
		return err
	} else if exist {
		return errors.New("domain in service list")
	}

	return u.systemRepo.AddDomain(ctx, &valueObject.QueueSetup{
		Domain:          command.Domain(),
		PermittedNum:    command.PermittedNum(),
		AccessPerMinute: command.AccessPerMinute(),
	})
}

func (u *systemUsecase) GetSetups(ctx context.Context) ([]*valueObject.QueueSetup, error) {
	return u.systemRepo.GetSetups(ctx)
}

func (u *systemUsecase) UpdateDomain(ctx context.Context, command usecase.QueueSetupCommand) error {
	if exist, err := u.systemRepo.DomainExists(ctx, command.Domain()); err != nil {
		return err
	} else if !exist {
		return errors.New("domain is not in service list")
	}

	return u.systemRepo.UpdateSetup(ctx, &valueObject.QueueSetup{
		Domain:          command.Domain(),
		PermittedNum:    command.PermittedNum(),
		AccessPerMinute: command.AccessPerMinute(),
	})
}

func (u *systemUsecase) RemoveDomainFromList(ctx context.Context, domain string) error {
	if exist, err := u.systemRepo.DomainExists(ctx, domain); err != nil {
		return err
	} else if !exist {
		return errors.New("domain is not in service list")
	}

	return u.systemRepo.RemoveDomain(ctx, domain)
}
