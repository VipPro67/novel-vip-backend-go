package dto

// ─── Auth DTOs ────────────────────────────────────────────────────────────────

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type SignupRequest struct {
	Email    string   `json:"email" binding:"required,email"`
	Username string   `json:"username" binding:"required"`
	Role     []string `json:"role,omitempty"`
	Password string   `json:"password" binding:"required"`
}

type ChangePasswordRequest struct {
	OldPassword     string `json:"oldPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required"`
	ConfirmPassword string `json:"confirmPassword" binding:"required"`
}

func (r ChangePasswordRequest) PasswordsMatch() bool {
	return r.NewPassword == r.ConfirmPassword
}

type GoogleAuthRequest struct {
	Credential string `json:"credential" binding:"required"`
}

// ─── Auth Responses ───────────────────────────────────────────────────────────

type JwtResponse struct {
	ID                    string   `json:"id"`
	Username              string   `json:"username"`
	Email                 string   `json:"email"`
	Roles                 []string `json:"roles"`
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
