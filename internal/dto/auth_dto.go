package dto

// ─── Auth DTOs ────────────────────────────────────────────────────────────────

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type SignupRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=120"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6,max=120"`
}

type GoogleAuthRequest struct {
	Credential string `json:"credential" binding:"required"`
}

// ─── Auth Responses ───────────────────────────────────────────────────────────

type JwtResponse struct {
	ID                  string   `json:"id"`
	Username            string   `json:"username"`
	Email               string   `json:"email"`
	Roles               []string `json:"roles"`
	AccessTokenExpiresAt  string   `json:"accessTokenExpiresAt"`
	RefreshTokenExpiresAt string   `json:"refreshTokenExpiresAt"`
}

type GoogleAccountInfo struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"emailVerified"`
	FullName      string `json:"fullName"`
	Avatar        string `json:"avatar"`
	Subject       string `json:"subject"`
}
