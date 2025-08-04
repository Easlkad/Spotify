package models

import (
	"time"
)

// ChatRoom represents a group chat or private conversation
type ChatRoom struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `json:"name,omitempty"`        // Only for group chats
	Description string    `json:"description,omitempty"` // Only for group chats
	IsPrivate   bool      `gorm:"default:true" json:"is_private"`
	RoomType    string    `gorm:"not null" json:"room_type"` // "private", "group", "public"
	CreatedBy   uint      `gorm:"not null" json:"created_by"`
	ImageURL    string    `json:"image_url,omitempty"`
	LastMessage *Message  `gorm:"foreignKey:RoomID" json:"last_message,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	// Relationships
	Members  []RoomMember `gorm:"foreignKey:RoomID" json:"members,omitempty"`
	Messages []Message    `gorm:"foreignKey:RoomID" json:"messages,omitempty"`
}

// RoomMember represents users in a chat room
type RoomMember struct {
	ID       uint      `gorm:"primaryKey" json:"id"`
	RoomID   uint      `gorm:"not null" json:"room_id"`
	UserID   uint      `gorm:"not null" json:"user_id"`
	Role     string    `gorm:"default:'member'" json:"role"` // "admin", "member"
	JoinedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"joined_at"`
	LastSeen time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"last_seen"`
	
	// Relationships
	Room ChatRoom `gorm:"foreignKey:RoomID" json:"room,omitempty"`
}

// Message represents a chat message
type Message struct {
	ID        uint         `gorm:"primaryKey" json:"id"`
	RoomID    uint         `gorm:"not null" json:"room_id"`
	SenderID  uint         `gorm:"not null" json:"sender_id"`
	Content   string       `gorm:"not null" json:"content"`
	Type      string       `gorm:"default:'text'" json:"type"` // "text", "image", "audio", "song_share", "playlist_share"
	MediaURL  string       `json:"media_url,omitempty"`
	Metadata  string       `json:"metadata,omitempty"` // JSON for song/playlist shares
	ReplyToID *uint        `json:"reply_to_id,omitempty"`
	IsEdited  bool         `gorm:"default:false" json:"is_edited"`
	SentAt    time.Time    `gorm:"default:CURRENT_TIMESTAMP" json:"sent_at"`
	
	// Relationships
	Room    ChatRoom `gorm:"foreignKey:RoomID" json:"room,omitempty"`
	ReplyTo *Message `gorm:"foreignKey:ReplyToID" json:"reply_to,omitempty"`
	Reactions []MessageReaction `gorm:"foreignKey:MessageID" json:"reactions,omitempty"`
}

// MessageReaction represents emoji reactions to messages
type MessageReaction struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MessageID uint      `gorm:"not null" json:"message_id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	Emoji     string    `gorm:"not null" json:"emoji"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

// Request/Response DTOs

// CreateRoomRequest for creating new chat rooms
type CreateRoomRequest struct {
	Name        string   `json:"name,omitempty" validate:"max=50"`
	Description string   `json:"description,omitempty" validate:"max=200"`
	RoomType    string   `json:"room_type" validate:"required,oneof=private group public"`
	Members     []uint   `json:"members,omitempty"` // User IDs to add
}

// SendMessageRequest for sending messages
type SendMessageRequest struct {
	RoomID    uint   `json:"room_id" validate:"required"`
	Content   string `json:"content" validate:"required,max=1000"`
	Type      string `json:"type" validate:"oneof=text image audio song_share playlist_share"`
	MediaURL  string `json:"media_url,omitempty"`
	Metadata  string `json:"metadata,omitempty"`
	ReplyToID *uint  `json:"reply_to_id,omitempty"`
}

// GetMessagesRequest for retrieving chat messages
type GetMessagesRequest struct {
	RoomID uint `json:"room_id" validate:"required"`
	Limit  int  `json:"limit" validate:"min=1,max=100"`
	Offset int  `json:"offset" validate:"min=0"`
	Before *uint `json:"before,omitempty"` // Message ID to get messages before
}

// WebSocket message types
type WSMessage struct {
	Type    string      `json:"type"`
	Data    interface{} `json:"data"`
	RoomID  uint        `json:"room_id,omitempty"`
	UserID  uint        `json:"user_id,omitempty"`
}

// Different WebSocket message types
const (
	WSMessageTypeJoinRoom    = "join_room"
	WSMessageTypeLeaveRoom   = "leave_room"
	WSMessageTypeNewMessage  = "new_message"
	WSMessageTypeTyping      = "typing"
	WSMessageTypeStopTyping  = "stop_typing"
	WSMessageTypeUserOnline  = "user_online"
	WSMessageTypeUserOffline = "user_offline"
	WSMessageTypeError       = "error"
)

// Response DTOs

// ChatRoomResponse for room operations
type ChatRoomResponse struct {
	Success bool     `json:"success"`
	Message string   `json:"message"`
	Room    ChatRoom `json:"room"`
}

// ChatRoomsResponse for multiple rooms
type ChatRoomsResponse struct {
	Success bool       `json:"success"`
	Message string     `json:"message"`
	Rooms   []ChatRoom `json:"rooms"`
	Total   int        `json:"total"`
}

// MessagesResponse for chat messages
type MessagesResponse struct {
	Success  bool      `json:"success"`
	Message  string    `json:"message"`
	Messages []Message `json:"messages"`
	Total    int       `json:"total"`
	HasMore  bool      `json:"has_more"`
}

// MessageResponse for single message operations
type MessageResponse struct {
	Success bool    `json:"success"`
	Message string  `json:"message"`
	Data    Message `json:"data"`
}

// TypingIndicator for typing status
type TypingIndicator struct {
	RoomID   uint   `json:"room_id"`
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	IsTyping bool   `json:"is_typing"`
}

// OnlineStatus for user online status
type OnlineStatus struct {
	UserID   uint      `json:"user_id"`
	Username string    `json:"username"`
	IsOnline bool      `json:"is_online"`
	LastSeen time.Time `json:"last_seen"`
}
