package main 
import (
	"fmt"
	"log"
	"net/http"
	"Spotify/internal/auth"
	"Spotify/internal/database"
	"Spotify/internal/handlers"
	"Spotify/internal/middleware"
	"Spotify/pkg/config"

	"github.com/gorilla/mux"
)


func main(){
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	// Initialize database
	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	// Initialize services
	authService := auth.NewService(cfg, db.GetDB())

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Setup router
	router := setupRouter(authHandler, authMiddleware)

	// Server configuration
	serverAddr := fmt.Sprintf(":%s", cfg.Server.Port)

	log.Printf("🎵 Spotify Clone Auth Service starting on port %s", cfg.Server.Port)
	log.Printf("📊 Database: %s", cfg.Database.Host)
	log.Printf("🔐 JWT Secret: %s", cfg.JWT.SecretKey[:10]+"...")
	log.Printf("🌐 CORS Origin: %s", cfg.CORS.AllowedOrigins)

	// Start server
	server := &http.Server{
		Addr:    serverAddr,
		Handler: router,
	}

	log.Printf("🚀 Server running at http://localhost%s", serverAddr)
	log.Printf("📱 Ready for Qt Quick connections!")
	
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// setupRouter configures all routes and middleware
func setupRouter(authHandler *handlers.AuthHandler, authMiddleware *middleware.AuthMiddleware) *mux.Router {
	router := mux.NewRouter()

	// Apply global middleware
	router.Use(authMiddleware.CORS)
	router.Use(authMiddleware.Logging)

	// API v1 routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Public routes (no authentication required)
	public := api.PathPrefix("/auth").Subrouter()
	public.HandleFunc("/register", authHandler.Register).Methods("POST", "OPTIONS")
	public.HandleFunc("/login", authHandler.Login).Methods("POST", "OPTIONS")
	public.HandleFunc("/health", authHandler.Health).Methods("GET", "OPTIONS")

	// Protected routes (authentication required)
	protected := api.PathPrefix("/auth").Subrouter()
	protected.Use(authMiddleware.RequireAuth)
	protected.HandleFunc("/profile", authHandler.GetProfile).Methods("GET", "OPTIONS")
	protected.HandleFunc("/validate", authHandler.ValidateToken).Methods("GET", "OPTIONS")
	protected.HandleFunc("/logout", authHandler.Logout).Methods("POST", "OPTIONS")
	protected.HandleFunc("/user/{id:[0-9]+}", authHandler.GetUserByID).Methods("GET", "OPTIONS")

	// Add a root handler for Qt Quick testing
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        
        // Simple JSON encoding for root endpoint
        fmt.Fprintf(w, `{
            "service": "Spotify Clone Authentication Service",
            "version": "1.0.0",
            "status": "running",
            "message": "Ready for Qt Quick connections",
            "endpoints": {
                "public": [
                    "POST /api/v1/auth/register",
                    "POST /api/v1/auth/login",
                    "GET  /api/v1/auth/health"
                ],
                "protected": [
                    "GET  /api/v1/auth/profile",
                    "GET  /api/v1/auth/validate",
                    "POST /api/v1/auth/logout",
                    "GET  /api/v1/auth/user/{id}"
                ]
            }
        }`)
    }).Methods("GET", "OPTIONS")

	return router
}