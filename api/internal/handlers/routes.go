package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	etcdclient "github.com/signalroom/api/internal/etcd"
	"github.com/signalroom/api/internal/services"
)

// Register mounts all SignalRoom routes onto the given Gin engine.
func Register(
	r *gin.Engine,
	incSvc services.IncidentService,
	webhookSvc *services.WebhookService,
	metricsSvc *services.MetricsService,
	onCallSvc services.OnCallService,
	etcd *etcdclient.Client,
	log *zap.Logger,
) {
	// Health
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// ── Incidents + Metrics API ───────────────────────────────────────────────
	v1 := r.Group("/api/v1")
	{
		ih := &IncidentHandler{svc: incSvc, etcd: etcd, log: log}
		mh := &MetricsHandler{svc: metricsSvc, log: log}

		// Dashboard stats
		v1.GET("/stats", mh.Dashboard)

		incidents := v1.Group("/incidents")
		{
			incidents.POST("", ih.Create)
			incidents.GET("", ih.List)
			incidents.GET("/:id", ih.Get)
			incidents.PATCH("/:id", ih.Update)
			incidents.POST("/:id/updates", ih.AddUpdate)
			incidents.GET("/:id/stream", ih.Stream) // SSE
			incidents.POST("/:id/responders", ih.AddResponder)
			incidents.DELETE("/:id/responders/:uid", ih.RemoveResponder)
			incidents.POST("/:id/postmortem", ih.ExportPostmortem)
			incidents.POST("/:id/summary", ih.GenerateSummary)
			incidents.GET("/:id/metrics", mh.IncidentMetrics)
		}

		oncall := v1.Group("/on-call")
		{
			och := &OnCallHandler{svc: onCallSvc, log: log}
			oncall.POST("", och.Create)
			oncall.GET("/:service", och.GetCurrent)
		}
	}

	// ── WebSocket live room ───────────────────────────────────────────────────
	wsh := &WSHandler{etcd: etcd, log: log}
	r.GET("/ws/room/:id", wsh.Handle)

	// ── Webhooks ──────────────────────────────────────────────────────────────
	wh := &WebhookHandler{svc: webhookSvc, log: log}
	webhooks := r.Group("/webhooks")
	{
		webhooks.POST("/prometheus", wh.Prometheus)
		webhooks.POST("/grafana", wh.Grafana)
		webhooks.POST("/sentry", wh.Sentry)
		webhooks.POST("/github", wh.GitHub)
		webhooks.POST("/custom", wh.Custom)
	}

	// ── Public Status Page ────────────────────────────────────────────────────
	r.GET("/status/:slug", (&StatusHandler{svc: incSvc, log: log}).Get)
}
