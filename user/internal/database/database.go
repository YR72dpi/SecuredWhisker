// Package database wires the GORM ORM to a PostgreSQL instance, translating
// the Symfony-style DATABASE_URL (pgsql://user:pass@host:port/db?...) used by
// the rest of the stack into a standard Postgres DSN.
package database

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"securedWhisker/user/internal/models"
)

// Connect opens a PostgreSQL connection pool from a Symfony-style
// DATABASE_URL and auto-migrates the known entities.
func Connect(databaseURL string, logger *logrus.Logger) (*gorm.DB, error) {
	dsn, err := toPostgresDSN(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.New(
			&gormLogrusWriter{logger: logger},
			gormlogger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  gormlogger.Warn,
				IgnoreRecordNotFoundError: true,
			},
		),
	})
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("unable to access underlying sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	if err := db.AutoMigrate(
		&models.User{},
		&models.Friendship{},
		&models.MessageRegister{},
		&models.UserNotificationSubscription{},
	); err != nil {
		return nil, fmt.Errorf("auto-migration failed: %w", err)
	}

	return db, nil
}

// toPostgresDSN converts "pgsql://user:pass@host:port/dbname?serverVersion=16&charset=utf8"
// into a libpq style DSN understood by the postgres GORM driver.
func toPostgresDSN(databaseURL string) (string, error) {
	if databaseURL == "" {
		return "", fmt.Errorf("DATABASE_URL is empty")
	}

	parsed, err := url.Parse(databaseURL)
	if err != nil {
		return "", err
	}

	user := parsed.User.Username()
	password, _ := parsed.User.Password()
	host := parsed.Hostname()
	port := parsed.Port()
	if port == "" {
		port = "5432"
	}
	dbName := strings.TrimPrefix(parsed.Path, "/")

	sslMode := "disable"
	if parsed.Query().Get("sslmode") != "" {
		sslMode = parsed.Query().Get("sslmode")
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbName, sslMode,
	)

	return dsn, nil
}

// gormLogrusWriter adapts gorm's logger.Writer interface to logrus.
type gormLogrusWriter struct {
	logger *logrus.Logger
}

func (w *gormLogrusWriter) Printf(format string, args ...interface{}) {
	w.logger.WithField("component", "gorm").Infof(format, args...)
}
