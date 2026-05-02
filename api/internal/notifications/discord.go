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

type DiscordNotifier struct {
	webhookURL string
	client     *http.Client
}

func NewDiscordNotifier(webhookURL string) *DiscordNotifier {
	return &DiscordNotifier{
		webhookURL: webhookURL,
		client:     &http.Client{Timeout: 5 * time.Second},
	}
}

func (d *DiscordNotifier) NotifyIncidentCreated(ctx context.Context, inc *models.Incident) error {
	if d.webhookURL == "" {
		return nil
	}

	payload := map[string]interface{}{
		"content": fmt.Sprintf("🚨 **New Incident Created: %s**\n**Severity:** %s\n**Service:** %s\n[View Incident](http://localhost:3000/incidents/%s)",
			inc.Title, inc.Severity, inc.ServiceName, inc.ID),
	}

	return d.send(ctx, payload)
}

func (d *DiscordNotifier) NotifyIncidentResolved(ctx context.Context, inc *models.Incident) error {
	if d.webhookURL == "" {
		return nil
	}

	payload := map[string]interface{}{
		"content": fmt.Sprintf("✅ **Incident Resolved: %s**\n**Service:** %s", inc.Title, inc.ServiceName),
	}

	return d.send(ctx, payload)
}

func (d *DiscordNotifier) send(ctx context.Context, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", d.webhookURL, bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("discord status code: %d", resp.StatusCode)
	}

	return nil
}
