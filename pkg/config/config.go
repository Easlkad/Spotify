package config
import(
	"os"
	"strconv"
	"time")

type Config struct{
	Server ServerConfig
	Database DatabaseConfig
	AWS AWSConfig
	JWT JWTConfig
	Redis RedisConfig
	CORS CORSConfig
	Services ServicesConfig
}

type ServerConfig struct {
	Host string
	Port string
	ReadTimeout time.Duration
	WriteTimeout time.Duration
}

type DatabaseConfig struct {
	Host string
	Port string
	User string
	Password string
	Name string
	SSLMode string
	MaxOpenConns int
	MaxIdleConns int
	ConnMaxLifetime time.Duration
}

type JWTConfig struct {
	SecretKey              string
	AccessTokenDuration  time.Duration
	RefreshTokenDuration time.Duration
}
type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
}
type AWSConfig struct {
	Region          string
	S3Bucket       string
	AccessKeyID    string
	SecretAccessKey string
	CloudFrontURL string
}
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

type ServicesConfig struct {
	AuthService           string
	MusicService          string
	PlaylistService       string
	RecommendationService string
	SocialService         string
	ChatService           string
	MediaService          string
	SearchService         string
	AnalyticsService      string
	NotificationService   string
}
// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	return &Config{
		Server: ServerConfig{
			Host:         getEnv("SERVER_HOST", "localhost"),
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  getDurationEnv("SERVER_READ_TIMEOUT", 10*time.Second),
			WriteTimeout: getDurationEnv("SERVER_WRITE_TIMEOUT", 10*time.Second),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "5432"),
			User:            getEnv("DB_USER", "postgres"),
			Password:        getEnv("DB_PASSWORD", "admin"),
			Name:            getEnv("DB_NAME", "Spotify"),
			SSLMode:         getEnv("DB_SSLMODE", "disable"),
			MaxIdleConns:    getIntEnv("DB_MAX_IDLE_CONNS", 10),
			MaxOpenConns:    getIntEnv("DB_MAX_OPEN_CONNS", 100),
			ConnMaxLifetime: getDurationEnv("DB_CONN_MAX_LIFETIME", time.Hour),
		},
		JWT: JWTConfig{
			SecretKey:            getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
			AccessTokenDuration:  getDurationEnv("JWT_ACCESS_DURATION", 15*time.Minute),
			RefreshTokenDuration: getDurationEnv("JWT_REFRESH_DURATION", 7*24*time.Hour),
		},
		CORS: CORSConfig{
			AllowedOrigins: []string{"http://localhost:3000", "http://localhost:8080"},
			AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		},
		AWS: AWSConfig{
			Region:          getEnv("AWS_REGION", "us-east-1"),
			AccessKeyID:     getEnv("AWS_ACCESS_KEY_ID", ""),
			SecretAccessKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
			S3Bucket:        getEnv("AWS_S3_BUCKET", "spotify-clone-music"),
			CloudFrontURL:   getEnv("AWS_CLOUDFRONT_URL", ""),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getIntEnv("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getIntEnv("REDIS_DB", 0),
		},
		Services: ServicesConfig{
			AuthService:           getEnv("AUTH_SERVICE_URL", "http://localhost:8080"),
			MusicService:          getEnv("MUSIC_SERVICE_URL", "http://localhost:8081"),
			PlaylistService:       getEnv("PLAYLIST_SERVICE_URL", "http://localhost:8082"),
			RecommendationService: getEnv("RECOMMENDATION_SERVICE_URL", "http://localhost:8083"),
			SocialService:         getEnv("SOCIAL_SERVICE_URL", "http://localhost:8084"),
			ChatService:           getEnv("CHAT_SERVICE_URL", "http://localhost:8085"),
			MediaService:          getEnv("MEDIA_SERVICE_URL", "http://localhost:8086"),
			SearchService:         getEnv("SEARCH_SERVICE_URL", "http://localhost:8087"),
			AnalyticsService:      getEnv("ANALYTICS_SERVICE_URL", "http://localhost:8088"),
			NotificationService:   getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8089"),
		},
	}, nil
}

//Helper functions to get environment variables with defaults
func getEnv(key,defaultValue string) string{
	if value:= os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
