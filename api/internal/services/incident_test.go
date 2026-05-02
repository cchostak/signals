package services

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/models"
)

// Mocks
type MockRepo struct{ mock.Mock }
func (m *MockRepo) CreateIncident(ctx context.Context, inc *models.Incident) error {
	return m.Called(ctx, inc).Error(0)
}
func (m *MockRepo) GetIncident(ctx context.Context, id uuid.UUID) (*models.Incident, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*models.Incident), args.Error(1)
}
func (m *MockRepo) GetIncidentBySlug(ctx context.Context, slug string) (*models.Incident, error) {
	args := m.Called(ctx, slug)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*models.Incident), args.Error(1)
}
func (m *MockRepo) ListIncidents(ctx context.Context, f models.ListIncidentsFilter) ([]*models.Incident, error) {
	args := m.Called(ctx, f)
	return args.Get(0).([]*models.Incident), args.Error(1)
}
func (m *MockRepo) UpdateIncident(ctx context.Context, id uuid.UUID, req models.UpdateIncidentRequest) (*models.Incident, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*models.Incident), args.Error(1)
}
func (m *MockRepo) UpdateIncidentSummary(ctx context.Context, id uuid.UUID, summary string) error {
	return m.Called(ctx, id, summary).Error(0)
}
func (m *MockRepo) AddIncidentUpdate(ctx context.Context, u *models.IncidentUpdate) error {
	return m.Called(ctx, u).Error(0)
}
func (m *MockRepo) GetIncidentUpdates(ctx context.Context, id uuid.UUID) ([]*models.IncidentUpdate, error) {
	args := m.Called(ctx, id)
	return args.Get(0).([]*models.IncidentUpdate), args.Error(1)
}
func (m *MockRepo) GetPublicUpdates(ctx context.Context, slug string) ([]*models.IncidentUpdate, error) {
	args := m.Called(ctx, slug)
	return args.Get(0).([]*models.IncidentUpdate), args.Error(1)
}
func (m *MockRepo) AddResponder(ctx context.Context, r *models.Responder) error {
	return m.Called(ctx, r).Error(0)
}
func (m *MockRepo) RemoveResponder(ctx context.Context, incidentID, userID uuid.UUID) error {
	return m.Called(ctx, incidentID, userID).Error(0)
}
func (m *MockRepo) GetResponders(ctx context.Context, id uuid.UUID) ([]*models.Responder, error) {
	args := m.Called(ctx, id)
	return args.Get(0).([]*models.Responder), args.Error(1)
}
func (m *MockRepo) CreateOnCall(ctx context.Context, s *models.OnCallSchedule) error {
	return m.Called(ctx, s).Error(0)
}
func (m *MockRepo) GetCurrentOnCall(ctx context.Context, svc string) (*models.OnCallSchedule, error) {
	args := m.Called(ctx, svc)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*models.OnCallSchedule), args.Error(1)
}

type MockMessenger struct{ mock.Mock }
func (m *MockMessenger) Publish(topic, key, source string, payload any) error {
	return m.Called(topic, key, source, payload).Error(0)
}

type MockCoord struct{ mock.Mock }
func (m *MockCoord) MarkIncidentActive(ctx context.Context, id, title, severity string) error {
	return m.Called(ctx, id, title, severity).Error(0)
}
func (m *MockCoord) ClearActiveIncident(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}

type MockNotifier struct{ mock.Mock }
func (m *MockNotifier) NotifyIncidentCreated(ctx context.Context, inc *models.Incident) error {
	return m.Called(ctx, inc).Error(0)
}
func (m *MockNotifier) NotifyIncidentResolved(ctx context.Context, inc *models.Incident) error {
	return m.Called(ctx, inc).Error(0)
}

type MockAI struct{ mock.Mock }
func (m *MockAI) SummarizeTimeline(ctx context.Context, inc *models.Incident, updates []models.IncidentUpdate) (string, error) {
	args := m.Called(ctx, inc, updates)
	return args.String(0), args.Error(1)
}

func TestIncidentService_Create(t *testing.T) {
	repo := new(MockRepo)
	msgr := new(MockMessenger)
	coord := new(MockCoord)
	log := zap.NewNop()

	svc := NewIncidentService(repo, msgr, coord, nil, nil, log)

	req := models.CreateIncidentRequest{
		Title:       "API Failure",
		Severity:    models.SeverityCritical,
		ServiceName: "checkout",
	}

	repo.On("CreateIncident", mock.Anything, mock.AnythingOfType("*models.Incident")).Return(nil)
	msgr.On("Publish", mock.Anything, mock.Anything, "api", mock.Anything).Return(nil)
	coord.On("MarkIncidentActive", mock.Anything, mock.Anything, req.Title, string(req.Severity)).Return(nil)

	inc, err := svc.Create(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, inc)
	assert.Equal(t, req.Title, inc.Title)
	assert.Equal(t, models.StatusOpen, inc.Status)
	
	repo.AssertExpectations(t)
	msgr.AssertExpectations(t)
	coord.AssertExpectations(t)
}

func TestIncidentService_GenerateSummary(t *testing.T) {
	repo := new(MockRepo)
	aiProvider := new(MockAI)
	log := zap.NewNop()

	svc := NewIncidentService(repo, nil, nil, nil, aiProvider, log)

	id := uuid.New()
	inc := &models.Incident{ID: id, Title: "Outage"}
	updates := []*models.IncidentUpdate{{Body: "Broken"}, {Body: "Fixed"}}

	repo.On("GetIncident", mock.Anything, id).Return(inc, nil)
	repo.On("GetIncidentUpdates", mock.Anything, id).Return(updates, nil)
	repo.On("GetResponders", mock.Anything, id).Return([]*models.Responder{}, nil)
	
	aiProvider.On("SummarizeTimeline", mock.Anything, inc, mock.Anything).Return("Summary text", nil)
	repo.On("UpdateIncidentSummary", mock.Anything, id, "Summary text").Return(nil)

	summary, err := svc.GenerateSummary(context.Background(), id)

	assert.NoError(t, err)
	assert.Equal(t, "Summary text", summary)
	
	repo.AssertExpectations(t)
	aiProvider.AssertExpectations(t)
}
