package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"securedWhisker/back/internal/auth"
	"securedWhisker/back/internal/models"
)

type incomingMessage struct {
	Payload string `json:"payload"`
	Room    string `json:"room"`
	ForWhom int `json:"forWhom"`
}

// SaveMessage mirrors MessagesController::saveMessage: persists a batch of
// encrypted message payloads addressed to one or more recipients.
func (d *Dependencies) SaveMessage(c *gin.Context) {
	var payloads []incomingMessage
	if err := c.ShouldBindJSON(&payloads); err != nil {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	d.Logger.Infof("Received %d messages", len(payloads))

	now := time.Now()
	for i, payload := range payloads {
		d.Logger.Infof(
			"Message %d: Room=%s, ForWhom=%d, Payload=%s",
			i,
			payload.Room,
			payload.ForWhom,
			payload.Payload,
		)
		message := &models.MessageRegister{
			RoomID:         payload.Room,
			DateTime:       now,
			ForWhom:		strconv.Itoa(payload.ForWhom),
			MessagePayload: payload.Payload,
		}
		if err := d.MessageRepo.Create(message); err != nil {
			d.Logger.WithError(err).Error("Error when saving message")
			JSON(c, http.StatusInternalServerError, gin.H{"message": "not ok"})
			return
		}
	}

	JSON(c, http.StatusOK, gin.H{"message": "ok"})
}

// GetMessage mirrors MessagesController::getMessage: purges stale messages
// (older than LIMIT_MESSAGES_AGE) then returns the payloads registered for
// the authenticated user in the given room.
func (d *Dependencies) GetMessage(c *gin.Context) {
	roomID := c.Param("roomId")
	user := auth.CurrentUser(c)

	if _, err := d.MessageRepo.DeleteOlderThan(d.Config.LimitMessagesAge); err != nil {
		d.Logger.WithError(err).Warn("Error while purging old messages")
	}

	userIDStr := formatUint(user.ID)

	messages, err := d.MessageRepo.GetMessages(roomID, userIDStr)
	if err != nil {
		d.Logger.WithError(err).Error("Error when fetching messages")
		JSON(c, http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	JSON(c, http.StatusOK, gin.H{
		"message":            "ok",
		"messagesRegistered": messages,
	})
}
