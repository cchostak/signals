package ai

import (
	"context"

	"github.com/signalroom/api/internal/models"
)

// Provider defines the interface for generating AI content.
type Provider interface {
	SummarizeTimeline(ctx context.Context, incident *models.Incident, updates []models.IncidentUpdate) (string, error)
}

// MockProvider returns a static summary for testing/local dev.
type MockProvider struct{}

func (p *MockProvider) SummarizeTimeline(ctx context.Context, incident *models.Incident, updates []models.IncidentUpdate) (string, error) {
	return "This is an AI-generated summary of the incident. It looks like the checkout service was experiencing 5xx errors due to a misconfigured environment variable in the latest deploy. The team rolled back the change and service was restored.", nil
}
