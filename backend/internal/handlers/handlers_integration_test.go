//go:build integration

package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/Innocent9712/much-to-do/Server/MuchToDo/internal/auth"
	"github.com/Innocent9712/much-to-do/Server/MuchToDo/internal/cache"
	"github.com/Innocent9712/much-to-do/Server/MuchToDo/internal/config"
	"github.com/Innocent9712/much-to-do/Server/MuchToDo/internal/models"
)

var (
	testDBClient *mongo.Client
	testRedisURI string
	testRouter   *gin.Engine
	testCfg      config.Config
)

// TestMain runs the integration-test environment and exits
// only after runIntegrationTests has completed its cleanup.
func TestMain(m *testing.M) {
	os.Exit(runIntegrationTests(m))
}

// runIntegrationTests starts the required containers, configures
// the application, executes the tests, and cleans up resources.
func runIntegrationTests(m *testing.M) int {
	ctx := context.Background()

	// 1. Start MongoDB.
	mongodbContainer, err := mongodb.RunContainer(
		ctx,
		testcontainers.WithImage("mongo:6.0"),
	)
	if err != nil {
		log.Printf("failed to start mongodb container: %v", err)
		return 1
	}

	defer func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			30*time.Second,
		)
		defer cancel()

		if err := mongodbContainer.Terminate(cleanupCtx); err != nil {
			log.Printf("failed to terminate mongodb container: %v", err)
		}
	}()

	mongoURI, err := mongodbContainer.ConnectionString(ctx)
	if err != nil {
		log.Printf("failed to get mongodb connection string: %v", err)
		return 1
	}

	// 2. Start Redis.
	redisContainer, err := redis.RunContainer(
		ctx,
		testcontainers.WithImage("redis:7"),
	)
	if err != nil {
		log.Printf("failed to start redis container: %v", err)
		return 1
	}

	defer func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			30*time.Second,
		)
		defer cancel()

		if err := redisContainer.Terminate(cleanupCtx); err != nil {
			log.Printf("failed to terminate redis container: %v", err)
		}
	}()

	// Testcontainers returns a URI such as redis://localhost:32768.
	// go-redis requires the host:port format.
	redisURI, err := redisContainer.ConnectionString(ctx)
	if err != nil {
		log.Printf("failed to get redis connection string: %v", err)
		return 1
	}

	parsedRedisURI, err := url.Parse(redisURI)
	if err != nil {
		log.Printf("failed to parse redis connection string: %v", err)
		return 1
	}

	if parsedRedisURI.Scheme != "redis" &&
		parsedRedisURI.Scheme != "rediss" {
		log.Printf("unexpected Redis connection scheme: %s", parsedRedisURI.Scheme)
		return 1
	}

	if parsedRedisURI.Host == "" {
		log.Println("Redis connection string does not contain a host and port")
		return 1
	}

	testRedisURI = parsedRedisURI.Host

	// 3. Configure the test environment.
	testCfg = config.Config{
		MongoURI:           mongoURI,
		DBName:             "test_db",
		EnableCache:        true,
		RedisAddr:          testRedisURI,
		JWTSecretKey:       "a-secure-test-secret-key-for-integration-tests",
		JWTExpirationHours: 1,
	}

	// 4. Connect to MongoDB.
	testDBClient, err = mongo.Connect(
		ctx,
		options.Client().ApplyURI(testCfg.MongoURI),
	)
	if err != nil {
		log.Printf("failed to connect to test mongodb: %v", err)
		return 1
	}

	defer func() {
		disconnectCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := testDBClient.Disconnect(disconnectCtx); err != nil {
			log.Printf("failed to disconnect test mongodb: %v", err)
		}
	}()

	// Verify MongoDB connectivity.
	pingCtx, cancelPing := context.WithTimeout(ctx, 10*time.Second)
	err = testDBClient.Ping(pingCtx, nil)
	cancelPing()

	if err != nil {
		log.Printf("failed to ping test mongodb: %v", err)
		return 1
	}

	// 5. Set up the application handlers and test router.
	tokenSvc := auth.NewTokenService(
		testCfg.JWTSecretKey,
		testCfg.JWTExpirationHours,
	)

	cacheSvc := cache.NewCacheService(testCfg)

	userCollection := testDBClient.Database(testCfg.DBName).Collection("users")
	todoCollection := testDBClient.Database(testCfg.DBName).Collection("todos")

	userHandler := NewUserHandler(
		userCollection,
		todoCollection,
		tokenSvc,
		cacheSvc,
		testDBClient,
		testCfg,
	)

	gin.SetMode(gin.TestMode)
	testRouter = gin.New()

	authRoutes := testRouter.Group("/auth")
	{
		authRoutes.POST("/register", userHandler.Register)
	}

	// 6. Run integration tests.
	return m.Run()
}

// TestRegisterUser tests the user registration endpoint.
func TestRegisterUser(t *testing.T) {
	usersCollection := testDBClient.Database(testCfg.DBName).Collection("users")

	defer func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		err := usersCollection.Drop(cleanupCtx)
		require.NoError(t, err)
	}()

	t.Run("Successful Registration", func(t *testing.T) {
		registerDTO := models.RegisterUserDTO{
			FirstName: "John",
			LastName:  "Doe",
			Username:  "johndoe",
			Password:  "password123",
		}

		body, err := json.Marshal(registerDTO)
		require.NoError(t, err)

		req, err := http.NewRequest(
			http.MethodPost,
			"/auth/register",
			bytes.NewBuffer(body),
		)
		require.NoError(t, err)

		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		testRouter.ServeHTTP(rec, req)

		assert.Equal(
			t,
			http.StatusCreated,
			rec.Code,
			"Expected status code 201 Created",
		)

		var response map[string]string
		err = json.Unmarshal(rec.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(
			t,
			"User registered successfully",
			response["message"],
		)

		// Verify that the user was actually persisted in MongoDB.
		var storedUser models.User

		err = usersCollection.FindOne(
			context.Background(),
			bson.M{"username": "johndoe"},
		).Decode(&storedUser)

		require.NoError(t, err)

		assert.Equal(t, registerDTO.FirstName, storedUser.FirstName)
		assert.Equal(t, registerDTO.LastName, storedUser.LastName)
		assert.Equal(t, registerDTO.Username, storedUser.Username)
		assert.NotEmpty(t, storedUser.ID)
		assert.True(t, storedUser.CheckPasswordHash(registerDTO.Password))

		// Verify that the username was successfully cached in Redis.
		testCache := cache.NewCacheService(testCfg)

		var isUsernameTaken bool

		err = testCache.Get(
			context.Background(),
			"username-taken:johndoe",
			&isUsernameTaken,
		)

		require.NoError(t, err, "Expected username to be present in Redis cache")
		assert.True(t, isUsernameTaken, "Expected cached username value to be true")
	})

	t.Run("Registration with existing username", func(t *testing.T) {
		firstRegisterDTO := models.RegisterUserDTO{
			FirstName: "Jane",
			LastName:  "Doe",
			Username:  "janedoe",
			Password:  "password123",
		}

		body, err := json.Marshal(firstRegisterDTO)
		require.NoError(t, err)

		req, err := http.NewRequest(
			http.MethodPost,
			"/auth/register",
			bytes.NewBuffer(body),
		)
		require.NoError(t, err)

		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		testRouter.ServeHTTP(rec, req)

		require.Equal(t, http.StatusCreated, rec.Code)

		secondRegisterDTO := models.RegisterUserDTO{
			FirstName: "Janet",
			LastName:  "Smith",
			Username:  "janedoe",
			Password:  "newpassword456",
		}

		body, err = json.Marshal(secondRegisterDTO)
		require.NoError(t, err)

		req, err = http.NewRequest(
			http.MethodPost,
			"/auth/register",
			bytes.NewBuffer(body),
		)
		require.NoError(t, err)

		req.Header.Set("Content-Type", "application/json")

		rec = httptest.NewRecorder()
		testRouter.ServeHTTP(rec, req)

		assert.Equal(
			t,
			http.StatusConflict,
			rec.Code,
			"Expected status code 409 Conflict",
		)

		var errorResponse map[string]string
		err = json.Unmarshal(rec.Body.Bytes(), &errorResponse)
		require.NoError(t, err)

		assert.Equal(
			t,
			"Username is already taken",
			errorResponse["error"],
		)
	})
}
