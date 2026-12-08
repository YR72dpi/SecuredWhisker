package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"securedWhisker/back/internal/models"
)

// MessageRegisterRepository provides persistence operations for
// models.MessageRegister, mirroring Symfony's MessageRegisterRepository.
type MessageRegisterRepository struct {
	db *gorm.DB
}

func NewMessageRegisterRepository(db *gorm.DB) *MessageRegisterRepository {
	return &MessageRegisterRepository{db: db}
}

// Create persists a new message.
func (r *MessageRegisterRepository) Create(message *models.MessageRegister) error {
	return r.db.Create(message).Error
}

// GetMessages returns the ordered list of message payloads stored for the
// given room and recipient.
func (r *MessageRegisterRepository) GetMessages(roomID, forWhom string) ([]string, error) {
	var payloads []string
	err := r.db.
		Model(&models.MessageRegister{}).
		Select("message_payload").
		Where("room_id = ? AND for_whom = ?", roomID, forWhom).
		Order("id ASC").
		Pluck("message_payload", &payloads).Error
	return payloads, err
}

// DeleteOlderThan removes every message older than the given relative age
// expression (e.g. "-1 week", "-1 day"), mirroring
// MessageRegisterRepository::deleteOlderThanOneWeek. It returns the number
// of deleted rows.
func (r *MessageRegisterRepository) DeleteOlderThan(relativeAge string) (int64, error) {
	cutoff, err := parseRelativeAge(relativeAge)
	if err != nil {
		return 0, err
	}

	if cutoff.After(time.Now()) {
		return 0, fmt.Errorf(
			"you have set a message deletion date in the future: %q resolves to %s, which is after now",
			relativeAge, cutoff,
		)
	}

	result := r.db.Where("date_time IS NOT NULL AND date_time <= ?", cutoff).Delete(&models.MessageRegister{})
	return result.RowsAffected, result.Error
}
