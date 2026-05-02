package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/signalroom/api/internal/models"
)

// Repository defines the database operations needed by services.
type Repository interface {
	CreateIncident(ctx context.Context, inc *models.Incident) error
	GetIncident(ctx context.Context, id uuid.UUID) (*models.Incident, error)
	GetIncidentBySlug(ctx context.Context, slug string) (*models.Incident, error)
	ListIncidents(ctx context.Context, f models.ListIncidentsFilter) ([]*models.Incident, error)
	UpdateIncident(ctx context.Context, id uuid.UUID, req models.UpdateIncidentRequest) (*models.Incident, error)
	UpdateIncidentSummary(ctx context.Context, id uuid.UUID, summary string) error
	AddIncidentUpdate(ctx context.Context, u *models.IncidentUpdate) error
	GetIncidentUpdates(ctx context.Context, incidentID uuid.UUID) ([]*models.IncidentUpdate, error)
	GetPublicUpdates(ctx context.Context, slug string) ([]*models.IncidentUpdate, error)
	AddResponder(ctx context.Context, r *models.Responder) error
	RemoveResponder(ctx context.Context, incidentID, userID uuid.UUID) error
	GetResponders(ctx context.Context, incidentID uuid.UUID) ([]*models.Responder, error)
	CreateOnCall(ctx context.Context, s *models.OnCallSchedule) error
	GetCurrentOnCall(ctx context.Context, serviceName string) (*models.OnCallSchedule, error)
}

// Messenger defines the messaging operations (Kafka).
type Messenger interface {
	Publish(topic, key, source string, payload any) error
}

// Coordinator defines the coordination operations (etcd).
type Coordinator interface {
	MarkIncidentActive(ctx context.Context, id, title, severity string) error
	ClearActiveIncident(ctx context.Context, id string) error
}
