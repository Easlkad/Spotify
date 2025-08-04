package models

import (
	"time"
)

// UploadedFile represents a file uploaded to S3
type UploadedFile struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	OriginalName string    `gorm:"not null" json:"original_name"`
	S3Key        string    `gorm:"unique;not null" json:"s3_key"`
	S3URL        string    `gorm:"not null" json:"s3_url"`
	FileType     string    `gorm:"not null" json:"file_type"` // audio, image, video
	MimeType     string    `gorm:"not null" json:"mime_type"`
	FileSize     int64     `gorm:"not null" json:"file_size"` // in bytes
	Duration     int       `json:"duration,omitempty"`        // for audio files in seconds
	UploaderID   uint      `gorm:"not null" json:"uploader_id"`
	IsPublic     bool      `gorm:"default:false" json:"is_public"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// AudioMetadata represents metadata for audio files
type AudioMetadata struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	FileID     uint   `gorm:"unique;not null" json:"file_id"`
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	Album      string `json:"album"`
	Genre      string `json:"genre"`
	Year       int    `json:"year"`
	TrackNum   int    `json:"track_number"`
	Duration   int    `json:"duration"` // in seconds
	Bitrate    int    `json:"bitrate"`  // in kbps
	SampleRate int    `json:"sample_rate"`
	
	// Relationships
	File UploadedFile `gorm:"foreignKey:FileID" json:"file"`
}

// Request/Response DTOs

// UploadResponse for file upload operations
type UploadResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	File    UploadedFile `json:"file"`
}

// PresignedURLRequest for getting presigned upload URLs
type PresignedURLRequest struct {
	FileName string `json:"file_name" validate:"required"`
	FileType string `json:"file_type" validate:"required,oneof=audio image video"`
	FileSize int64  `json:"file_size" validate:"required,min=1"`
}

// PresignedURLResponse for presigned upload URLs
type PresignedURLResponse struct {
	Success       bool              `json:"success"`
	Message       string            `json:"message"`
	UploadURL     string            `json:"upload_url"`
	FileKey       string            `json:"file_key"`
	ExpiresIn     int               `json:"expires_in"` // seconds
	RequiredFields map[string]string `json:"required_fields,omitempty"`
}

// ProcessAudioRequest for processing uploaded audio files
type ProcessAudioRequest struct {
	FileKey  string `json:"file_key" validate:"required"`
	Title    string `json:"title" validate:"required"`
	Artist   string `json:"artist" validate:"required"`
	Album    string `json:"album,omitempty"`
	Genre    string `json:"genre,omitempty"`
}

// FileListResponse for listing files
type FileListResponse struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Files   []UploadedFile `json:"files"`
	Total   int            `json:"total"`
}

// StreamingURLResponse for getting streaming URLs
type StreamingURLResponse struct {
	Success     bool   `json:"success"`
	Message     string `json:"message"`
	StreamingURL string `json:"streaming_url"`
	ExpiresIn   int    `json:"expires_in"`
}
