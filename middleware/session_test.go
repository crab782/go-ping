package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"check-go-env/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// MockAuthService 模拟 AuthService 接口
type MockAuthService struct {
	ValidateSessionFunc func(ctx context.Context, sessionID string) error
	GetSessionFunc      func(ctx context.Context, sessionID string) (*Session, error)
}

// Session 会话信息（与 service.Session 兼容）
type Session struct {
	UserID    uint
	Username  string
	Role      string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// 实现 AuthService 接口的所有方法
func (m *MockAuthService) ValidateSession(ctx context.Context, sessionID string) error {
	if m.ValidateSessionFunc != nil {
		return m.ValidateSessionFunc(ctx, sessionID)
	}
	return nil
}

func (m *MockAuthService) GetSession(ctx context.Context, sessionID string) (*Session, error) {
	if m.GetSessionFunc != nil {
		return m.GetSessionFunc(ctx, sessionID)
	}
	return &Session{
		UserID:    1,
		Username:  "testuser",
		Role:      "user",
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}, nil
}

func (m *MockAuthService) Login(ctx context.Context, username, password string) (string, *models.User, error) {
	return "", nil, nil
}

func (m *MockAuthService) Logout(ctx context.Context, sessionID string) error {
	return nil
}

func (m *MockAuthService) DeleteSession(ctx context.Context, sessionID string) error {
	return nil
}

func (m *MockAuthService) GetUserByID(ctx context.Context, userID uint) (*models.User, error) {
	return nil, nil
}

func (m *MockAuthService) ChangePassword(ctx context.Context, userID uint, oldPassword, newPassword string) error {
	return nil
}

func setupRouter(authService *MockAuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(SessionAuth(authService))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return router
}

func TestSessionAuth_ValidSession(t *testing.T) {
	mockAuth := &MockAuthService{
		ValidateSessionFunc: func(ctx context.Context, sessionID string) error {
			return nil
		},
		GetSessionFunc: func(ctx context.Context, sessionID string) (*Session, error) {
			return &Session{
				UserID:    1,
				Username:  "testuser",
				Role:      "user",
				CreatedAt: time.Now(),
				ExpiresAt: time.Now().Add(24 * time.Hour),
			}, nil
		},
	}

	router := setupRouter(mockAuth)

	req, _ := http.NewRequest("GET", "/test", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: "valid-session-id",
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, `{"status":"ok"}`, w.Body.String())
}

func TestSessionAuth_MissingCookie(t *testing.T) {
	mockAuth := &MockAuthService{}
	router := setupRouter(mockAuth)

	req, _ := http.NewRequest("GET", "/test", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Unauthorized")
}

func TestSessionAuth_EmptyCookie(t *testing.T) {
	mockAuth := &MockAuthService{}
	router := setupRouter(mockAuth)

	req, _ := http.NewRequest("GET", "/test", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: "",
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Unauthorized")
}

func TestSessionAuth_InvalidSession(t *testing.T) {
	mockAuth := &MockAuthService{
		ValidateSessionFunc: func(ctx context.Context, sessionID string) error {
			return context.DeadlineExceeded // 模拟错误
		},
	}

	router := setupRouter(mockAuth)

	req, _ := http.NewRequest("GET", "/test", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: "invalid-session-id",
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Unauthorized")
}

func TestSessionAuth_ExpiredSession(t *testing.T) {
	mockAuth := &MockAuthService{
		ValidateSessionFunc: func(ctx context.Context, sessionID string) error {
			return context.DeadlineExceeded // 模拟过期错误
		},
	}

	router := setupRouter(mockAuth)

	req, _ := http.NewRequest("GET", "/test", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: "expired-session-id",
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Unauthorized")
}

func TestGetUserFromContext(t *testing.T) {
	expectedUser := &models.User{
		ID:       1,
		Username: "testuser",
		Role:     "user",
		IsActive: true,
	}

	ctx := context.WithValue(context.Background(), UserContextKey, expectedUser)

	user, ok := GetUserFromContext(ctx)
	assert.True(t, ok)
	assert.Equal(t, expectedUser, user)
}

func TestGetUserFromContext_MissingUser(t *testing.T) {
	ctx := context.Background()

	user, ok := GetUserFromContext(ctx)
	assert.False(t, ok)
	assert.Nil(t, user)
}

func TestRequireAuth(t *testing.T) {
	mockAuth := &MockAuthService{
		ValidateSessionFunc: func(ctx context.Context, sessionID string) error {
			return nil
		},
		GetSessionFunc: func(ctx context.Context, sessionID string) (*Session, error) {
			return &Session{
				UserID:    1,
				Username:  "testuser",
				Role:      "user",
				CreatedAt: time.Now(),
				ExpiresAt: time.Now().Add(24 * time.Hour),
			}, nil
		},
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()

	handlerCalled := false
	testHandler := func(c *gin.Context) {
		handlerCalled = true
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}

	router.GET("/test", RequireAuth(mockAuth, testHandler))

	req, _ := http.NewRequest("GET", "/test", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: "valid-session-id",
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, handlerCalled)
}
