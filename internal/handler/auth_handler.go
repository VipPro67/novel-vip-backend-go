package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/middleware"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// POST /api/auth/signin
func (h *AuthHandler) Signin(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.svc.Login(req)
	if err != nil {
		switch err.Error() {
		case "user_not_found":
			resp.Fail(c, http.StatusNotFound, "User not found")
		case "email_not_verified":
			resp.Fail(c, http.StatusForbidden, "Please verify your email before signing in. We've sent you a fresh verification link.")
		case "invalid_credentials":
			resp.Fail(c, http.StatusUnauthorized, "Invalid username or password")
		default:
			resp.Fail(c, http.StatusInternalServerError, "An unexpected error occurred")
		}
		return
	}

	setTokenCookies(c, result)
	resp.OK(c, "User authenticated successfully", result.JwtResponse)
}

// POST /api/auth/signup
func (h *AuthHandler) Signup(c *gin.Context) {
	var req dto.SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.Register(req); err != nil {
		switch err.Error() {
		case "username_invalid":
			resp.Fail(c, http.StatusBadRequest, "Username can only contain letters and numbers")
		case "email_invalid":
			resp.Fail(c, http.StatusBadRequest, "Invalid email format")
		case "username_taken":
			resp.Fail(c, http.StatusBadRequest, "Username is already taken")
		case "email_taken":
			resp.Fail(c, http.StatusBadRequest, "Email is already in use")
		default:
			resp.Fail(c, http.StatusInternalServerError, "Registration failed")
		}
		return
	}
	resp.OK(c, "Account created. Check your inbox to verify your email before signing in.", "Verification email sent")
}

// GET /api/auth/verify-email?token=xxx
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if err := h.svc.VerifyEmail(token); err != nil {
		switch err.Error() {
		case "token_required":
			resp.Fail(c, http.StatusBadRequest, "Verification token is required")
		case "token_invalid":
			resp.Fail(c, http.StatusBadRequest, "Invalid or unknown verification token")
		case "already_verified":
			resp.OK(c, "Email is already verified. You can sign in now.", "Email already verified")
		case "token_expired":
			resp.Fail(c, http.StatusBadRequest, "This verification link has expired. We've sent a new link to your email.")
		default:
			resp.Fail(c, http.StatusInternalServerError, "Verification failed")
		}
		return
	}
	resp.OK(c, "Email verified successfully. You can now sign in.", "Email verified")
}

// POST /api/auth/refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, _ := c.Cookie("refreshToken")
	result, err := h.svc.RefreshAccessToken(refreshToken)
	if err != nil {
		switch err.Error() {
		case "refresh_token_required":
			resp.Fail(c, http.StatusBadRequest, "Refresh token is required")
		case "token_not_found", "token_expired":
			resp.Fail(c, http.StatusForbidden, "Refresh token is invalid or expired. Please sign in again.")
		default:
			resp.Fail(c, http.StatusInternalServerError, "Token refresh failed")
		}
		return
	}
	setTokenCookies(c, result)
	resp.OK(c, "Access token refreshed successfully", result.JwtResponse)
}

// POST /api/auth/signout
func (h *AuthHandler) Signout(c *gin.Context) {
	if userID, ok := middleware.GetCurrentUserID(c); ok {
		h.svc.Logout(userID)
	}
	clearTokenCookies(c)
	resp.OK[any](c, "You have been logged out!", nil)
}

// POST /api/auth/google/verify
func (h *AuthHandler) GoogleVerify(c *gin.Context) {
	var req dto.GoogleAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	info, err := h.svc.VerifyGoogleToken(req.Credential)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid Google credential")
		return
	}
	resp.OK(c, "Google account verified", info)
}

// POST /api/auth/google
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	var req dto.GoogleAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	result, err := h.svc.LoginWithGoogle(req.Credential)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Google authentication failed")
		return
	}
	setTokenCookies(c, result)
	resp.OK(c, "Authenticated with Google", result.JwtResponse)
}

// POST /api/auth/change-password
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Authentication required")
		return
	}
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.ChangePassword(userID, req); err != nil {
		switch err.Error() {
		case "invalid_old_password":
			resp.Fail(c, http.StatusBadRequest, "Old password is incorrect")
		case "password_mismatch":
			resp.Fail(c, http.StatusBadRequest, "New password and confirm password do not match")
		default:
			resp.Fail(c, http.StatusInternalServerError, "Password change failed")
		}
		return
	}
	resp.OK[any](c, "Password changed successfully", nil)
}

// ─── Cookie helpers ───────────────────────────────────────────────────────────

func setTokenCookies(c *gin.Context, result *service.AuthResult) {
	accessMaxAge := int(time.Until(result.AccessExpiry).Seconds())
	refreshMaxAge := int(time.Until(result.RefreshExpiry).Seconds())

	c.SetCookie("accessToken", result.AccessToken, accessMaxAge, "/", "", true, true)
	c.SetCookie("refreshToken", result.RefreshToken, refreshMaxAge, "/api/auth/refresh", "", true, true)
	// SameSite=None is needed for cross-origin credentials
	c.Header("Set-Cookie", c.Writer.Header().Get("Set-Cookie")+"; SameSite=None")
}

func clearTokenCookies(c *gin.Context) {
	c.SetCookie("accessToken", "", -1, "/", "", true, true)
	c.SetCookie("refreshToken", "", -1, "/api/auth/refresh", "", true, true)
}
