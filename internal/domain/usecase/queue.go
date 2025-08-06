package usecase

import "context"

type QueueUsecase interface {
	ClientEntry(context.Context, ClientInfoCommand) error
	ClientPosition(context.Context, ClientInfoCommand) (float64, error)
}

type ClientInfoCommand interface {
	Id() string
	Domain() string
	Path() string
}
