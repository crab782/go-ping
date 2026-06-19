package service

import (
	"context"
	"testing"
	"time"

	"check-go-env/models"
	"check-go-env/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uint) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, page, size int) ([]models.User, int64, error) {
	args := m.Called(ctx, page, size)
	return args.Get(0).([]models.User), args.Get(1).(int64), args.Error(2)
}

func TestAuthService_Login(t *testing.T) {
	ctx := context.Background()

	t.Run("成功登录", func(t *testing.T) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Password: string(hashedPassword),
			Role:     "user",
			IsActive: true,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", ctx, "testuser").Return(user, nil)

		authService := NewAuthService(mockRepo)
		sessionID, returnedUser, err := authService.Login(ctx, "testuser", "password123")

		assert.NoError(t, err)
		assert.NotEmpty(t, sessionID)
		assert.NotNil(t, returnedUser)
		assert.Equal(t, user.ID, returnedUser.ID)
		assert.Equal(t, user.Username, returnedUser.Username)
		mockRepo.AssertExpectations(t)
	})

	t.Run("用户不存在", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", ctx, "nonexistent").Return(nil, nil)

		authService := NewAuthService(mockRepo)
		sessionID, user, err := authService.Login(ctx, "nonexistent", "password123")

		assert.Error(t, err)
		assert.Equal(t, ErrInvalidCredentials, err)
		assert.Empty(t, sessionID)
		assert.Nil(t, user)
		mockRepo.AssertExpectations(t)
	})

	t.Run("密码错误", func(t *testing.T) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Password: string(hashedPassword),
			Role:     "user",
			IsActive: true,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", ctx, "testuser").Return(user, nil)

		authService := NewAuthService(mockRepo)
		sessionID, returnedUser, err := authService.Login(ctx, "testuser", "wrongpassword")

		assert.Error(t, err)
		assert.Equal(t, ErrInvalidCredentials, err)
		assert.Empty(t, sessionID)
		assert.Nil(t, returnedUser)
		mockRepo.AssertExpectations(t)
	})

	t.Run("用户未激活", func(t *testing.T) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Password: string(hashedPassword),
			Role:     "user",
			IsActive: false,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", ctx, "testuser").Return(user, nil)

		authService := NewAuthService(mockRepo)
		sessionID, returnedUser, err := authService.Login(ctx, "testuser", "password123")

		assert.Error(t, err)
		assert.Equal(t, ErrUserInactive, err)
		assert.Empty(t, sessionID)
		assert.Nil(t, returnedUser)
		mockRepo.AssertExpectations(t)
	})

	t.Run("仓库错误", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", ctx, "testuser").Return(nil, gorm.ErrInvalidDB)

		authService := NewAuthService(mockRepo)
		sessionID, user, err := authService.Login(ctx, "testuser", "password123")

		assert.Error(t, err)
		assert.Empty(t, sessionID)
		assert.Nil(t, user)
		mockRepo.AssertExpectations(t)
	})
}

func TestAuthService_Logout(t *testing.T) {
	ctx := context.Background()

	t.Run("成功登出", func(t *testing.T) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Password: string(hashedPassword),
			Role:     "user",
			IsActive: true,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", ctx, "testuser").Return(user, nil)

		authService := NewAuthService(mockRepo)
		sessionID, _, _ := authService.Login(ctx, "testuser", "password123")

		err := authService.Logout(ctx, sessionID)
		assert.NoError(t, err)

		_, err = authService.GetSession(ctx, sessionID)
		assert.Error(t, err)
		assert.Equal(t, ErrSessionNotFound, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("登出不存在的 Session", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		authService := NewAuthService(mockRepo)

		err := authService.Logout(ctx, "nonexistent-session")
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestAuthService_GetSession(t *testing.T) {
	ctx := context.Background()

	t.Run("获取有效 Session", func(t *testing.T) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Password: string(hashedPassword),
			Role:     "admin",
			IsActive: true,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", ctx, "testuser").Return(user, nil)

		authService := NewAuthService(mockRepo)
		sessionID, _, _ := authService.Login(ctx, "testuser", "password123")

		session, err := authService.GetSession(ctx, sessionID)
		assert.NoError(t, err)
		assert.NotNil(t, session)
		assert.Equal(t, user.ID, session.UserID)
		assert.Equal(t, user.Username, session.Username)
		assert.Equal(t, user.Role, session.Role)
		mockRepo.AssertExpectations(t)
	})

	t.Run("获取不存在的 Session", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		authService := NewAuthService(mockRepo)

		session, err := authService.GetSession(ctx, "nonexistent")
		assert.Error(t, err)
		assert.Nil(t, session)
		assert.Equal(t, ErrSessionNotFound, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("获取过期的 Session", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		authService := NewAuthService(mockRepo)

		expiredSession := &Session{
			UserID:    1,
			Username:  "testuser",
			Role:      "user",
			CreatedAt: time.Now().Add(-25 * time.Hour),
			ExpiresAt: time.Now().Add(-1 * time.Hour),
		}
		authService.(*AuthServiceImpl).sessions.Store("expired-session", expiredSession)

		session, err := authService.GetSession(ctx, "expired-session")
		assert.Error(t, err)
		assert.Nil(t, session)
		assert.Equal(t, ErrSessionExpired, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestAuthService_DeleteSession(t *testing.T) {
	ctx := context.Background()

	t.Run("删除 Session", func(t *testing.T) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Password: string(hashedPassword),
			Role:     "user",
			IsActive: true,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", ctx, "testuser").Return(user, nil)

		authService := NewAuthService(mockRepo)
		sessionID, _, _ := authService.Login(ctx, "testuser", "password123")

		err := authService.DeleteSession(ctx, sessionID)
		assert.NoError(t, err)

		_, err = authService.GetSession(ctx, sessionID)
		assert.Error(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestAuthService_ValidateSession(t *testing.T) {
	ctx := context.Background()

	t.Run("验证有效 Session", func(t *testing.T) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Password: string(hashedPassword),
			Role:     "user",
			IsActive: true,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", ctx, "testuser").Return(user, nil)

		authService := NewAuthService(mockRepo)
		sessionID, _, _ := authService.Login(ctx, "testuser", "password123")

		err := authService.ValidateSession(ctx, sessionID)
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("验证不存在的 Session", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		authService := NewAuthService(mockRepo)

		err := authService.ValidateSession(ctx, "nonexistent")
		assert.Error(t, err)
		assert.Equal(t, ErrSessionNotFound, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestAuthService_GetUserByID(t *testing.T) {
	ctx := context.Background()

	t.Run("成功获取用户", func(t *testing.T) {
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Role:     "user",
			IsActive: true,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByID", ctx, uint(1)).Return(user, nil)

		authService := NewAuthService(mockRepo)
		returnedUser, err := authService.GetUserByID(ctx, 1)

		assert.NoError(t, err)
		assert.NotNil(t, returnedUser)
		assert.Equal(t, user.ID, returnedUser.ID)
		assert.Equal(t, user.Username, returnedUser.Username)
		mockRepo.AssertExpectations(t)
	})

	t.Run("用户不存在", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByID", ctx, uint(999)).Return(nil, nil)

		authService := NewAuthService(mockRepo)
		user, err := authService.GetUserByID(ctx, 999)

		assert.NoError(t, err)
		assert.Nil(t, user)
		mockRepo.AssertExpectations(t)
	})

	t.Run("仓库错误", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByID", ctx, uint(1)).Return(nil, gorm.ErrInvalidDB)

		authService := NewAuthService(mockRepo)
		user, err := authService.GetUserByID(ctx, 1)

		assert.Error(t, err)
		assert.Nil(t, user)
		mockRepo.AssertExpectations(t)
	})
}

func TestAuthService_ChangePassword(t *testing.T) {
	ctx := context.Background()

	t.Run("成功修改密码", func(t *testing.T) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("oldpassword"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Password: string(hashedPassword),
			Role:     "user",
			IsActive: true,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByID", ctx, uint(1)).Return(user, nil)
		mockRepo.On("Update", ctx, user).Return(nil)

		authService := NewAuthService(mockRepo)
		err := authService.ChangePassword(ctx, 1, "oldpassword", "newpassword")

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)

		newHashedPassword, _ := bcrypt.GenerateFromPassword([]byte("newpassword"), bcrypt.DefaultCost)
		user.Password = string(newHashedPassword)
		mockRepo.AssertCalled(t, "Update", ctx, user)
	})

	t.Run("旧密码错误", func(t *testing.T) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("oldpassword"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Password: string(hashedPassword),
			Role:     "user",
			IsActive: true,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByID", ctx, uint(1)).Return(user, nil)

		authService := NewAuthService(mockRepo)
		err := authService.ChangePassword(ctx, 1, "wrongpassword", "newpassword")

		assert.Error(t, err)
		assert.Equal(t, ErrInvalidPassword, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("用户不存在", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByID", ctx, uint(999)).Return(nil, repository.ErrUserNotFound)

		authService := NewAuthService(mockRepo)
		err := authService.ChangePassword(ctx, 999, "oldpassword", "newpassword")

		assert.Error(t, err)
		assert.Equal(t, repository.ErrUserNotFound, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("仓库更新错误", func(t *testing.T) {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("oldpassword"), bcrypt.DefaultCost)
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Password: string(hashedPassword),
			Role:     "user",
			IsActive: true,
		}

		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByID", ctx, uint(1)).Return(user, nil)
		mockRepo.On("Update", ctx, user).Return(gorm.ErrInvalidDB)

		authService := NewAuthService(mockRepo)
		err := authService.ChangePassword(ctx, 1, "oldpassword", "newpassword")

		assert.Error(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestSession_Expiration(t *testing.T) {
	ctx := context.Background()

	t.Run("Session 过期时间验证", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		authService := NewAuthService(mockRepo)

		now := time.Now()
		session := &Session{
			UserID:    1,
			Username:  "testuser",
			Role:      "user",
			CreatedAt: now,
			ExpiresAt: now.Add(24 * time.Hour),
		}

		sessionID := "test-session-id"
		authService.(*AuthServiceImpl).sessions.Store(sessionID, session)

		retrievedSession, err := authService.GetSession(ctx, sessionID)
		assert.NoError(t, err)
		assert.NotNil(t, retrievedSession)
		assert.WithinDuration(t, now, retrievedSession.CreatedAt, time.Second)
		assert.WithinDuration(t, now.Add(24*time.Hour), retrievedSession.ExpiresAt, time.Second)
	})
}
