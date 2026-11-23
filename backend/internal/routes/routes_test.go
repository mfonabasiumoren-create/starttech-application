package routes

import (
	"testing"

	"github.com/Innocent9712/much-to-do/Server/MuchToDo/internal/handlers"
	"github.com/gin-gonic/gin"
)

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	// These handlers are only registered, not executed.
	var userHandler *handlers.UserHandler
	var todoHandler *handlers.TodoHandler
	var healthHandler *handlers.HealthHandler

	authMiddleware := func(c *gin.Context) {
		c.Next()
	}

	RegisterRoutes(
		router,
		userHandler,
		todoHandler,
		healthHandler,
		authMiddleware,
	)

	registeredRoutes := make(map[string]bool)

	for _, route := range router.Routes() {
		registeredRoutes[route.Method+" "+route.Path] = true
	}

	expectedRoutes := []string{
		"GET /health",
		"GET /api/health",
		"POST /auth/register",
		"POST /api/auth/register",
		"POST /auth/login",
		"POST /api/auth/login",
		"POST /tasks",
		"POST /api/tasks",
		"GET /tasks",
		"GET /api/tasks",
		"GET /users/me",
		"GET /api/users/me",
		"PUT /users/me",
		"PUT /api/users/me",
		"DELETE /users/me",
		"DELETE /api/users/me",
	}

	for _, route := range expectedRoutes {
		if !registeredRoutes[route] {
			t.Errorf("Expected route was not registered: %s", route)
		}
	}
}
