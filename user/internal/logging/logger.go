// Package logging configures the application-wide structured logger (logrus),
// used consistently across configuration, database, auth and HTTP layers.
package logging

import (
	"os"

	"github.com/sirupsen/logrus"
)

// New builds a logrus.Logger configured for the given environment and level.
// In "prod" logs are emitted as JSON (easy to parse by log aggregators), in
// "dev"/"test" they use a human friendly text formatter.
func New(appEnv, level string) *logrus.Logger {
	logger := logrus.New()
	logger.SetOutput(os.Stdout)

	if appEnv == "prod" {
		logger.SetFormatter(&logrus.JSONFormatter{TimestampFormat: "2006-01-02T15:04:05Z07:00"})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	}

	parsedLevel, err := logrus.ParseLevel(level)
	if err != nil {
		parsedLevel = logrus.InfoLevel
	}
	logger.SetLevel(parsedLevel)

	return logger
}
