package models

// UserNotificationSubscription mirrors the Doctrine
// `UserNotificationSubscription` entity: a Web Push subscription registered
// by a user's device.
type UserNotificationSubscription struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	UserID       uint   `gorm:"column:user_id;not null" json:"userId"`
	User         User   `gorm:"foreignKey:UserID" json:"-"`
	DeviceName   string `gorm:"column:device_name;size:255;not null" json:"deviceName"`
	Subscription string `gorm:"column:subscription;type:text;not null" json:"subscription"`
	UserAgent    string `gorm:"column:user_agent;size:255;not null" json:"userAgent"`
}

// TableName keeps the historical Doctrine default table name.
func (UserNotificationSubscription) TableName() string {
	return "user_notification_subscription"
}
