package handler

import (
	"net/http"
	"waitingRoom/internal/domain/usecase"

	"github.com/gin-gonic/gin"
)

type SystemHandler struct {
	SystemUsecase usecase.SystemUsecase
}

func NewSystemHandler(router *gin.RouterGroup, systemUsecase usecase.SystemUsecase) {
	handler := &SystemHandler{
		systemUsecase,
	}

	router.POST("/system", handler.Add)
	router.GET("/system", handler.Get)
	router.PUT("/system", handler.Update)
	router.DELETE("/system", handler.Remove)
}

func (h *SystemHandler) Add(ctx *gin.Context) {
	var input QueueSetupBody
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return
	}

	if err := h.SystemUsecase.AddDomainToList(ctx, &input); err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, "success")
}

func (h *SystemHandler) Get(ctx *gin.Context) {
	domains, err := h.SystemUsecase.GetSetups(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return
	}

	var result []DomainItem
	for _, v := range domains {
		var di DomainItem
		di.Build(v)
		result = append(result, di)
	}

	ctx.JSON(http.StatusOK, result)
}

func (h *SystemHandler) Update(ctx *gin.Context) {
	var input QueueSetupBody
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return
	}

	if err := h.SystemUsecase.UpdateDomain(ctx, &input); err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, "success")
}

func (h *SystemHandler) Remove(ctx *gin.Context) {
	var input DelDomainBody
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return
	}

	if err := h.SystemUsecase.RemoveDomainFromList(ctx, input.Domain()); err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, "success")
}
