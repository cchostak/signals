package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ─── Enumerations ────────────────────────────────────────────────────────────

// Severity represents incident severity levels.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
)

func (s Severity) IsValid() bool {
	switch s {
	case SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow:
		return true
	}
	return false
}

// Status represents the lifecycle state of an incident.
type Status string

const (
	StatusOpen         Status = "open"
	StatusInvestigating Status = "investigating"
	StatusResolved     Status = "resolved"
	StatusPostmortem   Status = "postmortem"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusOpen, StatusInvestigating, StatusResolved, StatusPostmortem:
		return true
	}
	return false
}

// UpdateKind classifies a timeline entry.
type UpdateKind string

const (
	UpdateKindNote        UpdateKind = "note"
	UpdateKindStatusChange UpdateKind = "status_change"
	UpdateKindAlert       UpdateKind = "alert"
	UpdateKindDeploy      UpdateKind = "deploy"
	UpdateKindOwnerChange UpdateKind = "owner_change"
)

// Visibility controls whether an update appears on the public status page.
type Visibility string

const (
	VisibilityInternal Visibility = "internal"
	VisibilityPublic   Visibility = "public"
)

// AlertSource identifies the origin of an ingested alert.
type AlertSource string

const (
	AlertSourcePrometheus AlertSource = "prometheus"
	AlertSourceGrafana    AlertSource = "grafana"
	AlertSourceSentry     AlertSource = "sentry"
	AlertSourceGitHub     AlertSource = "github"
	AlertSourceCustom     AlertSource = "custom"
)

// ─── Core Domain Types ───────────────────────────────────────────────────────

// Incident is the primary aggregate representing an active or resolved outage.
type Incident struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Severity    Severity   `json:"severity"`
	Status      Status     `json:"status"`
	ServiceName string     `json:"service_name"`
	Slug        string     `json:"slug"` // used for public status page URL
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
	Summary     *string    `json:"summary,omitempty"`
	AIGeneratedAt *time.Time `json:"ai_generated_at,omitempty"`

	// Relations — populated on full reads
	Responders []Responder      `json:"responders,omitempty"`
	Updates    []IncidentUpdate `json:"updates,omitempty"`
}

// IncidentUpdate is an immutable timeline entry on an incident.
// Kind + Visibility together determine how it is displayed and published.
type IncidentUpdate struct {
	ID         uuid.UUID  `json:"id"`
	IncidentID uuid.UUID  `json:"incident_id"`
	AuthorID   uuid.UUID  `json:"author_id"`
	AuthorName string     `json:"author_name"`
	Body       string     `json:"body"`
	Kind       UpdateKind `json:"kind"`
	Visibility Visibility `json:"visibility"`
	Timestamp  time.Time  `json:"timestamp"`
}

// Responder is a team member currently assigned to an incident.
type Responder struct {
	ID         uuid.UUID `json:"id"`
	IncidentID uuid.UUID `json:"incident_id"`
	UserID     uuid.UUID `json:"user_id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Role       string    `json:"role"` // "lead" | "support"
	JoinedAt   time.Time `json:"joined_at"`
}

// OnCallSchedule represents a shift for a responder.
type OnCallSchedule struct {
	ID          uuid.UUID `json:"id"`
	ServiceName string    `json:"service_name"`
	UserID      uuid.UUID `json:"user_id"`
	UserName    string    `json:"user_name"`
	UserEmail   string    `json:"user_email"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
}

// Alert is the normalized form of any inbound webhook payload.
// Flink reads these from Kafka to perform correlation.
type Alert struct {
	ID         uuid.UUID       `json:"id"`
	Source     AlertSource     `json:"source"`
	Service    string          `json:"service"`
	Severity   Severity        `json:"severity"`
	Symptom    string          `json:"symptom"`    // e.g. "5xx_rate_high"
	Summary    string          `json:"summary"`    // human-readable description
	RawPayload json.RawMessage `json:"raw_payload"` // original webhook body
	ReceivedAt time.Time       `json:"received_at"`

	// Set by Flink after correlation
	IncidentID *uuid.UUID `json:"incident_id,omitempty"`
}

// ─── Kafka Event Envelope ────────────────────────────────────────────────────

// Event is the standard Kafka message envelope for all SignalRoom events.
type Event struct {
	EventID   uuid.UUID       `json:"event_id"`
	EventType string          `json:"event_type"` // e.g. "incident.created"
	OccurredAt time.Time      `json:"occurred_at"`
	Source    string          `json:"source"` // "api" | "flink" | "webhook"
	Payload   json.RawMessage `json:"payload"`
}

// ─── Request / Response DTOs ─────────────────────────────────────────────────

// CreateIncidentRequest is the body for POST /api/v1/incidents.
type CreateIncidentRequest struct {
	Title       string   `json:"title"       binding:"required,min=3,max=200"`
	Severity    Severity `json:"severity"    binding:"required"`
	ServiceName string   `json:"service_name" binding:"required"`
}

// UpdateIncidentRequest is the body for PATCH /api/v1/incidents/:id.
type UpdateIncidentRequest struct {
	Severity *Severity `json:"severity"`
	Status   *Status   `json:"status"`
	Title    *string   `json:"title"`
}

// AddUpdateRequest is the body for POST /api/v1/incidents/:id/updates.
type AddUpdateRequest struct {
	Body       string     `json:"body"       binding:"required,min=1"`
	Kind       UpdateKind `json:"kind"`
	Visibility Visibility `json:"visibility"`
}

// AddResponderRequest is the body for POST /api/v1/incidents/:id/responders.
type AddResponderRequest struct {
	UserID uuid.UUID `json:"user_id" binding:"required"`
	Name   string    `json:"name"    binding:"required"`
	Email  string    `json:"email"   binding:"required,email"`
	Role   string    `json:"role"`
}

// CreateOnCallRequest is the body for POST /api/v1/on-call.
type CreateOnCallRequest struct {
	ServiceName string    `json:"service_name" binding:"required"`
	UserID      uuid.UUID `json:"user_id"      binding:"required"`
	UserName    string    `json:"user_name"    binding:"required"`
	UserEmail   string    `json:"user_email"   binding:"required,email"`
	StartTime   time.Time `json:"start_time"   binding:"required"`
	EndTime     time.Time `json:"end_time"     binding:"required"`
}

// ListIncidentsFilter holds query parameters for GET /api/v1/incidents.
type ListIncidentsFilter struct {
	Status      *Status   `form:"status"`
	Severity    *Severity `form:"severity"`
	ServiceName *string   `form:"service"`
	Limit       int       `form:"limit"`
	Offset      int       `form:"offset"`
}

// ErrorResponse is the standard error JSON payload.
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details any    `json:"details,omitempty"`
}
