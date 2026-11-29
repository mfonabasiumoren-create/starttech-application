package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/Innocent9712/much-to-do/Server/MuchToDo/internal/cache"
)

// mockCache implements the cache.Cache interface.
type mockCache struct {
	pingErr error
}

func (m *mockCache) Get(ctx context.Context, key string, dest interface{}) error {
	return nil
}

func (m *mockCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return nil
}

func (m *mockCache) SetMany(ctx context.Context, data map[string]interface{}, expiration time.Duration) error {
	return nil
}

func (m *mockCache) Delete(ctx context.Context, key string) error {
	return nil
}

func (m *mockCache) Ping(ctx context.Context) error {
	return m.pingErr
}

func setupHealthRouter(handler *HealthHandler, endpoint string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET(endpoint, handler.CheckHealth)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, endpoint, nil)

	router.ServeHTTP(recorder, request)

	return recorder
}

func TestCheckLiveness(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := &HealthHandler{}

	router := gin.New()
	router.GET("/health/live", handler.CheckLiveness)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/health/live", nil)

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, `{"status":"alive"}`, recorder.Body.String())
}

func TestCheckHealth_DatabaseUnavailable(t *testing.T) {
	handler := NewHealthHandler(nil, &cache.NoOpCache{}, false)

	recorder := setupHealthRouter(handler, "/health/ready")

	assert.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	assert.JSONEq(t, `{"database":"down","cache":"disabled"}`, recorder.Body.String())
}

func TestCheckHealth_CacheUnavailable(t *testing.T) {
	failingCache := &mockCache{
		pingErr: assert.AnError,
	}

	handler := NewHealthHandler(nil, failingCache, true)

	recorder := setupHealthRouter(handler, "/health/ready")

	assert.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	assert.JSONEq(t, `{"database":"down","cache":"down"}`, recorder.Body.String())
}
