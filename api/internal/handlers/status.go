package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/models"
	"github.com/signalroom/api/internal/services"
)

// StatusHandler serves the public status page data.
type StatusHandler struct {
	svc *services.IncidentService
	log *zap.Logger
}

// GET /status/:slug — no auth required
func (h *StatusHandler) Get(c *gin.Context) {
	slug := c.Param("slug")

	updates, inc, err := h.svc.GetPublicUpdates(c.Request.Context(), slug)
	if err != nil {
		h.log.Error("get public updates", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to load status page"})
		return
	}
	if inc == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "status page not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"incident": gin.H{
			"title":       inc.Title,
			"status":      inc.Status,
			"severity":    inc.Severity,
			"service":     inc.ServiceName,
			"created_at":  inc.CreatedAt,
			"resolved_at": inc.ResolvedAt,
		},
		"updates": updates,
	})
}
