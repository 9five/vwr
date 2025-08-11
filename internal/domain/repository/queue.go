package repository

import (
	"context"
	valueObject "waitingRoom/internal/domain/valueObject"
)

type QueueRepository interface {
	NewClient(context.Context, *valueObject.ClientInfo, float64) error
	ClientInfo(context.Context, string) (*valueObject.ClientInfo, error)
	ClientPosition(context.Context, *valueObject.ClientInfo) (float64, error)
	ClientAccess(context.Context, []*valueObject.ClientInfo) error
}
