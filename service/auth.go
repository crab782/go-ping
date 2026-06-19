package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"check-go-env/models"
	"check-go-env/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrUserInactive       = errors.New("user account is inactive")
	ErrSessionNotFound    = errors.New("session not found")
	ErrSessionExpired     = errors.New("session has expired")
	ErrInvalidPassword    = errors.New("invalid password")
)

type AuthService interface {
	Login(ctx context.Context, username, password string) (sessionID string, user *models.User, err error)
	Logout(ctx context.Context, sessionID string) error
	GetSession(ctx context.Context, sessionID string) (*Session, error)
	DeleteSession(ctx context.Context, sessionID string) error
	ValidateSession(ctx context.Context, sessionID string) error
	GetUserByID(ctx context.Context, userID uint) (*models.User, error)
	ChangePassword(ctx context.Context, userID uint, oldPassword, newPassword string) error
}

type Session struct {
	UserID    uint
	Username  string
	Role      string
	CreatedAt time.Time
	ExpiresAt time.Time
}

type AuthServiceImpl struct {
	userRepo repository.UserRepository
	sessions sync.Map
}

func NewAuthService(userRepo repository.UserRepository) AuthService {
	return &AuthServiceImpl{
		userRepo: userRepo,
		sessions: sync.Map{},
	}
}

func (s *AuthServiceImpl) Login(ctx context.Context, username, password string) (string, *models.User, error) {
	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return "", nil, ErrUserInactive
	}

	sessionID := uuid.New().String()
	session := &Session{
		UserID:    user.ID,
		Username:  user.Username,
		Role:      user.Role,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	s.sessions.Store(sessionID, session)

	return sessionID, user, nil
}

func (s *AuthServiceImpl) Logout(ctx context.Context, sessionID string) error {
	s.sessions.Delete(sessionID)
	return nil
}

func (s *AuthServiceImpl) GetSession(ctx context.Context, sessionID string) (*Session, error) {
	val, ok := s.sessions.Load(sessionID)
	if !ok {
		return nil, ErrSessionNotFound
	}

	session := val.(*Session)

	if time.Now().After(session.ExpiresAt) {
		s.sessions.Delete(sessionID)
		return nil, ErrSessionExpired
	}

	return session, nil
}

func (s *AuthServiceImpl) DeleteSession(ctx context.Context, sessionID string) error {
	s.sessions.Delete(sessionID)
	return nil
}

func (s *AuthServiceImpl) ValidateSession(ctx context.Context, sessionID string) error {
	_, err := s.GetSession(ctx, sessionID)
	return err
}

func (s *AuthServiceImpl) GetUserByID(ctx context.Context, userID uint) (*models.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

func (s *AuthServiceImpl) ChangePassword(ctx context.Context, userID uint, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return repository.ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return ErrInvalidPassword
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)
	return s.userRepo.Update(ctx, user)
}
