package services

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/models"
)

func TestOnCallService_GetCurrent(t *testing.T) {
	repo := new(MockRepo)
	log := zap.NewNop()
	svc := NewOnCallService(repo, log)

	serviceName := "checkout"
	expected := &models.OnCallSchedule{
		ID:          uuid.New(),
		ServiceName: serviceName,
		UserName:    "Alice",
		StartTime:   time.Now().Add(-1 * time.Hour),
		EndTime:     time.Now().Add(1 * time.Hour),
	}

	repo.On("GetCurrentOnCall", mock.Anything, serviceName).Return(expected, nil)

	res, err := svc.GetCurrent(context.Background(), serviceName)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "Alice", res.UserName)
	repo.AssertExpectations(t)
}

func TestOnCallService_Create(t *testing.T) {
	repo := new(MockRepo)
	log := zap.NewNop()
	svc := NewOnCallService(repo, log)

	req := models.CreateOnCallRequest{
		ServiceName: "checkout",
		UserID:      uuid.New(),
		UserName:    "Bob",
		UserEmail:   "bob@example.com",
		StartTime:   time.Now(),
		EndTime:     time.Now().Add(8 * time.Hour),
	}

	repo.On("CreateOnCall", mock.Anything, mock.AnythingOfType("*models.OnCallSchedule")).Return(nil)

	res, err := svc.Create(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "Bob", res.UserName)
	repo.AssertExpectations(t)
}
