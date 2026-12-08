package httpapi

import (
	"encoding/base64"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// GetServerPublicKey mirrors Symfony's ApiController::getServerPublicKey: it
// returns the service's RSA public key (base64-encoded), cached for 5
// minutes, after self-checking the key pair's integrity by signing and
// verifying a throwaway message.
func (d *Dependencies) GetServerPublicKey(c *gin.Context) {
	cacheKey := "api_publicKey"

	encoded, err := d.Cache.GetOrSet(cacheKey, 5*time.Minute, func() (string, error) {
		return base64.StdEncoding.EncodeToString(d.RSAService.PublicKeyPEM), nil
	})
	if err != nil {
		JSON(c, http.StatusConflict, gin.H{"message": "RSA keys invalid"})
		return
	}

	if signErr := d.RSAService.SignAndVerify(time.Now().String()); signErr != nil {
		d.Logger.WithError(signErr).Error("RSA key pair failed integrity self-check")
		JSON(c, http.StatusConflict, gin.H{"message": "RSA keys invalid"})
		return
	}

	JSON(c, http.StatusOK, gin.H{
		"message":   "ok",
		"publicKey": encoded,
	})
}
