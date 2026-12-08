package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"securedWhisker/back/internal/models"
	"securedWhisker/back/internal/repository"
)

// ContextUserKey is the gin.Context key under which the authenticated user
// is stored by the auth middlewares.
const ContextUserKey = "currentUser"

// RequireAuth returns a gin middleware that enforces a valid JWT bearer
// token, mirroring Symfony's `IS_AUTHENTICATED_FULLY` access control applied
// to /api/protected, /api/messages and /api/qrcodce.
func RequireAuth(jwtService *JWTService, userRepo *repository.UserRepository, logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := authenticate(c, jwtService, userRepo)
		if err != nil {
			logger.WithError(err).Debug("Authentication failed")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "not ok"})
			return
		}
		if user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "not ok"})
			return
		}

		c.Set(ContextUserKey, user)
		c.Next()
	}
}

// OptionalAuth returns a gin middleware that attaches the authenticated user
// to the context when a valid JWT is provided, without rejecting the
// request otherwise. Used by routes that behave differently for anonymous
// vs authenticated callers (e.g. /api/user/validJwtToken).
func OptionalAuth(jwtService *JWTService, userRepo *repository.UserRepository, logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := authenticate(c, jwtService, userRepo)
		if err != nil {
			logger.WithError(err).Debug("Optional authentication failed")
		}
		if user != nil {
			c.Set(ContextUserKey, user)
		}
		c.Next()
	}
}

func authenticate(c *gin.Context, jwtService *JWTService, userRepo *repository.UserRepository) (*models.User, error) {
	header := c.GetHeader("Authorization")
	if header == "" || !strings.HasPrefix(header, "Bearer ") {
		return nil, nil
	}
	tokenString := strings.TrimPrefix(header, "Bearer ")

	claims, err := jwtService.ParseToken(tokenString)
	if err != nil {
		return nil, err
	}

	user, err := userRepo.FindByID(claims.UserID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// CurrentUser extracts the authenticated user set by RequireAuth/OptionalAuth.
func CurrentUser(c *gin.Context) *models.User {
	value, exists := c.Get(ContextUserKey)
	if !exists {
		return nil
	}
	user, ok := value.(*models.User)
	if !ok {
		return nil
	}
	return user
}
