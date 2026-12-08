package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"securedWhisker/back/internal/auth"
	"securedWhisker/back/internal/models"
)

type addSubscriptionRequest struct {
	Subscription string `json:"subsciption"`
	DeviceName   string `json:"deviceName"`
	UserAgent    string `json:"userAgent"`
}

// AddSubscription mirrors NotificationController::saveMessage (the
// /api/notification/addSubscription route): registers a Web Push
// subscription for the authenticated user.
// Note: "subsciption" (sic) matches the existing front-end/Symfony payload key.
func (d *Dependencies) AddSubscription(c *gin.Context) {
	user := auth.CurrentUser(c)

	var req addSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSON(c, http.StatusInternalServerError, gin.H{"message": "not ok"})
		return
	}

	subscription := &models.UserNotificationSubscription{
		UserID:       user.ID,
		Subscription: req.Subscription,
		DeviceName:   req.DeviceName,
		UserAgent:    req.UserAgent,
	}

	if err := d.SubscriptionRepo.Create(subscription); err != nil {
		d.Logger.WithError(err).Error("Error when saving subscription")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "not ok"})
		return
	}

	JSON(c, http.StatusOK, gin.H{"message": "ok"})
}

type removeSubscriptionRequest struct {
	Subscription string `json:"subsciption"`
}

// RemoveSubscription mirrors
// NotificationController::removeSubscription.
func (d *Dependencies) RemoveSubscription(c *gin.Context) {
	user := auth.CurrentUser(c)

	var req removeSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Subscription == "" {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Missing subscription parameter"})
		return
	}

	var toRemove *models.UserNotificationSubscription
	for i := range user.UserNotificationSubscriptions {
		sub := user.UserNotificationSubscriptions[i]
		if sub.Subscription == req.Subscription {
			toRemove = &sub
			break
		}
	}

	if toRemove == nil {
		JSON(c, http.StatusNotFound, gin.H{"message": "No subscription found"})
		return
	}

	if err := d.SubscriptionRepo.Delete(toRemove); err != nil {
		d.Logger.WithError(err).Error("Error when removing subscription")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "An error occurred while removing the subscription"})
		return
	}

	JSON(c, http.StatusOK, gin.H{"message": "Subscription removed successfully"})
}
