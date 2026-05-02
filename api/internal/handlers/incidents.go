package handlers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	etcdclient "github.com/signalroom/api/internal/etcd"
	"github.com/signalroom/api/internal/models"
	"github.com/signalroom/api/internal/services"
)

// IncidentHandler handles all incident-related HTTP endpoints.
type IncidentHandler struct {
	svc  services.IncidentService
	etcd *etcdclient.Client
	log  *zap.Logger
}

// POST /api/v1/incidents
func (h *IncidentHandler) Create(c *gin.Context) {
	var req models.CreateIncidentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	if !req.Severity.IsValid() {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid severity"})
		return
	}
	inc, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		h.log.Error("create incident", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to create incident"})
		return
	}
	c.JSON(http.StatusCreated, inc)
}

// GET /api/v1/incidents
func (h *IncidentHandler) List(c *gin.Context) {
	var f models.ListIncidentsFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	incidents, err := h.svc.List(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to list incidents"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"incidents": incidents, "total": len(incidents)})
}

// GET /api/v1/incidents/:id
func (h *IncidentHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid incident id"})
		return
	}
	inc, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to get incident"})
		return
	}
	if inc == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "incident not found"})
		return
	}
	c.JSON(http.StatusOK, inc)
}

// PATCH /api/v1/incidents/:id
func (h *IncidentHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid incident id"})
		return
	}
	var req models.UpdateIncidentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	inc, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to update incident"})
		return
	}
	if inc == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "incident not found"})
		return
	}
	c.JSON(http.StatusOK, inc)
}

// POST /api/v1/incidents/:id/updates
func (h *IncidentHandler) AddUpdate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid incident id"})
		return
	}
	var req models.AddUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	// TODO: extract author from JWT claims
	authorID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	authorName := "System"

	u, err := h.svc.AddUpdate(c.Request.Context(), id, req, authorID, authorName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to add update"})
		return
	}
	c.JSON(http.StatusCreated, u)
}

// POST /api/v1/incidents/:id/responders
func (h *IncidentHandler) AddResponder(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid incident id"})
		return
	}
	var req models.AddResponderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	r, err := h.svc.AddResponder(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to add responder"})
		return
	}
	c.JSON(http.StatusCreated, r)
}

// DELETE /api/v1/incidents/:id/responders/:uid
func (h *IncidentHandler) RemoveResponder(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid incident id"})
		return
	}
	uid, err := uuid.Parse(c.Param("uid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid user id"})
		return
	}
	if err := h.svc.RemoveResponder(c.Request.Context(), id, uid); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to remove responder"})
		return
	}
	c.Status(http.StatusNoContent)
}

// GET /api/v1/incidents/:id/stream — SSE live event stream
func (h *IncidentHandler) Stream(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid incident id"})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	// Send current state immediately
	inc, _ := h.svc.Get(ctx, id)
	if inc != nil {
		writeSSEEvent(c, "snapshot", inc)
	}

	// Watch etcd room presence changes as a proxy for live updates
	memberCh := h.etcd.WatchRoomMembers(ctx, id.String())

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-ctx.Done():
			return false
		case members, ok := <-memberCh:
			if !ok {
				return false
			}
			writeSSEEvent(c, "presence", members)
			return true
		case <-ticker.C:
			// Keepalive comment to prevent proxy timeouts
			c.SSEvent("ping", time.Now().Unix())
			return true
		}
	})
}

// POST /api/v1/incidents/:id/postmortem — generate markdown postmortem
func (h *IncidentHandler) ExportPostmortem(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid incident id"})
		return
	}

	inc, err := h.svc.Get(c.Request.Context(), id)
	if err != nil || inc == nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "incident not found"})
		return
	}

	md := generatePostmortem(inc)
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="postmortem-%s.md"`, inc.ID.String()[:8]))
	c.Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(md))
}

// ─── Postmortem generator ─────────────────────────────────────────────────────

func generatePostmortem(inc *models.Incident) string {
	var b bytes.Buffer
	duration := "unknown"
	if inc.ResolvedAt != nil {
		d := inc.ResolvedAt.Sub(inc.CreatedAt).Round(time.Minute)
		duration = d.String()
	}

	fmt.Fprintf(&b, "# Postmortem: %s\n\n", inc.Title)
	fmt.Fprintf(&b, "**Date**: %s  \n", inc.CreatedAt.Format("2006-01-02"))
	fmt.Fprintf(&b, "**Duration**: %s  \n", duration)
	fmt.Fprintf(&b, "**Severity**: %s  \n", inc.Severity)
	fmt.Fprintf(&b, "**Service**: %s  \n\n", inc.ServiceName)

	b.WriteString("## Impact\n\n_TODO: Describe user-facing impact._\n\n")
	b.WriteString("## Timeline\n\n")
	b.WriteString("| Time | Author | Event |\n")
	b.WriteString("|------|--------|-------|\n")
	for _, u := range inc.Updates {
		fmt.Fprintf(&b, "| %s | %s | %s |\n",
			u.Timestamp.Format("15:04 UTC"),
			u.AuthorName,
			u.Body,
		)
	}

	b.WriteString("\n## Root Cause\n\n_TODO: Describe the root cause._\n\n")
	b.WriteString("## Contributing Factors\n\n- _TODO_\n\n")
	b.WriteString("## Action Items\n\n- [ ] _TODO_\n\n")
	b.WriteString("## Lessons Learned\n\n_TODO_\n")

	return b.String()
}

// ─── SSE Helper ───────────────────────────────────────────────────────────────
// GenerateSummary triggers AI summary generation.
func (h *IncidentHandler) GenerateSummary(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid incident id"})
		return
	}

	summary, err := h.svc.GenerateSummary(c.Request.Context(), id)
	if err != nil {
		h.log.Error("failed to generate ai summary", zap.Error(err), zap.String("id", id.String()))
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to generate ai summary"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"summary": summary})
}


func writeSSEEvent(c *gin.Context, event string, data any) {
	c.SSEvent(event, data)
	c.Writer.Flush()
}
