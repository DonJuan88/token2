package models


// RegisterRequest — payload from frontend
type RegisterRequest struct {
	Username        string `json:"username"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

// LoginRequest — for login later
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
