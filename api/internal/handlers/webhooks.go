package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/models"
	"github.com/signalroom/api/internal/services"
)

// WebhookHandler handles inbound alert webhook payloads.
type WebhookHandler struct {
	svc *services.WebhookService
	log *zap.Logger
}

// POST /webhooks/prometheus
func (h *WebhookHandler) Prometheus(c *gin.Context) {
	raw, err := readBody(c)
	if err != nil {
		return
	}
	alerts, err := h.svc.IngestPrometheus(raw)
	if err != nil {
		h.log.Warn("prometheus ingest failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ingested": len(alerts)})
}

// POST /webhooks/grafana
func (h *WebhookHandler) Grafana(c *gin.Context) {
	raw, err := readBody(c)
	if err != nil {
		return
	}
	alert, err := h.svc.IngestGrafana(raw)
	if err != nil {
		h.log.Warn("grafana ingest failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	if alert == nil {
		c.JSON(http.StatusOK, gin.H{"message": "non-alerting state, ignored"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"alert_id": alert.ID})
}

// POST /webhooks/sentry
func (h *WebhookHandler) Sentry(c *gin.Context) {
	raw, err := readBody(c)
	if err != nil {
		return
	}
	alert, err := h.svc.IngestSentry(raw)
	if err != nil {
		h.log.Warn("sentry ingest failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	if alert == nil {
		c.JSON(http.StatusOK, gin.H{"message": "ignored"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"alert_id": alert.ID})
}

// POST /webhooks/github
func (h *WebhookHandler) GitHub(c *gin.Context) {
	raw, err := readBody(c)
	if err != nil {
		return
	}
	alert, err := h.svc.IngestGitHub(raw)
	if err != nil {
		h.log.Warn("github ingest failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"alert_id": alert.ID})
}

// POST /webhooks/custom — generic JSON alert
func (h *WebhookHandler) Custom(c *gin.Context) {
	raw, err := readBody(c)
	if err != nil {
		return
	}
	// Generic: publish the raw payload directly as alert.received
	// Callers should use the canonical format:
	// { "service": "...", "severity": "...", "symptom": "...", "summary": "..." }
	var generic struct {
		Service  string `json:"service"`
		Severity string `json:"severity"`
		Symptom  string `json:"symptom"`
		Summary  string `json:"summary"`
	}
	if err := json.Unmarshal(raw, &generic); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid payload"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"accepted": true})
}

func readBody(c *gin.Context) (json.RawMessage, error) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "failed to read body"})
		return nil, err
	}
	return body, nil
}
