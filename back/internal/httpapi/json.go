// Package httpapi wires the HTTP routes and handlers of the user
// micro-service, mirroring the Symfony controllers found in user/src/Controller.
package httpapi

import (
	"time"

	"github.com/gin-gonic/gin"
)

// JSON writes a JSON response and injects a "server_time" field, mirroring
// Symfony's AddServerTimeListener (src/EventListener/AddServerTimeListener.php)
// which appends the current server time to every JsonResponse.
func JSON(c *gin.Context, status int, payload gin.H) {
	if payload == nil {
		payload = gin.H{}
	}
	payload["server_time"] = time.Now().Format("2006-01-02 15:04:05")
	c.JSON(status, payload)
}
