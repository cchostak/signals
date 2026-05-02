package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/models"
	"github.com/signalroom/api/internal/services"
)

type OnCallHandler struct {
	svc services.OnCallService
	log *zap.Logger
}

func (h *OnCallHandler) Create(c *gin.Context) {
	var req models.CreateOnCallRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	sched, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		h.log.Error("failed to create on-call schedule", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to create schedule"})
		return
	}

	c.JSON(http.StatusCreated, sched)
}

func (h *OnCallHandler) GetCurrent(c *gin.Context) {
	service := c.Param("service")
	sched, err := h.svc.GetCurrent(c.Request.Context(), service)
	if err != nil {
		h.log.Error("failed to get current on-call", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to get current on-call"})
		return
	}

	if sched == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "no one on-call for this service"})
		return
	}

	c.JSON(http.StatusOK, sched)
}
