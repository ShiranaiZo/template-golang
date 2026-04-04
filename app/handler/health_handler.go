package handler

import (
	"net/http"

	"github.com/ShiranaiZo/template-golang/app/service"
	"github.com/ShiranaiZo/template-golang/helper"
	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	service service.HealthService
}

func NewHealthHandler(service service.HealthService) *HealthHandler {
	return &HealthHandler{service: service}
}

func (h *HealthHandler) Check(ctx *gin.Context) {
	status, err := h.service.GetHealthStatus(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, helper.NewErrorResponse(err.Error(), nil))
		return
	}

	ctx.JSON(http.StatusOK, helper.NewSuccessResponse(status, nil))
}
