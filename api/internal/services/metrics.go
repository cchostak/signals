package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// MetricsRow is the MTTA/MTTR data for a single incident.
type MetricsRow struct {
	IncidentID  string `json:"incident_id"`
	MTTASeconds *int   `json:"mtta_seconds"`
	MTTRSeconds *int   `json:"mttr_seconds"`
	AlertCount  int    `json:"alert_count"`
}

// DashboardStats aggregates system-wide health metrics.
type DashboardStats struct {
	OpenCount        int     `json:"open_count"`
	InvestigatingCount int   `json:"investigating_count"`
	ResolvedToday    int     `json:"resolved_today"`
	CriticalCount    int     `json:"critical_count"`
	AvgMTTASeconds   *int    `json:"avg_mtta_seconds"`
	AvgMTTRSeconds   *int    `json:"avg_mttr_seconds"`
}

// MetricsService exposes aggregated incident metrics for the dashboard.
type MetricsService struct {
	pool *pgxpool.Pool
}

func NewMetricsService(pool *pgxpool.Pool) *MetricsService {
	return &MetricsService{pool: pool}
}

// GetDashboardStats returns system-wide summary statistics.
func (s *MetricsService) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	stats := &DashboardStats{}

	// Status counts
	const statusSQL = `
		SELECT
			COUNT(*) FILTER (WHERE status = 'open')          AS open_count,
			COUNT(*) FILTER (WHERE status = 'investigating') AS investigating_count,
			COUNT(*) FILTER (WHERE status = 'resolved'
			                   AND resolved_at >= NOW() - INTERVAL '24 hours') AS resolved_today,
			COUNT(*) FILTER (WHERE severity = 'critical'
			                   AND status NOT IN ('resolved', 'postmortem')) AS critical_count
		FROM incidents
	`
	row := s.pool.QueryRow(ctx, statusSQL)
	if err := row.Scan(
		&stats.OpenCount,
		&stats.InvestigatingCount,
		&stats.ResolvedToday,
		&stats.CriticalCount,
	); err != nil {
		return nil, fmt.Errorf("status counts: %w", err)
	}

	// Average MTTA/MTTR from Flink-written metrics (last 30 days)
	const metricsSQL = `
		SELECT
			ROUND(AVG(mtta_seconds))::INT AS avg_mtta,
			ROUND(AVG(mttr_seconds))::INT AS avg_mttr
		FROM incident_metrics
		WHERE updated_at >= NOW() - INTERVAL '30 days'
	`
	mRow := s.pool.QueryRow(ctx, metricsSQL)
	var avgMTTA, avgMTTR *int
	if err := mRow.Scan(&avgMTTA, &avgMTTR); err != nil {
		// Not fatal — metrics table may be empty
		avgMTTA, avgMTTR = nil, nil
	}
	stats.AvgMTTASeconds = avgMTTA
	stats.AvgMTTRSeconds = avgMTTR

	return stats, nil
}

// GetIncidentMetrics returns the MTTA/MTTR data for a specific incident.
func (s *MetricsService) GetIncidentMetrics(ctx context.Context, incidentID string) (*MetricsRow, error) {
	const sql = `
		SELECT incident_id::text, mtta_seconds, mttr_seconds, alert_count
		FROM incident_metrics
		WHERE incident_id = $1
	`
	row := s.pool.QueryRow(ctx, sql, incidentID)
	m := &MetricsRow{}
	if err := row.Scan(&m.IncidentID, &m.MTTASeconds, &m.MTTRSeconds, &m.AlertCount); err != nil {
		return nil, nil // not found is fine
	}
	return m, nil
}
