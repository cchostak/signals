package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/signalroom/api/internal/models"
)

type SlackNotifier struct {
	webhookURL string
	client     *http.Client
}

func NewSlackNotifier(webhookURL string) *SlackNotifier {
	return &SlackNotifier{
		webhookURL: webhookURL,
		client:     &http.Client{Timeout: 5 * time.Second},
	}
}

func (s *SlackNotifier) NotifyIncidentCreated(ctx context.Context, inc *models.Incident) error {
	if s.webhookURL == "" {
		return nil
	}

	payload := map[string]interface{}{
		"text": fmt.Sprintf("🚨 *New Incident Created: %s*\n*Severity:* %s\n*Service:* %s\n*View Incident:* http://localhost:3000/incidents/%s",
			inc.Title, inc.Severity, inc.ServiceName, inc.ID),
	}

	return s.send(ctx, payload)
}

func (s *SlackNotifier) NotifyIncidentResolved(ctx context.Context, inc *models.Incident) error {
	if s.webhookURL == "" {
		return nil
	}

	payload := map[string]interface{}{
		"text": fmt.Sprintf("✅ *Incident Resolved: %s*\n*Service:* %s", inc.Title, inc.ServiceName),
	}

	return s.send(ctx, payload)
}

func (s *SlackNotifier) send(ctx context.Context, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.webhookURL, bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("slack status code: %d", resp.StatusCode)
	}

	return nil
}
