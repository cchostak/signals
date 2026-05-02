package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/models"
	"github.com/signalroom/api/internal/services"
)

// MetricsHandler serves dashboard aggregate stats and per-incident metrics.
type MetricsHandler struct {
	svc *services.MetricsService
	log *zap.Logger
}

// GET /api/v1/stats
func (h *MetricsHandler) Dashboard(c *gin.Context) {
	stats, err := h.svc.GetDashboardStats(c.Request.Context())
	if err != nil {
		h.log.Error("get dashboard stats", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to load stats"})
		return
	}
	c.JSON(http.StatusOK, stats)
}

// GET /api/v1/incidents/:id/metrics
func (h *MetricsHandler) IncidentMetrics(c *gin.Context) {
	id := c.Param("id")
	m, err := h.svc.GetIncidentMetrics(c.Request.Context(), id)
	if err != nil {
		h.log.Error("get incident metrics", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to load metrics"})
		return
	}
	if m == nil {
		c.JSON(http.StatusOK, gin.H{"message": "no metrics yet — Flink job may still be processing"})
		return
	}
	c.JSON(http.StatusOK, m)
}
