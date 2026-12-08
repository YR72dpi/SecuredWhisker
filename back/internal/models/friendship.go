package models

// Friendship mirrors the Doctrine `Friendship` entity: a (possibly pending)
// relation between two users.
type Friendship struct {
	ID            uint `gorm:"primaryKey" json:"id"`
	RequestFromID uint `gorm:"column:request_from_id;not null" json:"requestFromId"`
	RequestFrom   User `gorm:"foreignKey:RequestFromID" json:"-"`
	RequestToID   uint `gorm:"column:request_to_id;not null" json:"requestToId"`
	RequestTo     User `gorm:"foreignKey:RequestToID" json:"-"`
	IsAccepted    bool `gorm:"column:is_accepted;not null" json:"isAccepted"`
}

// TableName keeps the historical Doctrine default table name.
func (Friendship) TableName() string {
	return "friendship"
}
