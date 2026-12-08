package models

// User mirrors the Doctrine `user` entity: application accounts, their
// hashed password, RSA public key and relations to friendships / push
// notification subscriptions.
type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"column:username;size:180;uniqueIndex:uniq_identifier_username;not null" json:"username"`
	Password string `gorm:"column:password;not null" json:"-"`
	// PublicKey is the user's RSA public key (base64/PEM), used by peers to
	// encrypt messages for this user.
	PublicKey string `gorm:"column:public_key;type:text;not null" json:"publicKey"`
	// Uniqid is a public, non-sequential identifier shared with other users
	// (e.g. to send friend requests) instead of the numeric primary key.
	Uniqid string `gorm:"column:uniqid;size:255;not null" json:"uniqid"`

	FriendshipsFrom               []Friendship                   `gorm:"foreignKey:RequestFromID" json:"-"`
	FriendshipsTo                 []Friendship                   `gorm:"foreignKey:RequestToID" json:"-"`
	UserNotificationSubscriptions []UserNotificationSubscription `gorm:"foreignKey:UserID" json:"-"`
}

// TableName forces the quoted "user" table name (reserved keyword in
// PostgreSQL), matching the Symfony `#[ORM\Table(name: '`user`')]` mapping.
func (User) TableName() string {
	return "user"
}

// Roles returns the user's roles, always including ROLE_USER, mirroring
// User::getRoles() in the Symfony entity.
func (u User) Roles() []string {
	return []string{"ROLE_USER"}
}
