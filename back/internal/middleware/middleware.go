// Package middleware contains cross-cutting gin middlewares: CORS and
// structured request logging.
package middleware

import (
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// CORS returns a gin middleware reproducing the behaviour configured for
// NelmioCorsBundle in config/packages/nelmio_cors.yaml: origin matched as a
// regular expression, credentials allowed, a fixed set of methods/headers,
// and a 1 hour preflight cache.
func CORS(allowOriginRegex string) gin.HandlerFunc {
	re, err := regexp.Compile(allowOriginRegex)
	if err != nil {
		// Fall back to "allow everything" if the configured pattern is invalid,
		// rather than breaking every request.
		re = regexp.MustCompile(".*")
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && re.MatchString(origin) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Expose-Headers", "Link")
		}

		if c.Request.Method == http.MethodOptions {
			c.Header("Access-Control-Allow-Methods", "GET, OPTIONS, POST, PUT, PATCH, DELETE")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Header("Access-Control-Max-Age", "3600")
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// RequestLogger returns a gin middleware that logs every request through
// logrus (method, path, status, latency, client IP), replacing gin's default
// logger with structured output consistent with the rest of the service.
func RequestLogger(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		if raw := c.Request.URL.RawQuery; raw != "" {
			path = path + "?" + raw
		}

		c.Next()

		entry := logger.WithFields(logrus.Fields{
			"status":     c.Writer.Status(),
			"method":     c.Request.Method,
			"path":       path,
			"ip":         c.ClientIP(),
			"latency_ms": time.Since(start).Milliseconds(),
		})

		if len(c.Errors) > 0 {
			entry.Error(c.Errors.String())
			return
		}

		switch {
		case c.Writer.Status() >= http.StatusInternalServerError:
			entry.Error("Request completed with server error")
		case c.Writer.Status() >= http.StatusBadRequest:
			entry.Warn("Request completed with client error")
		default:
			entry.Info("Request completed")
		}
	}
}

// Recovery returns a gin middleware that recovers from panics, logs them via
// logrus and returns a generic 500 JSON response instead of crashing the
// process.
func Recovery(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.WithField("panic", recovered).Error("Recovered from panic")
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"message": "Something went wrong",
				})
			}
		}()
		c.Next()
	}
}
