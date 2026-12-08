package repository

import (
	"gorm.io/gorm"

	"securedWhisker/back/internal/models"
)

// UserNotificationSubscriptionRepository provides persistence operations for
// models.UserNotificationSubscription.
type UserNotificationSubscriptionRepository struct {
	db *gorm.DB
}

func NewUserNotificationSubscriptionRepository(db *gorm.DB) *UserNotificationSubscriptionRepository {
	return &UserNotificationSubscriptionRepository{db: db}
}

// Create persists a new subscription.
func (r *UserNotificationSubscriptionRepository) Create(sub *models.UserNotificationSubscription) error {
	return r.db.Create(sub).Error
}

// Delete removes a subscription.
func (r *UserNotificationSubscriptionRepository) Delete(sub *models.UserNotificationSubscription) error {
	return r.db.Delete(sub).Error
}

// FindByUserAndSubscription returns the subscription matching the raw
// subscription payload for the given user, if any.
func (r *UserNotificationSubscriptionRepository) FindByUserAndSubscription(userID uint, subscription string) (*models.UserNotificationSubscription, error) {
	var sub models.UserNotificationSubscription
	err := r.db.Where("user_id = ? AND subscription = ?", userID, subscription).First(&sub).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &sub, nil
}
