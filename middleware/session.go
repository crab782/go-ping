package middleware

import (
	"context"
	"net/http"

	"check-go-env/models"
	"check-go-env/service"

	"github.com/gin-gonic/gin"
)

const (
	SessionCookieName = "session_id"
	ContextUserKey    = "user"
)

type contextKey string

const (
	UserContextKey contextKey = "user"
)

// SessionAuth 返回 Gin 中间件，用于验证 Session
func SessionAuth(authService service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie(SessionCookieName)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		if cookie == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		err = authService.ValidateSession(c.Request.Context(), cookie)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		session, err := authService.GetSession(c.Request.Context(), cookie)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		user := &models.User{
			ID:       session.UserID,
			Username: session.Username,
			Role:     session.Role,
			IsActive: true,
		}

		c.Set(string(UserContextKey), user)
		c.Next()
	}
}

// GetUserFromContext 从上下文获取用户信息
func GetUserFromContext(ctx context.Context) (*models.User, bool) {
	user, ok := ctx.Value(UserContextKey).(*models.User)
	return user, ok
}

// RequireAuth 包装需要认证的 handler
func RequireAuth(authService service.AuthService, handler gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		SessionAuth(authService)(c)
		if c.IsAborted() {
			return
		}
		handler(c)
	}
}
