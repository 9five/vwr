package di

import (
	"waitingRoom/cmd/server/di/repo"
	"waitingRoom/cmd/server/di/ucase"
	_queueHandler "waitingRoom/internal/delivery/handler/queue"
	_systemHandler "waitingRoom/internal/delivery/handler/system"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

type engine struct {
	repo  repo.RepoPool
	ucase ucase.UcasePool
	ug    websocket.Upgrader
}

func NewEngine(rdb *redis.Client, ug websocket.Upgrader) engine {
	var result engine
	result.repo = repo.NewRepoPool(rdb)
	result.ucase = ucase.NewUcasePool(result.repo)
	result.ug = ug
	return result
}

func (e *engine) SetupSystem(router *gin.Engine) {
	_systemHandler.NewSystemHandler(router.Group("/v1"), e.ucase.SystemUsecase)
}

func (e *engine) SetupQueue(router *gin.Engine) {
	_queueHandler.NewQueueHandler(router.Group("/v1"), e.ug, e.ucase.QueueUsecase)
}
