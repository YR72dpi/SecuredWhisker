package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"securedWhisker/back/internal/auth"
	"securedWhisker/back/internal/models"
)

// ProtectedData mirrors ApiProtectedController::protectedData: a trivial
// authenticated echo endpoint.
func (d *Dependencies) ProtectedData(c *gin.Context) {
	user := auth.CurrentUser(c)
	JSON(c, http.StatusOK, gin.H{
		"message": "Données sécurisées",
		"user":    user,
	})
}

// SelfUserData mirrors ApiProtectedController::selfUserData: returns the
// authenticated user's own public profile.
func (d *Dependencies) SelfUserData(c *gin.Context) {
	user := auth.CurrentUser(c)
	if user == nil {
		JSON(c, http.StatusUnauthorized, gin.H{"message": "not ok"})
		return
	}

	JSON(c, http.StatusOK, gin.H{
		"message":    "ok",
		"identifier": user.Uniqid,
		"username":   user.Username,
		"id":         user.ID,
		"publicKey":  user.PublicKey,
	})
}

type removeFriendRequest struct {
	UserIDToDelete uint `json:"userIdToDelete"`
}

// RemoveFriend mirrors ApiProtectedController::removeFriend.
func (d *Dependencies) RemoveFriend(c *gin.Context) {
	user := auth.CurrentUser(c)

	var req removeFriendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	contacts, err := d.FriendshipRepo.FindUserContacts(user.ID)
	if err != nil {
		d.Logger.WithError(err).Error("Error while fetching contacts")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong."})
		return
	}

	var contactToDelete *models.Friendship
	for i := range contacts {
		contact := contacts[i]
		if (contact.RequestFromID == user.ID && contact.RequestToID == req.UserIDToDelete) ||
			(contact.RequestToID == user.ID && contact.RequestFromID == req.UserIDToDelete) {
			contactToDelete = &contact
			break
		}
	}

	if contactToDelete == nil {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Not on your contacts list"})
		return
	}

	if err := d.FriendshipRepo.Delete(contactToDelete); err != nil {
		d.Logger.WithError(err).WithFields(map[string]interface{}{
			"userId":         user.ID,
			"userIdToDelete": req.UserIDToDelete,
		}).Error("Something went wrong during deleting a contact")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong."})
		return
	}

	JSON(c, http.StatusOK, gin.H{"message": "ok"})
}

type addFriendRequest struct {
	UserIdentifier string `json:"userIdentifier"`
}

// AddFriend mirrors ApiProtectedController::addFriend.
func (d *Dependencies) AddFriend(c *gin.Context) {
	user := auth.CurrentUser(c)

	var req addFriendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	wantedUser, err := d.UserRepo.FindByUniqid(req.UserIdentifier)
	if err != nil {
		d.Logger.WithError(err).Error("Error while fetching wanted user")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}
	if wantedUser == nil {
		JSON(c, http.StatusNotFound, gin.H{"message": "User not find"})
		return
	}
	if wantedUser.ID == user.ID {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Why the fuck did u want to add yourself ? Wanna talk 'bout it ? Need friends ?"})
		return
	}

	existingRelation, err := d.FriendshipRepo.FindRelation(user.ID, wantedUser.ID)
	if err != nil {
		d.Logger.WithError(err).Error("Error while checking existing friendship relation")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}
	if len(existingRelation) > 0 {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Already friend !"})
		return
	}

	friendship := &models.Friendship{
		RequestFromID: user.ID,
		RequestToID:   wantedUser.ID,
		IsAccepted:    false,
	}
	if err := d.FriendshipRepo.Create(friendship); err != nil {
		d.Logger.WithError(err).Error("Error while creating friendship")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}

	JSON(c, http.StatusOK, gin.H{"message": "ok"})
}

// ContactRequest mirrors ApiProtectedController::contactRequest: lists the
// pending friend requests addressed to the authenticated user.
func (d *Dependencies) ContactRequest(c *gin.Context) {
	user := auth.CurrentUser(c)

	requests, err := d.FriendshipRepo.FindPendingRequestsTo(user.ID)
	if err != nil {
		d.Logger.WithError(err).Error("Error while fetching pending friend requests")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}

	requestData := make([]gin.H, 0, len(requests))
	for _, request := range requests {
		requestData = append(requestData, gin.H{
			"id":       request.RequestFrom.ID,
			"username": request.RequestFrom.Username,
			"uniqid":   request.RequestFrom.Uniqid,
		})
	}

	JSON(c, http.StatusOK, gin.H{"message": "ok", "data": requestData})
}

// AcceptContact mirrors ApiProtectedController::acceptContact: the request
// body is the raw uniqid (not JSON-wrapped), matching the Symfony behaviour.
func (d *Dependencies) AcceptContact(c *gin.Context) {
	user := auth.CurrentUser(c)

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}
	whoRequestUniqid := string(bytes.TrimSpace(body))

	whoRequest, err := d.UserRepo.FindByUniqid(whoRequestUniqid)
	if err != nil {
		d.Logger.WithError(err).Error("Error while fetching requesting user")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}
	if whoRequest == nil {
		JSON(c, http.StatusNotFound, gin.H{"message": "User not found"})
		return
	}

	contactRequest, err := d.FriendshipRepo.FindOneByRequestFromAndTo(whoRequest.ID, user.ID)
	if err != nil {
		d.Logger.WithError(err).Error("Error while fetching friendship request")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}
	if contactRequest == nil {
		JSON(c, http.StatusNotFound, gin.H{"message": "Request not found"})
		return
	}

	contactRequest.IsAccepted = true
	if err := d.FriendshipRepo.Save(contactRequest); err != nil {
		d.Logger.WithError(err).Error("Error while accepting friendship request")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}

	JSON(c, http.StatusOK, gin.H{"message": "ok"})
}

// Contacts mirrors ApiProtectedController::contacts: lists the
// authenticated user's accepted contacts, including each contact's push
// notification payloads.
func (d *Dependencies) Contacts(c *gin.Context) {
	user := auth.CurrentUser(c)

	contacts, err := d.FriendshipRepo.FindUserContacts(user.ID)
	if err != nil {
		d.Logger.WithError(err).Error("Error while fetching contacts")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}

	contactList := make([]gin.H, 0, len(contacts))
	for _, contact := range contacts {
		var other models.User
		if contact.RequestToID == user.ID {
			other = contact.RequestFrom
		} else if contact.RequestFromID == user.ID {
			other = contact.RequestTo
		} else {
			continue
		}

		notificationPayload := make([]string, 0, len(other.UserNotificationSubscriptions))
		for _, sub := range other.UserNotificationSubscriptions {
			notificationPayload = append(notificationPayload, sub.Subscription)
		}

		contactList = append(contactList, gin.H{
			"id":                  other.ID,
			"username":            other.Username,
			"uniqid":              other.Uniqid,
			"publicKey":           other.PublicKey,
			"notificationPayload": notificationPayload,
		})
	}

	JSON(c, http.StatusOK, gin.H{"message": "ok", "data": contactList})
}

// SelfNotificationSubscription mirrors
// ApiProtectedController::selfNotificationSubscription: lists the
// authenticated user's own push notification subscriptions.
func (d *Dependencies) SelfNotificationSubscription(c *gin.Context) {
	user := auth.CurrentUser(c)

	notificationPayload := make([]gin.H, 0, len(user.UserNotificationSubscriptions))
	for _, sub := range user.UserNotificationSubscriptions {
		notificationPayload = append(notificationPayload, gin.H{
			"getDeviceName":   sub.DeviceName,
			"getId":           sub.ID,
			"getUserAgent":    sub.UserAgent,
			"getSubscription": sub.Subscription,
		})
	}

	JSON(c, http.StatusOK, gin.H{"message": "ok", "data": notificationPayload})
}

// Translate mirrors ApiProtectedController::translate: proxies the raw
// request body to the configured translation API and relays its result.
func (d *Dependencies) Translate(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodPost, d.Config.TranslateAPIURL+"/translate", bytes.NewReader(body))
	if err != nil {
		d.Logger.WithError(err).Error("Error while building translate request")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		d.Logger.WithError(err).Error("Error while calling translate API")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}
	defer resp.Body.Close()

	var translateResponse struct {
		Translated string `json:"translated"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&translateResponse); err != nil {
		d.Logger.WithError(err).Error("Error while decoding translate API response")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}

	JSON(c, http.StatusOK, gin.H{"message": "ok", "translated": translateResponse.Translated})
}
