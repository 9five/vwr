package handler

import (
	"net/http"
	"waitingRoom/internal/domain/usecase"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type QueueHandler struct {
	webSocketUpgrader websocket.Upgrader
	QueueUsecase      usecase.QueueUsecase
}

func NewQueueHandler(router *gin.RouterGroup, ug websocket.Upgrader, queueUsecase usecase.QueueUsecase) {
	handler := &QueueHandler{
		ug,
		queueUsecase,
	}

	router.GET("/", handler.ClientEntry)
	router.GET("/waitingroom", handler.WaitingRoom)
}

func (h *QueueHandler) ClientEntry(ctx *gin.Context) {
	if err := h.QueueUsecase.ClientEntry(ctx, &ClientInfoBody{
		Vdomain: ctx.Request.Host,
		Vpath:   ctx.Request.URL.Path,
	}); err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, "success")
}

func (h *QueueHandler) WaitingRoom(ctx *gin.Context) {
	ws, err := h.webSocketUpgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return
	}
	defer ws.Close()

	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			ctx.JSON(http.StatusBadRequest, err.Error())
			return
		}

		p, err := h.QueueUsecase.ClientPosition(ctx, &ClientInfoBody{
			Vid:     string(msg),
			Vdomain: ctx.Request.Host,
			Vpath:   ctx.Request.URL.Path,
		})
		if err != nil {
			ctx.JSON(http.StatusBadRequest, err.Error())
			return
		}

		if err := ws.WriteJSON(struct {
			Position float64 `json:"position"`
		}{
			Position: p,
		}); err != nil {
			ctx.JSON(http.StatusBadRequest, err.Error())
			return
		}
	}
}
