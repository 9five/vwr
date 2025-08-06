package repository

import (
	"context"
	"waitingRoom/internal/domain/entity"
	valueObject "waitingRoom/internal/domain/valueObject"
)

type SystemRepository interface {
	AddDomain(context.Context, *valueObject.QueueSetup) error
	DomainExists(context.Context, string) (bool, error)
	GetSetup(context.Context, string) (*valueObject.QueueSetup, error)
	GetSetups(context.Context) ([]*valueObject.QueueSetup, error)
	UpdateSetup(context.Context, *valueObject.QueueSetup) error
	RemoveDomain(context.Context, string) error
	GetDomainCount(context.Context, string) (int64, error)
	DomainCountIncrement(context.Context, string) error
	DomainCountDecrement(context.Context, string) error
	GetDomain(context.Context, string) (*entity.Domain, error)
}
