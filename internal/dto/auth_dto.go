package dto

// AdminLoginRequest represents admin login request
type AdminLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// CustomerLoginRequest represents customer login request
type CustomerLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// CustomerSignupRequest represents customer signup request
type CustomerSignupRequest struct {
	Name     string `json:"name" binding:"required,min=2"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Phone    string `json:"phone" binding:"required"`
}

// LoginResponse represents login response
type LoginResponse struct {
	Success   bool   `json:"success"`
	Token     string `json:"token"`
	Email     string `json:"email,omitempty"`
	Name      string `json:"name,omitempty"`
	Phone     string `json:"phone,omitempty"`
	ExpiresIn int    `json:"expires_in"`
}

// SDKAuthRequest represents SDK authentication request
type SDKAuthRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// SDKAuthResponse represents SDK authentication response
type SDKAuthResponse struct {
	Success   bool   `json:"success"`
	APIKey    string `json:"api_key"`
	Token     string `json:"token,omitempty"`
	Name      string `json:"name,omitempty"`
	Phone     string `json:"phone,omitempty"`
	ExpiresIn int    `json:"expires_in"`
}
