package models
import (
	"time"
	
)

// Additional models for social features
type Friendship struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	RequesterID uint      `gorm:"not null" json:"requester_id"`
	AddresseeID uint      `gorm:"not null" json:"addressee_id"`
	Status      string    `gorm:"default:'pending'" json:"status"` // pending, accepted, declined, blocked
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UserFollow struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	FollowerID uint      `gorm:"not null" json:"follower_id"`
	FollowedID uint      `gorm:"not null" json:"followed_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type ArtistFollow struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	ArtistID  uint      `gorm:"not null" json:"artist_id"`
	CreatedAt time.Time `json:"created_at"`
}

type UserActivity struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	ActivityType string   `gorm:"not null" json:"activity_type"` // liked_song, created_playlist, followed_artist, etc.
	TargetID    uint      `json:"target_id,omitempty"`
	TargetType  string    `json:"target_type,omitempty"` // song, playlist, artist, user
	CreatedAt   time.Time `json:"created_at"`
}