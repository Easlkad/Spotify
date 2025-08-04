package auth
import(
	"errors"
	"fmt"
	
	"Spotify/internal/models"
	"Spotify/pkg/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct{
	DB *gorm.DB
	Config *config.Config
}

type Claims struct{
	UserID uint `json:"user_id"`
	Username string `json:"username"`
	Email string `json:"email"`
	Premium bool `json:"premium"`
	jwt.RegisteredClaims
}
// NewService creates a new auth service
func NewService(cfg *config.Config, db *gorm.DB) *Service {
	return &Service{
		DB: db,
		Config: cfg,
	}
}

func (s *Service) Register(req models.RegisterRequest) (*models.AuthResponse, error){
	//Check if user already exists
	var existingUser models.User
	if err := s.DB.Where("username = ? OR email = ?", req.Username, req.Email).First(&existingUser).Error; err != nil {
		return &models.AuthResponse{
			Success: false,
			Message: "User already exists",
		}, nil
	}
	//Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}
	//Create new user
	newUser := models.User{
		Username: req.Username,
		Email: req.Email,
		Password: string(hashedPassword),
		Premium: false, // Default to false
	}
	if err := s.DB.Create(&newUser).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	//Generate JWT token
	accessToken, refreshToken, err := s.generateTokens(&newUser)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}
	return &models.AuthResponse{
		Success: true,
		Message: "User registered successfully",
		Token:   accessToken,
		User: models.UserProfile{
			ID:       newUser.ID,
			Username: newUser.Username,
			Email:    newUser.Email,
			Premium:  newUser.Premium,
		},
		RefreshToken: refreshToken,
	}, nil

}


//Login authenticates a user and returns an auth response
func (s *Service) Login(req models.LoginRequest) (*models.AuthResponse, error) {
	var user models.User
	if err := s.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.AuthResponse{
				Success: false,
				Message: "Invalid username or password",
			}, nil
		}
		return nil, fmt.Errorf("failed to find user: %w", err)

	}
	//Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return &models.AuthResponse{
			Success: false,
			Message: "Invalid username or password",
		}, nil
	}
	//Generate JWT token
	accessToken, refreshToken, err := s.generateTokens(&user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}
	return &models.AuthResponse{
		Success: true,
		Message: "Login successful",
		Token:   accessToken,
		User: models.UserProfile{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			Premium:  user.Premium,
			
		},
		RefreshToken: refreshToken,
	}, nil


}

//Validate Token validates the JWT token and returns the user ID
func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.Config.JWT.SecretKey), nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}


//GetUserProfile gets user profile by ID
func (s *Service) GetUserProfile(userID uint) (*models.UserProfile, error) {
	var user models.User
	if err := s.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	return &models.UserProfile{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Premium:  user.Premium,

	}, nil

}
// generateTokens generates access and refresh tokens
func (s *Service) generateTokens(user *models.User) (string, string, error) {
	// Access token
	accessClaims := Claims{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
		Premium:  user.Premium,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.Config.JWT.AccessTokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "spotify-clone-auth",
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(s.Config.JWT.SecretKey))
	if err != nil {
		return "", "", err
	}

	// Refresh token (longer duration, minimal claims)
	refreshClaims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.Config.JWT.RefreshTokenDuration)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "spotify-clone-auth",
		Subject:   fmt.Sprintf("%d", user.ID),
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(s.Config.JWT.SecretKey))
	if err != nil {
		return "", "", err
	}

	return accessTokenString, refreshTokenString, nil
}

