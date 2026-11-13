package session

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/middleware"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

type capturingSessionService struct {
	interfaces.SessionService
	owner *createSessionHandler
}

func (s *capturingSessionService) CreateSession(_ context.Context, session *types.Session) (*types.Session, error) {
	copied := *session
	if copied.ID == "" {
		copied.ID = "sess-test"
	}
	s.owner.created = &copied
	return s.owner.created, nil
}

type createSessionHandler struct {
	*Handler
	created *types.Session
}

func newCreateSessionHandler() *createSessionHandler {
	h := &createSessionHandler{}
	h.Handler = &Handler{sessionService: &capturingSessionService{owner: h}}
	return h
}

func postSession(t *testing.T, h *createSessionHandler, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	r := gin.New()
	r.Use(middleware.ErrorHandler(), func(c *gin.Context) {
		c.Set(types.TenantIDContextKey.String(), uint64(1))
		c.Next()
	})
	r.POST("/sessions", h.CreateSession)
	req := httptest.NewRequest(http.MethodPost, "/sessions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}
