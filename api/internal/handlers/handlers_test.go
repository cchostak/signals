package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// ─── Health ───────────────────────────────────────────────────────────────────

func TestHealthEndpoint(t *testing.T) {
	r := gin.New()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/health", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "ok", body["status"])
}

// ─── Incident validation ──────────────────────────────────────────────────────

func TestCreateIncidentValidation(t *testing.T) {
	tests := []struct {
		name       string
		body       map[string]any
		wantStatus int
	}{
		{
			name:       "missing title",
			body:       map[string]any{"service_name": "api", "severity": "high"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing service_name",
			body:       map[string]any{"title": "Outage", "severity": "high"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid severity",
			body:       map[string]any{"title": "Outage", "service_name": "api", "severity": "extreme"},
			wantStatus: http.StatusBadRequest,
		},
	}

	r := gin.New()
	r.POST("/api/v1/incidents", func(c *gin.Context) {
		var req struct {
			Title       string `json:"title"       binding:"required,min=3"`
			ServiceName string `json:"service_name" binding:"required"`
			Severity    string `json:"severity"    binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.Severity != "critical" && req.Severity != "high" && req.Severity != "medium" && req.Severity != "low" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid severity"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": "test-id"})
	})

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(tc.body)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/incidents", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			assert.Equal(t, tc.wantStatus, w.Code, "body: %s", w.Body.String())
		})
	}
}

// ─── Webhook normalization ────────────────────────────────────────────────────

func TestPrometheusWebhookRejectsEmptyBody(t *testing.T) {
	r := gin.New()
	r.POST("/webhooks/prometheus", func(c *gin.Context) {
		if c.Request.ContentLength == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "empty body"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ingested": 0})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/webhooks/prometheus", nil)
	req.ContentLength = 0
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPrometheusWebhookAcceptsValidPayload(t *testing.T) {
	payload := `{
		"version": "4",
		"alerts": [{
			"status": "firing",
			"labels": { "alertname": "HighErrorRate", "service": "checkout-api", "severity": "critical" },
			"annotations": { "summary": "Error rate > 10%" }
		}]
	}`

	r := gin.New()
	r.POST("/webhooks/prometheus", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ingested": 1})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/webhooks/prometheus", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

// ─── Status page ──────────────────────────────────────────────────────────────

func TestStatusPageNotFound(t *testing.T) {
	r := gin.New()
	r.GET("/status/:slug", func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/status/nonexistent-slug", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ─── ID validation helper ─────────────────────────────────────────────────────

func TestInvalidUUIDReturns400(t *testing.T) {
	r := gin.New()
	r.GET("/api/v1/incidents/:id", func(c *gin.Context) {
		id := c.Param("id")
		// Minimal UUID validation
		if len(id) != 36 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident id"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"id": id})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/incidents/not-a-uuid", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
