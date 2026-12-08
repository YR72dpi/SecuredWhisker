package repository

import (
	"errors"

	"gorm.io/gorm"

	"securedWhisker/user/internal/models"
)

// FriendshipRepository provides persistence operations for
// models.Friendship, mirroring Symfony's FriendshipRepository.
type FriendshipRepository struct {
	db *gorm.DB
}

func NewFriendshipRepository(db *gorm.DB) *FriendshipRepository {
	return &FriendshipRepository{db: db}
}

// FindUserContacts returns every accepted friendship involving the given
// user (as requester or requestee), with both ends preloaded.
func (r *FriendshipRepository) FindUserContacts(userID uint) ([]models.Friendship, error) {
	var friendships []models.Friendship
	err := r.db.
		Preload("RequestFrom").
		Preload("RequestFrom.UserNotificationSubscriptions").
		Preload("RequestTo").
		Preload("RequestTo.UserNotificationSubscriptions").
		Where("(request_from_id = ? OR request_to_id = ?) AND is_accepted = ?", userID, userID, true).
		Find(&friendships).Error
	return friendships, err
}

// FindRelation returns the friendship(s) between two users, in either
// direction, regardless of acceptance state.
func (r *FriendshipRepository) FindRelation(user1ID, user2ID uint) ([]models.Friendship, error) {
	var friendships []models.Friendship
	err := r.db.
		Where("(request_from_id = ? AND request_to_id = ?) OR (request_from_id = ? AND request_to_id = ?)",
			user1ID, user2ID, user2ID, user1ID).
		Find(&friendships).Error
	return friendships, err
}

// FindPendingRequestsTo returns pending (not yet accepted) friend requests
// addressed to the given user.
func (r *FriendshipRepository) FindPendingRequestsTo(userID uint) ([]models.Friendship, error) {
	var friendships []models.Friendship
	err := r.db.
		Preload("RequestFrom").
		Where("is_accepted = ? AND request_to_id = ?", false, userID).
		Find(&friendships).Error
	return friendships, err
}

// FindOneByRequestFromAndTo returns the friendship from `fromID` to `toID`,
// if any.
func (r *FriendshipRepository) FindOneByRequestFromAndTo(fromID, toID uint) (*models.Friendship, error) {
	var friendship models.Friendship
	err := r.db.Where("request_from_id = ? AND request_to_id = ?", fromID, toID).First(&friendship).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &friendship, nil
}

// Create persists a new friendship.
func (r *FriendshipRepository) Create(friendship *models.Friendship) error {
	return r.db.Create(friendship).Error
}

// Save persists changes made to an existing friendship.
func (r *FriendshipRepository) Save(friendship *models.Friendship) error {
	return r.db.Save(friendship).Error
}

// Delete removes a friendship.
func (r *FriendshipRepository) Delete(friendship *models.Friendship) error {
	return r.db.Delete(friendship).Error
}
