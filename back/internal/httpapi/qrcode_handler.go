package httpapi

import (
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// QRCodeReceive mirrors QRCodeController::qrCodeReceive: stashes a payload
// (typically an encrypted private key) in a short-lived cache slot
// identified by a freshly generated registration id, meant to be scanned via
// QR code and retrieved once by GetCryptedPrivateKey.
func (d *Dependencies) QRCodeReceive(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	registrationID := uniqid()
	cacheKey := "user_qrCodeRsaTransmissionId_" + registrationID
	d.Cache.Set(cacheKey, string(body), 24*time.Hour)

	JSON(c, http.StatusOK, gin.H{
		"message":                  "ok",
		"qrCodeDataRegistrationID": registrationID,
	})
}

type getCryptedPrivateKeyRequest struct {
	TransfertCode string `json:"transfertCode"`
}

// GetCryptedPrivateKey mirrors QRCodeController::getCryptedPrivateKey: a
// one-shot retrieval of the payload stashed by QRCodeReceive.
func (d *Dependencies) GetCryptedPrivateKey(c *gin.Context) {
	var req getCryptedPrivateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSON(c, http.StatusBadRequest, gin.H{"message": "Invalid request body", "privateKeyPayload": nil})
		return
	}

	cacheKey := "user_qrCodeRsaTransmissionId_" + req.TransfertCode

	payload, ok := d.Cache.Get(cacheKey)
	if !ok {
		JSON(c, http.StatusNotFound, gin.H{"message": "Clé non trouvée ou expirée", "privateKeyPayload": nil})
		return
	}
	d.Cache.Delete(cacheKey)

	JSON(c, http.StatusOK, gin.H{"message": "ok", "privateKeyPayload": payload})
}
