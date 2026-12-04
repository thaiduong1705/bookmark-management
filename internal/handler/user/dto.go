package user

import (
	"bookmark-management/internal/handler/response"
)

// RegisterRequest is the request body for registering a user.
type RegisterRequest struct {
	DisplayName string `json:"display_name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required"`
	Username    string `json:"username" binding:"required"`
}

// RegisterResponse is the body returned after a user registers.
type RegisterResponse struct {
	response.Message
	Data RegisterData `json:"data"`
}

// RegisterData holds the public details of a user.
type RegisterData struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// LoginRequest is the request body for logging in.
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse is the body returned after a successful login; Data holds the access token.
type LoginResponse struct {
	response.Message
	Data string `json:"data,omitempty"`
}

// MyInfoResponse is the body returned for the authenticated user's profile.
type MyInfoResponse struct {
	response.Message
	Data RegisterData `json:"data,omitempty"`
}

// UpdateMyInfoRequest is the request body for updating the authenticated user's profile.
type UpdateMyInfoRequest struct {
	Email       string `json:"email" binding:"omitempty,email"`
	DisplayName string `json:"display_name"`
}
