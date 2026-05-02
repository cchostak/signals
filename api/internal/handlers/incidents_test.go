package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"

	"github.com/signalroom/api/internal/models"
)

func TestIncidentHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := new(MockIncidentService)
	log := zap.NewNop()
	h := &IncidentHandler{svc: svc, log: log}

	r := gin.New()
	r.POST("/incidents", h.Create)

	reqBody := models.CreateIncidentRequest{
		Title:       "Test",
		Severity:    models.SeverityHigh,
		ServiceName: "web",
	}
	
	inc := &models.Incident{
		ID:    uuid.New(),
		Title: reqBody.Title,
	}

	svc.On("Create", mock.Anything, reqBody).Return(inc, nil)

	body, _ := json.Marshal(reqBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/incidents", bytes.NewReader(body))
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp models.Incident
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, inc.ID, resp.ID)
	svc.AssertExpectations(t)
}

func TestIncidentHandler_GenerateSummary(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := new(MockIncidentService)
	log := zap.NewNop()
	h := &IncidentHandler{svc: svc, log: log}

	r := gin.New()
	r.POST("/incidents/:id/summary", h.GenerateSummary)

	id := uuid.New()
	svc.On("GenerateSummary", mock.Anything, id).Return("AI Summary", nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/incidents/"+id.String()+"/summary", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, "AI Summary", resp["summary"])
	svc.AssertExpectations(t)
}
