package usecase

import (
	"context"
	valueObject "waitingRoom/internal/domain/valueObject"
)

type SystemUsecase interface {
	AddDomainToList(context.Context, QueueSetupCommand) error
	GetSetups(context.Context) ([]*valueObject.QueueSetup, error)
	UpdateDomain(context.Context, QueueSetupCommand) error
	RemoveDomainFromList(context.Context, string) error
}

type QueueSetupCommand interface {
	Domain() string
	PermittedNum() int64
	AccessPerMinute() int64
}
