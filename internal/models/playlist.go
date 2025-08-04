package models

import (
	"time"
)

// Playlist represents a user's playlist
type Playlist struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	IsPublic    bool      `gorm:"default:true" json:"is_public"`
	CoverURL    string    `json:"cover_url"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	SongCount   int       `gorm:"default:0" json:"song_count"`
	Duration    int       `gorm:"default:0" json:"duration"` // Total duration in seconds
	FollowCount int       `gorm:"default:0" json:"follow_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	// Relationships
	Songs     []PlaylistSong     `gorm:"foreignKey:PlaylistID" json:"songs,omitempty"`
	Followers []PlaylistFollower `gorm:"foreignKey:PlaylistID" json:"followers,omitempty"`
}

// PlaylistSong represents songs in a playlist with ordering
type PlaylistSong struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	PlaylistID uint      `gorm:"not null" json:"playlist_id"`
	SongID     uint      `gorm:"not null" json:"song_id"`
	Position   int       `gorm:"not null" json:"position"` // Order in playlist
	AddedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"added_at"`
	AddedBy    uint      `json:"added_by"` // User who added the song
	
	// Relationships
	Song Song `gorm:"foreignKey:SongID" json:"song"`
}

// PlaylistFollower represents users following a playlist
type PlaylistFollower struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	PlaylistID uint      `gorm:"not null" json:"playlist_id"`
	UserID     uint      `gorm:"not null" json:"user_id"`
	FollowedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"followed_at"`
}

// Request/Response DTOs

// CreatePlaylistRequest for creating new playlists
type CreatePlaylistRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	Description string `json:"description,omitempty" validate:"max=500"`
	IsPublic    bool   `json:"is_public"`
}

// UpdatePlaylistRequest for updating playlist details
type UpdatePlaylistRequest struct {
	Name        string `json:"name,omitempty" validate:"min=1,max=100"`
	Description string `json:"description,omitempty" validate:"max=500"`
	IsPublic    *bool  `json:"is_public,omitempty"`
}

// AddSongToPlaylistRequest for adding songs to playlists
type AddSongToPlaylistRequest struct {
	SongID   uint `json:"song_id" validate:"required"`
	Position int  `json:"position,omitempty"` // If 0, add to end
}

// ReorderSongsRequest for reordering songs in playlist
type ReorderSongsRequest struct {
	SongUpdates []struct {
		SongID      uint `json:"song_id" validate:"required"`
		NewPosition int  `json:"new_position" validate:"required,min=1"`
	} `json:"song_updates" validate:"required,min=1"`
}

// PlaylistResponse for playlist operations
type PlaylistResponse struct {
	Success  bool     `json:"success"`
	Message  string   `json:"message"`
	Playlist Playlist `json:"playlist"`
}

// PlaylistsResponse for multiple playlists
type PlaylistsResponse struct {
	Success   bool       `json:"success"`
	Message   string     `json:"message"`
	Playlists []Playlist `json:"playlists"`
	Total     int        `json:"total"`
}

// PlaylistSongsResponse for playlist songs
type PlaylistSongsResponse struct {
	Success  bool           `json:"success"`
	Message  string         `json:"message"`
	Songs    []PlaylistSong `json:"songs"`
	Total    int            `json:"total"`
	Duration int            `json:"duration"`
}

// PublicPlaylistsResponse for discovering public playlists
type PublicPlaylistsResponse struct {
	Success   bool       `json:"success"`
	Message   string     `json:"message"`
	Playlists []Playlist `json:"playlists"`
	Total     int        `json:"total"`
}
