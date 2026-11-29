package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/Innocent9712/much-to-do/Server/MuchToDo/internal/cache"
)

// HealthHandler holds dependencies for health checks.
type HealthHandler struct {
	dbClient       *mongo.Client
	cacheClient    cache.Cache
	isCacheEnabled bool
}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler(db *mongo.Client, cache cache.Cache, cacheEnabled bool) *HealthHandler {
	return &HealthHandler{
		dbClient:       db,
		cacheClient:    cache,
		isCacheEnabled: cacheEnabled,
	}
}

// CheckLiveness verifies that the application process is alive.
func (h *HealthHandler) CheckLiveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
	})
}

// CheckHealth checks whether the application's dependencies are ready.
func (h *HealthHandler) CheckHealth(c *gin.Context) {
	status := gin.H{
		"database": "down",
		"cache":    "disabled",
	}

	isHealthy := true

	// Check database availability.
	if h.dbClient == nil {
		isHealthy = false
	} else {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := h.dbClient.Ping(ctx, nil); err == nil {
			status["database"] = "ok"
		} else {
			isHealthy = false
		}
	}

	// Check cache availability when caching is enabled.
	if h.isCacheEnabled {
		status["cache"] = "down"

		if h.cacheClient == nil {
			isHealthy = false
		} else {
			ctxCache, cancelCache := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancelCache()

			if err := h.cacheClient.Ping(ctxCache); err == nil {
				status["cache"] = "ok"
			} else {
				isHealthy = false
			}
		}
	}

	if !isHealthy {
		c.JSON(http.StatusServiceUnavailable, status)
		return
	}

	c.JSON(http.StatusOK, status)
}
