package handler

import (
	"fmt"
	"io"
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

	router.Any("/*path", handler.ClientEntry)
	router.GET("/wr", handler.WaitingRoom)
}

func (h *QueueHandler) reverseProxy(ctx *gin.Context) error {
	req, err := http.NewRequest(ctx.Request.Method, fmt.Sprintf("%s%s", ctx.Request.Host, ctx.Request.URL.Path), ctx.Request.Body)
	if err != nil {
		return err
	}

	req.Header = ctx.Request.Header
	req.URL.RawQuery = ctx.Request.URL.Query().Encode()

	var c *http.Client
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	for k, values := range resp.Header {
		for _, v := range values {
			ctx.Header(k, v)
		}
	}
	ctx.Status(resp.StatusCode)

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	_, err = ctx.Writer.Write(bodyBytes)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return err
	}

	return nil
}

func (h *QueueHandler) ClientEntry(ctx *gin.Context) {
	clientId, err := h.QueueUsecase.ClientEntry(ctx, &ClientInfoBody{
		Vdomain: ctx.Request.Host,
		Vpath:   ctx.Request.URL.Path,
	})
	if err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return
	}

	if len(clientId) == 0 {
		if err := h.reverseProxy(ctx); err != nil {
			ctx.JSON(http.StatusBadRequest, err.Error())
		}
		return
	}

	ctx.File("./static/index.html")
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

		if p == -1 {
			clientInfo, err := h.QueueUsecase.ClientInfo(ctx, string(msg))
			if err != nil {
				ctx.JSON(http.StatusBadRequest, err.Error())
				return
			}

			ctx.Request.Host = clientInfo.Domain
			ctx.Request.URL.Path = clientInfo.Path
			if err := h.reverseProxy(ctx); err != nil {
				ctx.JSON(http.StatusBadRequest, err.Error())
			}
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
