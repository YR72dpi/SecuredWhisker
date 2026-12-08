package httpapi

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"securedWhisker/user/internal/auth"
	"securedWhisker/user/internal/cache"
	"securedWhisker/user/internal/config"
	"securedWhisker/user/internal/cryptoutil"
	"securedWhisker/user/internal/repository"
	"securedWhisker/user/internal/wsrelay"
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
