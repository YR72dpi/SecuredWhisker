package httpapi

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"asygram/back/internal/auth"
	"asygram/back/internal/cache"
	"asygram/back/internal/config"
	"asygram/back/internal/cryptoutil"
	"asygram/back/internal/repository"
	"asygram/back/internal/wsrelay"
)

// Dependencies groups every shared service needed by the HTTP handlers,
// analogous to the services Symfony autowires into its controllers.
type Dependencies struct {
	Config *config.Config
	Logger *logrus.Logger
	DB     *gorm.DB

	UserRepo         *repository.UserRepository
	FriendshipRepo   *repository.FriendshipRepository
	MessageRepo      *repository.MessageRegisterRepository
	SubscriptionRepo *repository.UserNotificationSubscriptionRepository

	JWTService *auth.JWTService
	RSAService *cryptoutil.RSAService
	Cache      *cache.TTLCache
	WSHub      *wsrelay.Hub
}
