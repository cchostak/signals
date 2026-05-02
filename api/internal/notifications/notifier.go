package notifications

import (
	"context"

	"github.com/signalroom/api/internal/models"
)

// Notifier defines the interface for sending incident-related notifications.
type Notifier interface {
	NotifyIncidentCreated(ctx context.Context, inc *models.Incident) error
	NotifyIncidentResolved(ctx context.Context, inc *models.Incident) error
}

// MultiNotifier aggregates multiple notification channels.
type MultiNotifier struct {
	notifiers []Notifier
}

func NewMultiNotifier(notifiers ...Notifier) *MultiNotifier {
	return &MultiNotifier{notifiers: notifiers}
}

func (m *MultiNotifier) NotifyIncidentCreated(ctx context.Context, inc *models.Incident) error {
	for _, n := range m.notifiers {
		if err := n.NotifyIncidentCreated(ctx, inc); err != nil {
			// Log error but continue with others
			continue
		}
	}
	return nil
}

func (m *MultiNotifier) NotifyIncidentResolved(ctx context.Context, inc *models.Incident) error {
	for _, n := range m.notifiers {
		if err := n.NotifyIncidentResolved(ctx, inc); err != nil {
			continue
		}
	}
	return nil
}
