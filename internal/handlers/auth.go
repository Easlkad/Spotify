package handlers
import (
	"encoding/json"
	"net/http"
	"Spotify/internal/auth"
	"Spotify/internal/middleware"
	"Spotify/internal/models"
	"strconv"

	"github.com/gorilla/mux"
)

// AuthHandler handles authentication requests
type AuthHandler struct {
	authService *auth.Service
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *auth.Service) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}
// Register handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	
	// Parse JSON request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.Username == "" || req.Email == "" || req.Password == "" {
		h.writeErrorResponse(w, "Username, email, and password are required", http.StatusBadRequest)
		return
	}

	// Register user
	response, err := h.authService.Register(req)
	if err != nil {
		h.writeErrorResponse(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Send response
	h.writeJSONResponse(w, response, http.StatusOK)
}
// Login handles user authentication
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	
	// Parse JSON request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.Username == "" || req.Password == "" {
		h.writeErrorResponse(w, "Username and password are required", http.StatusBadRequest)
		return
	}

	// Authenticate user
	response, err := h.authService.Login(req)
	if err != nil {
		h.writeErrorResponse(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Send response
	if response.Success {
		h.writeJSONResponse(w, response, http.StatusOK)
	} else {
		h.writeJSONResponse(w, response, http.StatusUnauthorized)
	}
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	/*
	var req models.RefreshTokenRequest
	
	// Parse JSON request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.Token == "" {
		h.writeErrorResponse(w, "Refresh token is required", http.StatusBadRequest)
		return
	}

	// Refresh token
	response, err := h.authService.RefreshToken(req)
	if err != nil {
		h.writeErrorResponse(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Send response
	if response.Success {
		h.writeJSONResponse(w, response, http.StatusOK)
	} else {
		h.writeJSONResponse(w, response, http.StatusUnauthorized)
	}
		*/
}
// GetProfile returns the current user's profile
func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	claims, ok := middleware.GetUserFromContext(r)
	if !ok {
		h.writeErrorResponse(w, "User context not found", http.StatusInternalServerError)
		return
	}

	// Get user profile
	profile, err := h.authService.GetUserProfile(claims.UserID)
	if err != nil {
		h.writeErrorResponse(w, "Failed to get user profile", http.StatusInternalServerError)
		return
	}

	// Send response
	response := map[string]interface{}{
		"success": true,
		"message": "Profile retrieved successfully",
		"user":    profile,
	}
	
	h.writeJSONResponse(w, response, http.StatusOK)
}

// Logout handles user logout (for Qt Quick apps, this mainly validates token)
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// For JWT tokens, logout is handled client-side by removing the token
	// Here we just validate the token exists and respond
	_, ok := middleware.GetUserFromContext(r)
	if !ok {
		h.writeErrorResponse(w, "User context not found", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Logout successful",
	}
	
	h.writeJSONResponse(w, response, http.StatusOK)
}

// ValidateToken endpoint for Qt Quick to check token validity
func (h *AuthHandler) ValidateToken(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	claims, ok := middleware.GetUserFromContext(r)
	if !ok {
		h.writeErrorResponse(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Token is valid",
		"user": map[string]interface{}{
			"id":       claims.UserID,
			"username": claims.Username,
			"email":    claims.Email,
			"premium":  claims.Premium,
		},
	}
	
	h.writeJSONResponse(w, response, http.StatusOK)
}

// Health check endpoint
func (h *AuthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"success": true,
		"message": "Auth service is healthy",
		"service": "spotify-clone-auth",
	}
	
	h.writeJSONResponse(w, response, http.StatusOK)
}

// GetUserByID returns user profile by ID (admin or self only)
func (h *AuthHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := middleware.GetUserFromContext(r)
	if !ok {
		h.writeErrorResponse(w, "User context not found", http.StatusInternalServerError)
		return
	}

	// Get user ID from URL
	vars := mux.Vars(r)
	userIDStr, exists := vars["id"]
	if !exists {
		h.writeErrorResponse(w, "User ID required", http.StatusBadRequest)
		return
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		h.writeErrorResponse(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Check if user is requesting their own profile
	if claims.UserID != uint(userID) {
		h.writeErrorResponse(w, "Access denied", http.StatusForbidden)
		return
	}

	// Get user profile
	profile, err := h.authService.GetUserProfile(uint(userID))
	if err != nil {
		h.writeErrorResponse(w, "User not found", http.StatusNotFound)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "User profile retrieved successfully",
		"user":    profile,
	}
	
	h.writeJSONResponse(w, response, http.StatusOK)
}

// Helper methods for response handling

// writeJSONResponse writes a JSON response
func (h *AuthHandler) writeJSONResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// writeErrorResponse writes a JSON error response
func (h *AuthHandler) writeErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	response := map[string]interface{}{
		"success": false,
		"message": message,
		"error":   true,
	}
	
	h.writeJSONResponse(w, response, statusCode)
}

