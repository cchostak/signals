package db

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/signalroom/api/internal/models"
)

// Queries wraps the pgxpool and provides typed query methods.
// This is a hand-written query layer — swap for sqlc if you prefer codegen.
type Queries struct {
	pool *pgxpool.Pool
}

func NewQueries(pool *pgxpool.Pool) *Queries {
	return &Queries{pool: pool}
}

// ─── Incidents ───────────────────────────────────────────────────────────────

func (q *Queries) CreateIncident(ctx context.Context, inc *models.Incident) error {
	const sql = `
		INSERT INTO incidents (id, title, severity, status, service_name, slug, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := q.pool.Exec(ctx, sql,
		inc.ID, inc.Title, inc.Severity, inc.Status,
		inc.ServiceName, inc.Slug, inc.CreatedAt, inc.UpdatedAt,
	)
	return err
}

func (q *Queries) GetIncident(ctx context.Context, id uuid.UUID) (*models.Incident, error) {
	const sql = `
		SELECT id, title, severity, status, service_name, slug,
		       created_at, updated_at, resolved_at, summary, ai_generated_at
		FROM incidents WHERE id = $1
	`
	row := q.pool.QueryRow(ctx, sql, id)
	return scanIncident(row)
}

func (q *Queries) GetIncidentBySlug(ctx context.Context, slug string) (*models.Incident, error) {
	const sql = `
		SELECT id, title, severity, status, service_name, slug,
		       created_at, updated_at, resolved_at, summary, ai_generated_at
		FROM incidents WHERE slug = $1
	`
	row := q.pool.QueryRow(ctx, sql, slug)
	return scanIncident(row)
}

func (q *Queries) ListIncidents(ctx context.Context, f models.ListIncidentsFilter) ([]*models.Incident, error) {
	where := []string{"1=1"}
	args := []any{}
	i := 1

	if f.Status != nil {
		where = append(where, fmt.Sprintf("status = $%d", i))
		args = append(args, *f.Status)
		i++
	}
	if f.Severity != nil {
		where = append(where, fmt.Sprintf("severity = $%d", i))
		args = append(args, *f.Severity)
		i++
	}
	if f.ServiceName != nil {
		where = append(where, fmt.Sprintf("service_name ILIKE $%d", i))
		args = append(args, "%"+*f.ServiceName+"%")
		i++
	}

	limit := 50
	if f.Limit > 0 && f.Limit <= 200 {
		limit = f.Limit
	}

	sql := fmt.Sprintf(`
		SELECT id, title, severity, status, service_name, slug, created_at, updated_at, resolved_at, summary, ai_generated_at
		FROM incidents
		WHERE %s
		ORDER BY created_at DESC
		LIMIT %d OFFSET %d
	`, strings.Join(where, " AND "), limit, f.Offset)

	rows, err := q.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var incidents []*models.Incident
	for rows.Next() {
		inc, err := scanIncident(rows)
		if err != nil {
			return nil, err
		}
		incidents = append(incidents, inc)
	}
	return incidents, rows.Err()
}

func (q *Queries) UpdateIncident(ctx context.Context, id uuid.UUID, req models.UpdateIncidentRequest) (*models.Incident, error) {
	sets := []string{"updated_at = NOW()"}
	args := []any{}
	i := 1

	if req.Severity != nil {
		sets = append(sets, fmt.Sprintf("severity = $%d", i))
		args = append(args, *req.Severity)
		i++
	}
	if req.Status != nil {
		sets = append(sets, fmt.Sprintf("status = $%d", i))
		args = append(args, *req.Status)
		i++
		if *req.Status == models.StatusResolved {
			sets = append(sets, fmt.Sprintf("resolved_at = $%d", i))
			args = append(args, time.Now())
			i++
		}
	}
	if req.Title != nil {
		sets = append(sets, fmt.Sprintf("title = $%d", i))
		args = append(args, *req.Title)
		i++
	}

	args = append(args, id)
	sql := fmt.Sprintf(`
		UPDATE incidents SET %s WHERE id = $%d
		RETURNING id, title, severity, status, service_name, slug, created_at, updated_at, resolved_at, summary, ai_generated_at
	`, strings.Join(sets, ", "), i)

	row := q.pool.QueryRow(ctx, sql, args...)
	return scanIncident(row)
}
func (q *Queries) UpdateIncidentSummary(ctx context.Context, id uuid.UUID, summary string) error {
	const sql = `
		UPDATE incidents 
		SET summary = $1, ai_generated_at = NOW(), updated_at = NOW() 
		WHERE id = $2
	`
	_, err := q.pool.Exec(ctx, sql, summary, id)
	return err
}

// ─── Incident Updates (timeline) ─────────────────────────────────────────────

func (q *Queries) AddIncidentUpdate(ctx context.Context, u *models.IncidentUpdate) error {
	const sql = `
		INSERT INTO incident_updates (id, incident_id, author_id, author_name, body, kind, visibility, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := q.pool.Exec(ctx, sql,
		u.ID, u.IncidentID, u.AuthorID, u.AuthorName,
		u.Body, u.Kind, u.Visibility, u.Timestamp,
	)
	return err
}

func (q *Queries) GetIncidentUpdates(ctx context.Context, incidentID uuid.UUID) ([]*models.IncidentUpdate, error) {
	const sql = `
		SELECT id, incident_id, author_id, author_name, body, kind, visibility, timestamp
		FROM incident_updates
		WHERE incident_id = $1
		ORDER BY timestamp ASC
	`
	rows, err := q.pool.Query(ctx, sql, incidentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var updates []*models.IncidentUpdate
	for rows.Next() {
		u := &models.IncidentUpdate{}
		if err := rows.Scan(&u.ID, &u.IncidentID, &u.AuthorID, &u.AuthorName,
			&u.Body, &u.Kind, &u.Visibility, &u.Timestamp); err != nil {
			return nil, err
		}
		updates = append(updates, u)
	}
	return updates, rows.Err()
}

func (q *Queries) GetPublicUpdates(ctx context.Context, slug string) ([]*models.IncidentUpdate, error) {
	const sql = `
		SELECT u.id, u.incident_id, u.author_id, u.author_name, u.body, u.kind, u.visibility, u.timestamp
		FROM incident_updates u
		JOIN incidents i ON i.id = u.incident_id
		WHERE i.slug = $1 AND u.visibility = 'public'
		ORDER BY u.timestamp ASC
	`
	rows, err := q.pool.Query(ctx, sql, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var updates []*models.IncidentUpdate
	for rows.Next() {
		u := &models.IncidentUpdate{}
		if err := rows.Scan(&u.ID, &u.IncidentID, &u.AuthorID, &u.AuthorName,
			&u.Body, &u.Kind, &u.Visibility, &u.Timestamp); err != nil {
			return nil, err
		}
		updates = append(updates, u)
	}
	return updates, rows.Err()
}

// ─── Responders ───────────────────────────────────────────────────────────────

func (q *Queries) AddResponder(ctx context.Context, r *models.Responder) error {
	const sql = `
		INSERT INTO responders (id, incident_id, user_id, name, email, role, joined_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (incident_id, user_id) DO NOTHING
	`
	_, err := q.pool.Exec(ctx, sql, r.ID, r.IncidentID, r.UserID, r.Name, r.Email, r.Role, r.JoinedAt)
	return err
}

func (q *Queries) RemoveResponder(ctx context.Context, incidentID, userID uuid.UUID) error {
	const sql = `DELETE FROM responders WHERE incident_id = $1 AND user_id = $2`
	_, err := q.pool.Exec(ctx, sql, incidentID, userID)
	return err
}

func (q *Queries) GetResponders(ctx context.Context, incidentID uuid.UUID) ([]*models.Responder, error) {
	const sql = `
		SELECT id, incident_id, user_id, name, email, role, joined_at
		FROM responders WHERE incident_id = $1 ORDER BY joined_at ASC
	`
	rows, err := q.pool.Query(ctx, sql, incidentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var responders []*models.Responder
	for rows.Next() {
		r := &models.Responder{}
		if err := rows.Scan(&r.ID, &r.IncidentID, &r.UserID, &r.Name, &r.Email, &r.Role, &r.JoinedAt); err != nil {
			return nil, err
		}
		responders = append(responders, r)
	}
	return responders, rows.Err()
}

// ─── Alerts ───────────────────────────────────────────────────────────────────

func (q *Queries) SaveAlert(ctx context.Context, a *models.Alert) error {
	const sql = `
		INSERT INTO alerts (id, source, service, severity, symptom, summary, raw_payload, received_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := q.pool.Exec(ctx, sql,
		a.ID, a.Source, a.Service, a.Severity,
		a.Symptom, a.Summary, a.RawPayload, a.ReceivedAt,
	)
	return err
}

// ─── On-Call ──────────────────────────────────────────────────────────────────

func (q *Queries) CreateOnCall(ctx context.Context, s *models.OnCallSchedule) error {
	const sql = `
		INSERT INTO on_call_schedules (id, service_name, user_id, user_name, user_email, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := q.pool.Exec(ctx, sql,
		s.ID, s.ServiceName, s.UserID, s.UserName, s.UserEmail, s.StartTime, s.EndTime,
	)
	return err
}

func (q *Queries) GetCurrentOnCall(ctx context.Context, serviceName string) (*models.OnCallSchedule, error) {
	const sql = `
		SELECT id, service_name, user_id, user_name, user_email, start_time, end_time
		FROM on_call_schedules
		WHERE service_name = $1 AND NOW() BETWEEN start_time AND end_time
		ORDER BY created_at DESC
		LIMIT 1
	`
	row := q.pool.QueryRow(ctx, sql, serviceName)
	s := &models.OnCallSchedule{}
	err := row.Scan(&s.ID, &s.ServiceName, &s.UserID, &s.UserName, &s.UserEmail, &s.StartTime, &s.EndTime)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return s, nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

type scannable interface {
	Scan(dest ...any) error
}

func scanIncident(row scannable) (*models.Incident, error) {
	inc := &models.Incident{}
	err := row.Scan(
		&inc.ID, &inc.Title, &inc.Severity, &inc.Status,
		&inc.ServiceName, &inc.Slug, &inc.CreatedAt, &inc.UpdatedAt, &inc.ResolvedAt,
		&inc.Summary, &inc.AIGeneratedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return inc, nil
}
