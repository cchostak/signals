package services

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/models"
)

// OnCallService defines the business logic for on-call management.
type OnCallService interface {
	Create(ctx context.Context, req models.CreateOnCallRequest) (*models.OnCallSchedule, error)
	GetCurrent(ctx context.Context, serviceName string) (*models.OnCallSchedule, error)
}

type onCallService struct {
	repo Repository
	log  *zap.Logger
}

func NewOnCallService(repo Repository, log *zap.Logger) OnCallService {
	return &onCallService{
		repo: repo,
		log:  log,
	}
}

func (s *onCallService) Create(ctx context.Context, req models.CreateOnCallRequest) (*models.OnCallSchedule, error) {
	sched := &models.OnCallSchedule{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		UserID:      req.UserID,
		UserName:    req.UserName,
		UserEmail:   req.UserEmail,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
	}

	if err := s.repo.CreateOnCall(ctx, sched); err != nil {
		return nil, err
	}

	s.log.Info("on-call schedule created", zap.String("service", req.ServiceName), zap.String("user", req.UserName))
	return sched, nil
}

func (s *onCallService) GetCurrent(ctx context.Context, serviceName string) (*models.OnCallSchedule, error) {
	return s.repo.GetCurrentOnCall(ctx, serviceName)
}
