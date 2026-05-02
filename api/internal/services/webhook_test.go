package services

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/models"
)

func TestWebhookService_IngestPrometheus(t *testing.T) {
	msgr := new(MockMessenger)
	log := zap.NewNop()
	svc := NewWebhookService(msgr, log)

	payload := `{
		"alerts": [
			{
				"status": "firing",
				"labels": {
					"alertname": "HighLatency",
					"service": "checkout",
					"severity": "critical"
				},
				"annotations": {
					"summary": "Latency is high",
					"description": "99th percentile is above 500ms"
				}
			}
		]
	}`

	msgr.On("Publish", mock.Anything, "checkout", "webhook", mock.Anything).Return(nil)

	alerts, err := svc.IngestPrometheus(json.RawMessage(payload))

	assert.NoError(t, err)
	assert.Len(t, alerts, 1)
	assert.Equal(t, models.AlertSourcePrometheus, alerts[0].Source)
	assert.Equal(t, "checkout", alerts[0].Service)
	assert.Equal(t, models.SeverityCritical, alerts[0].Severity)
	msgr.AssertExpectations(t)
}

func TestWebhookService_IngestSentry(t *testing.T) {
	msgr := new(MockMessenger)
	log := zap.NewNop()
	svc := NewWebhookService(msgr, log)

	payload := `{
		"action": "created",
		"data": {
			"issue": {
				"title": "DivisionByZero",
				"level": "error",
				"project": {
					"name": "api"
				}
			}
		}
	}`

	msgr.On("Publish", mock.Anything, "api", "webhook", mock.Anything).Return(nil)

	alert, err := svc.IngestSentry(json.RawMessage(payload))

	assert.NoError(t, err)
	assert.NotNil(t, alert)
	assert.Equal(t, models.AlertSourceSentry, alert.Source)
	assert.Equal(t, "api", alert.Service)
	assert.Equal(t, models.SeverityHigh, alert.Severity)
	msgr.AssertExpectations(t)
}
