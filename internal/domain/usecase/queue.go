package usecase

import (
	"context"
	valueObject "waitingRoom/internal/domain/valueObject"
)

type QueueUsecase interface {
	ClientEntry(context.Context, ClientInfoCommand) (string, error)
	ClientInfo(context.Context, string) (*valueObject.ClientInfo, error)
	ClientPosition(context.Context, ClientInfoCommand) (float64, error)
}

type ClientInfoCommand interface {
	Id() string
	Domain() string
	Path() string
}
