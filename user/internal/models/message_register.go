package models

import "time"

// MessageRegister mirrors the Doctrine `MessageRegister` entity: an
// encrypted message payload stored temporarily for a given room/recipient
// until it is collected and purged.
type MessageRegister struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	RoomID         string    `gorm:"column:room_id;size:255;not null" json:"roomId"`
	DateTime       time.Time `gorm:"column:date_time;not null" json:"dateTime"`
	MessagePayload string    `gorm:"column:message_payload;type:text;not null" json:"messagePayload"`
	ForWhom        string    `gorm:"column:for_whom;size:255;not null" json:"forWhom"`
}

// TableName keeps the historical Doctrine default table name.
func (MessageRegister) TableName() string {
	return "message_register"
}
