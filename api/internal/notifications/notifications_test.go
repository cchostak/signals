package notifications

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/signalroom/api/internal/models"
)

func TestSlackNotifier_NotifyIncidentCreated(t *testing.T) {
	var receivedPayload map[string]interface{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&receivedPayload)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	n := NewSlackNotifier(server.URL)
	inc := &models.Incident{
		ID:          uuid.New(),
		Title:       "Test Incident",
		Severity:    models.SeverityHigh,
		ServiceName: "web",
	}

	err := n.NotifyIncidentCreated(context.Background(), inc)

	assert.NoError(t, err)
	assert.Contains(t, receivedPayload["text"], "Test Incident")
	assert.Contains(t, receivedPayload["text"], "web")
}

func TestDiscordNotifier_NotifyIncidentCreated(t *testing.T) {
	var receivedPayload map[string]interface{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&receivedPayload)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	n := NewDiscordNotifier(server.URL)
	inc := &models.Incident{
		ID:          uuid.New(),
		Title:       "Test Incident",
		Severity:    models.SeverityHigh,
		ServiceName: "api",
	}

	err := n.NotifyIncidentCreated(context.Background(), inc)

	assert.NoError(t, err)
	assert.Contains(t, receivedPayload["content"], "Test Incident")
	assert.Contains(t, receivedPayload["content"], "api")
}

func TestMultiNotifier(t *testing.T) {
	mock1 := &mockNotifier{}
	mock2 := &mockNotifier{}
	m := NewMultiNotifier(mock1, mock2)

	inc := &models.Incident{ID: uuid.New(), Title: "Multi"}
	err := m.NotifyIncidentCreated(context.Background(), inc)

	assert.NoError(t, err)
	assert.True(t, mock1.called)
	assert.True(t, mock2.called)
}

type mockNotifier struct {
	called bool
}

func (m *mockNotifier) NotifyIncidentCreated(ctx context.Context, inc *models.Incident) error {
	m.called = true
	return nil
}
func (m *mockNotifier) NotifyIncidentResolved(ctx context.Context, inc *models.Incident) error {
	m.called = true
	return nil
}
