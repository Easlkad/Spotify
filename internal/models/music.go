package models
import (
	"time"
	
)

// Artist represents a music artist
type Artist struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Bio         string    `json:"bio"`
	ImageURL    string    `json:"image_url"`
	Verified    bool      `gorm:"default:false" json:"verified"`
	FollowCount int       `gorm:"default:0" json:"follow_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	// Relationships
	Albums []Album `gorm:"foreignKey:ArtistID" json:"albums,omitempty"`
	Songs  []Song  `gorm:"foreignKey:ArtistID" json:"songs,omitempty"`
}

// Album represents a music album
type Album struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"not null" json:"title"`
	Description string    `json:"description"`
	CoverURL    string    `json:"cover_url"`
	ReleaseDate time.Time `json:"release_date"`
	ArtistID    uint      `gorm:"not null" json:"artist_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	// Relationships
	Artist Artist `gorm:"foreignKey:ArtistID" json:"artist"`
	Songs  []Song `gorm:"foreignKey:AlbumID" json:"songs,omitempty"`
}

// Song represents a music track
type Song struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"not null" json:"title"`
	Duration    int       `gorm:"not null" json:"duration"` // in seconds
	FileURL     string    `gorm:"not null" json:"file_url"` // AWS S3 URL
	CoverURL    string    `json:"cover_url"`
	PlayCount   int       `gorm:"default:0" json:"play_count"`
	LikeCount   int       `gorm:"default:0" json:"like_count"`
	ArtistID    uint      `gorm:"not null" json:"artist_id"`
	AlbumID     uint      `json:"album_id"` // Optional, can be a single
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	// Relationships
	Artist Artist    `gorm:"foreignKey:ArtistID" json:"artist"`
	Album  *Album    `gorm:"foreignKey:AlbumID" json:"album,omitempty"`
	Genres []Genre   `gorm:"many2many:song_genres;" json:"genres,omitempty"`
}

// Genre represents a music genre
type Genre struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"unique;not null" json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	
	// Relationships
	Songs []Song `gorm:"many2many:song_genres;" json:"songs,omitempty"`
}

// UserSongLike represents a user's like on a song
type UserSongLike struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	SongID    uint      `gorm:"not null" json:"song_id"`
	CreatedAt time.Time `json:"created_at"`
	
	// Relationships
	Song Song `gorm:"foreignKey:SongID" json:"song"`
}

// PlayHistory represents user's listening history
type PlayHistory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	SongID    uint      `gorm:"not null" json:"song_id"`
	PlayedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"played_at"`
	Duration  int       `json:"duration"` // How long user listened
	
	// Relationships
	Song Song `gorm:"foreignKey:SongID" json:"song"`
}
// Request/Response DTOs

// UploadSongRequest for uploading new songs
type UploadSongRequest struct {
	Title       string `json:"title" validate:"required,min=1,max=100"`
	Duration    int    `json:"duration" validate:"required,min=1"`
	ArtistName  string `json:"artist_name" validate:"required,min=1,max=50"`
	AlbumTitle  string `json:"album_title,omitempty"`
	GenreNames  []string `json:"genre_names,omitempty"`
}

// SearchRequest for searching songs/artists/albums
type SearchRequest struct {
	Query  string `json:"query" validate:"required,min=1"`
	Type   string `json:"type" validate:"oneof=song artist album all"`
	Limit  int    `json:"limit" validate:"min=1,max=50"`
	Offset int    `json:"offset" validate:"min=0"`
}

// SearchResponse contains search results
type SearchResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		Songs   []Song   `json:"songs,omitempty"`
		Artists []Artist `json:"artists,omitempty"`
		Albums  []Album  `json:"albums,omitempty"`
		Total   int      `json:"total"`
	} `json:"data"`
}

// PopularSongsResponse for trending/popular content
type PopularSongsResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Songs   []Song `json:"songs"`
}

// SongDetailsResponse for detailed song information
type SongDetailsResponse struct {
	Success bool `json:"success"`
	Message string `json:"message"`
	Song    Song `json:"song"`
}

// ArtistDetailsResponse for detailed artist information
type ArtistDetailsResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Artist  Artist `json:"artist"`
}

// UserLikesResponse for user's liked songs
type UserLikesResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Songs   []Song `json:"songs"`
	Total   int    `json:"total"`
}

// PlayHistoryResponse for user's listening history
type PlayHistoryResponse struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	History []PlayHistory `json:"history"`
	Total   int           `json:"total"`
}