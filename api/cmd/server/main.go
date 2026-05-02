package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/db"
	etcdclient "github.com/signalroom/api/internal/etcd"
	"github.com/signalroom/api/internal/handlers"
	"github.com/signalroom/api/internal/kafka"
	"github.com/signalroom/api/internal/notifications"
	"github.com/signalroom/api/internal/services"
	"github.com/signalroom/api/internal/ai"
)

func main() {
	// ── Logger ────────────────────────────────────────────────────────────────
	log, _ := zap.NewProduction()
	defer log.Sync() //nolint:errcheck

	// ── Config ────────────────────────────────────────────────────────────────
	cfg := loadConfig()

	// ── Database ──────────────────────────────────────────────────────────────
	pool, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to postgres", zap.Error(err))
	}
	defer pool.Close()

	if err := db.Migrate(cfg.DatabaseURL, "migrations"); err != nil {
		log.Fatal("failed to run migrations", zap.Error(err))
	}

	// ── Kafka ─────────────────────────────────────────────────────────────────
	producer, err := kafka.NewProducer(cfg.KafkaBrokers)
	if err != nil {
		log.Fatal("failed to create kafka producer", zap.Error(err))
	}
	defer producer.Close()

	// ── etcd ──────────────────────────────────────────────────────────────────
	etcd, err := etcdclient.NewClient(cfg.EtcdEndpoints)
	if err != nil {
		log.Fatal("failed to connect to etcd", zap.Error(err))
	}
	defer etcd.Close()

	// ── Notifier ──────────────────────────────────────────────────────────────
	var notifiers []notifications.Notifier
	if cfg.SlackWebhookURL != "" {
		notifiers = append(notifiers, notifications.NewSlackNotifier(cfg.SlackWebhookURL))
	}
	if cfg.DiscordWebhookURL != "" {
		notifiers = append(notifiers, notifications.NewDiscordNotifier(cfg.DiscordWebhookURL))
	}
	notifier := notifications.NewMultiNotifier(notifiers...)

	// ── AI Provider ──────────────────────────────────────────────────────────
	aiProvider := &ai.MockProvider{}

	// ── Services ──────────────────────────────────────────────────────────────
	queries := db.NewQueries(pool)
	incidentSvc := services.NewIncidentService(queries, producer, etcd, notifier, aiProvider, log)
	webhookSvc := services.NewWebhookService(producer, log)
	metricsSvc := services.NewMetricsService(pool)
	onCallSvc := services.NewOnCallService(queries, log)

	// ── Gin ───────────────────────────────────────────────────────────────────
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(requestid.New())
	r.Use(ginZapLogger(log))
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Register all routes
	handlers.Register(r, incidentSvc, webhookSvc, metricsSvc, onCallSvc, etcd, log)

	// ── HTTP Server ───────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0, // SSE streams need no write timeout
		IdleTimeout:  60 * time.Second,
	}

	log.Info("SignalRoom API starting", zap.String("port", cfg.Port), zap.String("env", cfg.Env))

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", zap.Error(err))
	}

	log.Info("SignalRoom stopped cleanly")
}

// ginZapLogger returns a Gin middleware that logs requests with zap.
func ginZapLogger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("request_id", requestid.Get(c)),
			zap.String("client_ip", c.ClientIP()),
		)
	}
}
