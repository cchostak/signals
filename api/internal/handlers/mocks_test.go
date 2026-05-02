package handlers

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/signalroom/api/internal/models"
)

type MockIncidentService struct {
	mock.Mock
}

func (m *MockIncidentService) Create(ctx context.Context, req models.CreateIncidentRequest) (*models.Incident, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*models.Incident), args.Error(1)
}

func (m *MockIncidentService) Get(ctx context.Context, id uuid.UUID) (*models.Incident, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*models.Incident), args.Error(1)
}

func (m *MockIncidentService) List(ctx context.Context, f models.ListIncidentsFilter) ([]*models.Incident, error) {
	args := m.Called(ctx, f)
	return args.Get(0).([]*models.Incident), args.Error(1)
}

func (m *MockIncidentService) Update(ctx context.Context, id uuid.UUID, req models.UpdateIncidentRequest) (*models.Incident, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*models.Incident), args.Error(1)
}

func (m *MockIncidentService) AddUpdate(ctx context.Context, incidentID uuid.UUID, req models.AddUpdateRequest, authorID uuid.UUID, authorName string) (*models.IncidentUpdate, error) {
	args := m.Called(ctx, incidentID, req, authorID, authorName)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*models.IncidentUpdate), args.Error(1)
}

func (m *MockIncidentService) AddResponder(ctx context.Context, incidentID uuid.UUID, req models.AddResponderRequest) (*models.Responder, error) {
	args := m.Called(ctx, incidentID, req)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*models.Responder), args.Error(1)
}

func (m *MockIncidentService) RemoveResponder(ctx context.Context, incidentID, userID uuid.UUID) error {
	return m.Called(ctx, incidentID, userID).Error(0)
}

func (m *MockIncidentService) GenerateSummary(ctx context.Context, id uuid.UUID) (string, error) {
	args := m.Called(ctx, id)
	return args.String(0), args.Error(1)
}

func (m *MockIncidentService) GetPublicUpdates(ctx context.Context, slug string) ([]*models.IncidentUpdate, *models.Incident, error) {
	args := m.Called(ctx, slug)
	if args.Get(1) == nil { return nil, nil, args.Error(2) }
	return args.Get(0).([]*models.IncidentUpdate), args.Get(1).(*models.Incident), args.Error(2)
}

