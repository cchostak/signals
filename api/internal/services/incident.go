package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/kafka"
	"github.com/signalroom/api/internal/models"
	"github.com/signalroom/api/internal/notifications"
	"github.com/signalroom/api/internal/ai"
)

// IncidentService defines the business logic for incident management.
type IncidentService interface {
	Create(ctx context.Context, req models.CreateIncidentRequest) (*models.Incident, error)
	Get(ctx context.Context, id uuid.UUID) (*models.Incident, error)
	List(ctx context.Context, f models.ListIncidentsFilter) ([]*models.Incident, error)
	Update(ctx context.Context, id uuid.UUID, req models.UpdateIncidentRequest) (*models.Incident, error)
	AddUpdate(ctx context.Context, incidentID uuid.UUID, req models.AddUpdateRequest, authorID uuid.UUID, authorName string) (*models.IncidentUpdate, error)
	AddResponder(ctx context.Context, incidentID uuid.UUID, req models.AddResponderRequest) (*models.Responder, error)
	RemoveResponder(ctx context.Context, incidentID, userID uuid.UUID) error
	GetPublicUpdates(ctx context.Context, slug string) ([]*models.IncidentUpdate, *models.Incident, error)
	GenerateSummary(ctx context.Context, id uuid.UUID) (string, error)
}

type incidentService struct {
	repo       Repository
	messenger  Messenger
	coord      Coordinator
	notifier   notifications.Notifier
	ai         ai.Provider
	log        *zap.Logger
}

func NewIncidentService(repo Repository, messenger Messenger, coord Coordinator, notifier notifications.Notifier, ai ai.Provider, log *zap.Logger) IncidentService {
	return &incidentService{
		repo:       repo,
		messenger:  messenger,
		coord:      coord,
		notifier:   notifier,
		ai:         ai,
		log:        log,
	}
}

// Create declares a new incident, persists it, publishes to Kafka, and marks it active in etcd.
func (s *incidentService) Create(ctx context.Context, req models.CreateIncidentRequest) (*models.Incident, error) {
	inc := &models.Incident{
		ID:          uuid.New(),
		Title:       req.Title,
		Severity:    req.Severity,
		Status:      models.StatusOpen,
		ServiceName: req.ServiceName,
		Slug:        generateSlug(req.ServiceName, req.Title),
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	if err := s.repo.CreateIncident(ctx, inc); err != nil {
		return nil, fmt.Errorf("create incident: %w", err)
	}

	// Publish to Kafka
	if err := s.messenger.Publish(kafka.TopicIncidentCreated, inc.ID.String(), "api", inc); err != nil {
		s.log.Warn("kafka publish failed", zap.Error(err), zap.String("topic", kafka.TopicIncidentCreated))
	}

	// Mark active in etcd
	if err := s.coord.MarkIncidentActive(ctx, inc.ID.String(), inc.Title, string(inc.Severity)); err != nil {
		s.log.Warn("etcd mark active failed", zap.Error(err))
	}

	// Notify external services
	if s.notifier != nil {
		go func() {
			if err := s.notifier.NotifyIncidentCreated(context.Background(), inc); err != nil {
				s.log.Warn("notification failed", zap.Error(err))
			}
		}()
	}

	s.log.Info("incident created", zap.String("id", inc.ID.String()), zap.String("service", inc.ServiceName))
	return inc, nil
}

// Get returns an incident with its timeline and responders.
func (s *incidentService) Get(ctx context.Context, id uuid.UUID) (*models.Incident, error) {
	inc, err := s.repo.GetIncident(ctx, id)
	if err != nil {
		return nil, err
	}
	if inc == nil {
		return nil, nil
	}

	updates, err := s.repo.GetIncidentUpdates(ctx, id)
	if err != nil {
		return nil, err
	}
	responders, err := s.repo.GetResponders(ctx, id)
	if err != nil {
		return nil, err
	}

	for _, u := range updates {
		inc.Updates = append(inc.Updates, *u)
	}
	for _, r := range responders {
		inc.Responders = append(inc.Responders, *r)
	}
	return inc, nil
}

// List returns incidents matching the given filter.
func (s *incidentService) List(ctx context.Context, f models.ListIncidentsFilter) ([]*models.Incident, error) {
	return s.repo.ListIncidents(ctx, f)
}

// Update patches incident fields and emits an event.
func (s *incidentService) Update(ctx context.Context, id uuid.UUID, req models.UpdateIncidentRequest) (*models.Incident, error) {
	inc, err := s.repo.UpdateIncident(ctx, id, req)
	if err != nil {
		return nil, err
	}
	if inc == nil {
		return nil, nil
	}

	topic := kafka.TopicIncidentUpdated
	if req.Status != nil && *req.Status == models.StatusResolved {
		topic = kafka.TopicIncidentResolved
		s.coord.ClearActiveIncident(ctx, id.String()) //nolint:errcheck
	}

	s.messenger.Publish(topic, id.String(), "api", inc) //nolint:errcheck

	// Notify on resolution
	if topic == kafka.TopicIncidentResolved && s.notifier != nil {
		go func() {
			if err := s.notifier.NotifyIncidentResolved(context.Background(), inc); err != nil {
				s.log.Warn("notification failed", zap.Error(err))
			}
		}()
	}

	return inc, nil
}

// AddUpdate appends a timeline entry and publishes it.
func (s *incidentService) AddUpdate(ctx context.Context, incidentID uuid.UUID, req models.AddUpdateRequest, authorID uuid.UUID, authorName string) (*models.IncidentUpdate, error) {
	if req.Kind == "" {
		req.Kind = models.UpdateKindNote
	}
	if req.Visibility == "" {
		req.Visibility = models.VisibilityInternal
	}

	u := &models.IncidentUpdate{
		ID:         uuid.New(),
		IncidentID: incidentID,
		AuthorID:   authorID,
		AuthorName: authorName,
		Body:       req.Body,
		Kind:       req.Kind,
		Visibility: req.Visibility,
		Timestamp:  time.Now().UTC(),
	}

	if err := s.repo.AddIncidentUpdate(ctx, u); err != nil {
		return nil, fmt.Errorf("add update: %w", err)
	}

	s.messenger.Publish(kafka.TopicIncidentUpdated, incidentID.String(), "api", u) //nolint:errcheck
	return u, nil
}

// AddResponder assigns a responder and publishes the event.
func (s *incidentService) AddResponder(ctx context.Context, incidentID uuid.UUID, req models.AddResponderRequest) (*models.Responder, error) {
	if req.Role == "" {
		req.Role = "support"
	}
	r := &models.Responder{
		ID:         uuid.New(),
		IncidentID: incidentID,
		UserID:     req.UserID,
		Name:       req.Name,
		Email:      req.Email,
		Role:       req.Role,
		JoinedAt:   time.Now().UTC(),
	}
	if err := s.repo.AddResponder(ctx, r); err != nil {
		return nil, err
	}
	s.messenger.Publish(kafka.TopicResponderJoined, incidentID.String(), "api", r) //nolint:errcheck
	return r, nil
}

// RemoveResponder removes a responder and publishes the event.
func (s *incidentService) RemoveResponder(ctx context.Context, incidentID, userID uuid.UUID) error {
	if err := s.repo.RemoveResponder(ctx, incidentID, userID); err != nil {
		return err
	}
	s.messenger.Publish(kafka.TopicResponderLeft, incidentID.String(), "api", map[string]string{ //nolint:errcheck
		"incident_id": incidentID.String(),
		"user_id":     userID.String(),
	})
	return nil
}

// GetPublicUpdates returns public status page entries for a given slug.
func (s *incidentService) GetPublicUpdates(ctx context.Context, slug string) ([]*models.IncidentUpdate, *models.Incident, error) {
	inc, err := s.repo.GetIncidentBySlug(ctx, slug)
	if err != nil {
		return nil, nil, err
	}
	if inc == nil {
		return nil, nil, nil
	}
	updates, err := s.repo.GetPublicUpdates(ctx, slug)
	return updates, inc, err
}

// GenerateSummary uses AI to summarize the incident timeline and persists it.
func (s *incidentService) GenerateSummary(ctx context.Context, id uuid.UUID) (string, error) {
	inc, err := s.Get(ctx, id)
	if err != nil {
		return "", err
	}
	if inc == nil {
		return "", fmt.Errorf("incident not found")
	}

	summary, err := s.ai.SummarizeTimeline(ctx, inc, inc.Updates)
	if err != nil {
		return "", fmt.Errorf("ai summary failed: %w", err)
	}

	if err := s.repo.UpdateIncidentSummary(ctx, id, summary); err != nil {
		return "", fmt.Errorf("persist summary failed: %w", err)
	}

	s.log.Info("ai summary generated", zap.String("id", id.String()))
	return summary, nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func generateSlug(service, title string) string {
	combined := strings.ToLower(service + "-" + title)
	var slug strings.Builder
	for _, r := range combined {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			slug.WriteRune(r)
		} else if r == ' ' || r == '-' || r == '_' {
			slug.WriteRune('-')
		}
	}
	s := slug.String()
	// Append short ID for uniqueness
	return s + "-" + uuid.New().String()[:8]
}
