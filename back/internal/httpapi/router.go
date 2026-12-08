package httpapi

import (
	"github.com/gin-gonic/gin"

	"securedWhisker/back/internal/auth"
	"securedWhisker/back/internal/wsrelay"
)

// RegisterRoutes mounts every route of the service, mirroring the Symfony
// route map declared across src/Controller (and src/Controller/Protected).
func RegisterRoutes(router *gin.Engine, deps *Dependencies) {
	requireAuth := auth.RequireAuth(deps.JWTService, deps.UserRepo, deps.Logger)
	optionalAuth := auth.OptionalAuth(deps.JWTService, deps.UserRepo, deps.Logger)

	// IndexController
	router.GET("/", deps.IndexHandler)

	// Real-time message relay, previously provided by the standalone
	// "message" micro-service: clients connect to /ws?room=<id> and every
	// message sent in a room is broadcast to the other clients in it.
	router.GET("/ws", wsrelay.ServeWS(deps.WSHub, deps.Logger))

	api := router.Group("/api")
	{
		// ApiController
		api.GET("/publicKey", deps.GetServerPublicKey)

		// UserController
		user := api.Group("/user")
		{
			user.GET("/validJwtToken", optionalAuth, deps.ValidJwtToken)
			user.POST("/subscribe", deps.Subscribe)
			user.POST("/login", deps.Login)
			user.GET("/publicKey/:userId", deps.GetPublicKey)
		}

		// Controller/Protected/ApiProtectedController, MessagesController,
		// NotificationController, QRCodeController: all require a valid JWT,
		// mirroring the `IS_AUTHENTICATED_FULLY` access_control rules applied
		// to ^/api/protected, ^/api/messages and ^/api/qrcodce.
		protected := api.Group("/protected", requireAuth)
		{
			protected.GET("/data", deps.ProtectedData)
			protected.GET("/selfUserData", deps.SelfUserData)
			protected.POST("/removeFriend", deps.RemoveFriend)
			protected.POST("/addFriend", deps.AddFriend)
			protected.GET("/contactRequest", deps.ContactRequest)
			protected.POST("/acceptContact", deps.AcceptContact)
			protected.GET("/contacts", deps.Contacts)
			protected.GET("/selfNotificationSubscription", deps.SelfNotificationSubscription)
			protected.POST("/translate", deps.Translate)
		}

		messages := api.Group("/messages", requireAuth)
		{
			messages.POST("", deps.SaveMessage)
			messages.GET("/:roomId", deps.GetMessage)
		}

		notification := api.Group("/notification", requireAuth)
		{
			notification.POST("/addSubscription", deps.AddSubscription)
			notification.POST("/removeSubscription", deps.RemoveSubscription)
		}

		// Note: "qrcodce" (sic) matches the existing route path used by both
		// the Symfony service and the front-end client.
		qrcode := api.Group("/qrcodce", requireAuth)
		{
			qrcode.POST("/qrCodeReceive", deps.QRCodeReceive)
			qrcode.POST("/getCryptedPrivateKey", deps.GetCryptedPrivateKey)
		}
	}
}
