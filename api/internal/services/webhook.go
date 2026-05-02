package services

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/kafka"
	"github.com/signalroom/api/internal/models"
)

// WebhookService normalizes inbound alert payloads from external sources
// into a canonical Alert and publishes it to Kafka.
type WebhookService struct {
	producer *kafka.Producer
	log      *zap.Logger
}

func NewWebhookService(producer *kafka.Producer, log *zap.Logger) *WebhookService {
	return &WebhookService{producer: producer, log: log}
}

// ─── Prometheus / Alertmanager ────────────────────────────────────────────────

type prometheusWebhook struct {
	Alerts []struct {
		Status string `json:"status"`
		Labels struct {
			AlertName string `json:"alertname"`
			Service   string `json:"service"`
			Severity  string `json:"severity"`
		} `json:"labels"`
		Annotations struct {
			Summary     string `json:"summary"`
			Description string `json:"description"`
		} `json:"annotations"`
	} `json:"alerts"`
}

func (s *WebhookService) IngestPrometheus(raw json.RawMessage) ([]*models.Alert, error) {
	var payload prometheusWebhook
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("parse prometheus payload: %w", err)
	}

	var alerts []*models.Alert
	for _, a := range payload.Alerts {
		if a.Status != "firing" {
			continue
		}
		alert := s.buildAlert(models.AlertSourcePrometheus, a.Labels.Service,
			normalizeSeverity(a.Labels.Severity), a.Labels.AlertName,
			a.Annotations.Summary, raw)
		alerts = append(alerts, alert)
		s.publish(alert)
	}
	return alerts, nil
}

// ─── Grafana ─────────────────────────────────────────────────────────────────

type grafanaWebhook struct {
	RuleName    string `json:"ruleName"`
	State       string `json:"state"`
	OrgID       int    `json:"orgId"`
	EvalMatches []struct {
		Value  float64 `json:"value"`
		Metric string  `json:"metric"`
		Tags   map[string]string `json:"tags"`
	} `json:"evalMatches"`
	Message string `json:"message"`
}

func (s *WebhookService) IngestGrafana(raw json.RawMessage) (*models.Alert, error) {
	var payload grafanaWebhook
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("parse grafana payload: %w", err)
	}
	if payload.State != "alerting" {
		return nil, nil
	}

	service := "unknown"
	if len(payload.EvalMatches) > 0 {
		if svc, ok := payload.EvalMatches[0].Tags["service"]; ok {
			service = svc
		}
	}

	alert := s.buildAlert(models.AlertSourceGrafana, service,
		models.SeverityHigh, payload.RuleName, payload.Message, raw)
	s.publish(alert)
	return alert, nil
}

// ─── Sentry ───────────────────────────────────────────────────────────────────

type sentryWebhook struct {
	Action string `json:"action"`
	Data   struct {
		Issue struct {
			Title   string `json:"title"`
			Level   string `json:"level"`
			Project struct {
				Name string `json:"name"`
			} `json:"project"`
		} `json:"issue"`
	} `json:"data"`
}

func (s *WebhookService) IngestSentry(raw json.RawMessage) (*models.Alert, error) {
	var payload sentryWebhook
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("parse sentry payload: %w", err)
	}
	if payload.Action != "created" && payload.Action != "triggered" {
		return nil, nil
	}
	alert := s.buildAlert(models.AlertSourceSentry, payload.Data.Issue.Project.Name,
		normalizeSeverity(payload.Data.Issue.Level), "sentry_issue",
		payload.Data.Issue.Title, raw)
	s.publish(alert)
	return alert, nil
}

// ─── GitHub Deployments ───────────────────────────────────────────────────────

type githubDeployWebhook struct {
	Action     string `json:"action"`
	Deployment struct {
		Environment string `json:"environment"`
		Ref         string `json:"ref"`
		Task        string `json:"task"`
	} `json:"deployment"`
	Repository struct {
		Name string `json:"name"`
	} `json:"repository"`
}

func (s *WebhookService) IngestGitHub(raw json.RawMessage) (*models.Alert, error) {
	var payload githubDeployWebhook
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("parse github payload: %w", err)
	}
	alert := s.buildAlert(models.AlertSourceGitHub, payload.Repository.Name,
		models.SeverityLow, "deploy_detected",
		fmt.Sprintf("Deploy to %s (%s)", payload.Deployment.Environment, payload.Deployment.Ref), raw)

	// GitHub deploys go to a separate topic
	if err := s.producer.Publish(kafka.TopicDeployDetected, alert.Service, "webhook", alert); err != nil {
		s.log.Warn("kafka publish failed", zap.Error(err))
	}
	return alert, nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func (s *WebhookService) buildAlert(source models.AlertSource, service string, severity models.Severity, symptom, summary string, raw json.RawMessage) *models.Alert {
	return &models.Alert{
		ID:         uuid.New(),
		Source:     source,
		Service:    service,
		Severity:   severity,
		Symptom:    symptom,
		Summary:    summary,
		RawPayload: raw,
		ReceivedAt: time.Now().UTC(),
	}
}

func (s *WebhookService) publish(alert *models.Alert) {
	if err := s.producer.Publish(kafka.TopicAlertReceived, alert.Service, "webhook", alert); err != nil {
		s.log.Warn("kafka publish failed", zap.Error(err), zap.String("service", alert.Service))
	}
}

func normalizeSeverity(raw string) models.Severity {
	switch raw {
	case "critical", "fatal", "emergency":
		return models.SeverityCritical
	case "high", "error":
		return models.SeverityHigh
	case "warning", "warn", "medium":
		return models.SeverityMedium
	default:
		return models.SeverityLow
	}
}
