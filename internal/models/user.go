package models
import(
	"time"
	"gorm.io/gorm"
)
// Represents a user in the system.
type User struct{
	ID  	uint           `gorm:"primaryKey" json:"id"`
	Username string        `gorm:"unique;not null" json:"username"`
	Email   string        `gorm:"unique;not null" json:"email"`
	Password string        `gorm:"not null"`
	Premium bool 		`gorm:"default:false" json:"premium"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
// for QT frontend
type UserProfile struct{
	ID 		uint      `json:"id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	Premium  bool      `json:"premium"`
}

//Login Request
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required,min=6,max=32"`
}


type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=3,max=32"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6,max=32"`
}
type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Token   string `json:"token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	User   UserProfile `json:"user,omitempty"`
}
type RefreshTokenRequest struct {
	Token string `json:"refresh_token" validate:"required"`
}

