package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// IndexHandler mirrors Symfony's IndexController::index: a lightweight
// health/info endpoint reporting the environment and database connectivity.
func (d *Dependencies) IndexHandler(c *gin.Context) {
	isDBConnectionOK := true
	sqlDB, err := d.DB.DB()
	if err != nil || sqlDB.Ping() != nil {
		isDBConnectionOK = false
	}

	JSON(c, http.StatusOK, gin.H{
		"message":          "That's Secured Whisker's user micro service",
		"status":           200,
		"isDbConnectionOk": isDBConnectionOK,
		"env":              d.Config.AppEnv,
	})
}
