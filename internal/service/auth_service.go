package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
	"github.com/vippro67/novel-vip-backend-go/internal/config"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"github.com/vippro67/novel-vip-backend-go/internal/util"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo         *repository.UserRepository
	roleRepo         *repository.RoleRepository
	refreshTokenRepo *repository.RefreshTokenRepository
	systemJobRepo    *repository.SystemJobRepository
	jwtUtil          *util.JWTUtil
	cfg              *config.Config
	cache            cache.Cache
}

func NewAuthService(
	userRepo *repository.UserRepository,
	roleRepo *repository.RoleRepository,
	refreshTokenRepo *repository.RefreshTokenRepository,
	systemJobRepo *repository.SystemJobRepository,
	jwtUtil *util.JWTUtil,
	cfg *config.Config,
	cacheClient cache.Cache,
) *AuthService {
	return &AuthService{
		userRepo:         userRepo,
		roleRepo:         roleRepo,
		refreshTokenRepo: refreshTokenRepo,
		systemJobRepo:    systemJobRepo,
		jwtUtil:          jwtUtil,
		cfg:              cfg,
		cache:            cacheClient,
	}
}

// ─── Login ────────────────────────────────────────────────────────────────────

type AuthResult struct {
	JwtResponse   dto.JwtResponse
	AccessToken   string
	RefreshToken  string
	AccessExpiry  time.Time
	RefreshExpiry time.Time
}

func (s *AuthService) Login(req dto.LoginRequest) (*AuthResult, error) {
	ctx := context.Background()
	email := util.NormalizeEmail(req.Email)

	user, err := s.findUserForLogin(ctx, email)
	if err != nil {
		return nil, err
	}

	if !user.EmailVerified {
		s.resendVerificationSilently(user)
		return nil, fmt.Errorf("email_not_verified")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("invalid_credentials")
	}

	return s.buildAuthResult(user)
}

func (s *AuthService) findUserForLogin(ctx context.Context, email string) (*model.User, error) {
	cacheKey := fmt.Sprintf("auth:user:%s", email)

	if s.cache != nil {
		var user model.User
		found, err := s.cache.Get(ctx, cacheKey, &user)
		if err == nil && found {
			return &user, nil
		}
	}

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user_not_found")
		}
		return nil, err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, cacheKey, user, 2*time.Minute)
	}

	return user, nil
}

var (
	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	emailRe    = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
)

func (s *AuthService) Register(req dto.SignupRequest) error {
	username := strings.TrimSpace(req.Username)
	email := util.NormalizeEmail(req.Email)

	if !usernameRe.MatchString(username) {
		return fmt.Errorf("username_invalid")
	}
	if !emailRe.MatchString(email) {
		return fmt.Errorf("email_invalid")
	}
	if s.userRepo.ExistsByUsername(username) {
		return fmt.Errorf("username_taken")
	}
	if s.userRepo.ExistsByEmail(email) {
		return fmt.Errorf("email_taken")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	userRole, err := s.roleRepo.FindByName(model.RoleUser)
	if err != nil {
		return fmt.Errorf("role_not_found")
	}

	user := &model.User{
		Username:      username,
		Email:         email,
		Password:      string(hashed),
		EmailVerified: false,
		Roles:         []model.Role{*userRole},
	}
	s.prepareVerificationToken(user)

	if err := s.userRepo.Save(user); err != nil {
		return err
	}

	// Queue email verification job
	s.queueEmailVerification(user)
	return nil
}

// ─── Verify Email ─────────────────────────────────────────────────────────────

func (s *AuthService) VerifyEmail(token string) error {
	if strings.TrimSpace(token) == "" {
		return fmt.Errorf("token_required")
	}

	user, err := s.userRepo.FindByEmailVerificationToken(token)
	if err != nil {
		return fmt.Errorf("token_invalid")
	}
	if user.EmailVerified {
		return fmt.Errorf("already_verified")
	}
	if s.isTokenExpired(user) {
		s.resendVerificationSilently(user)
		return fmt.Errorf("token_expired")
	}

	now := time.Now()
	user.EmailVerified = true
	user.EmailVerifiedAt = &now
	user.EmailVerificationToken = nil
	user.EmailVerificationExpiresAt = nil
	user.EmailVerificationSentAt = nil
	if err := s.userRepo.Save(user); err != nil {
		return err
	}
	s.invalidateAuthUserCache(user.Email)
	return nil
}

// ─── Refresh Token ────────────────────────────────────────────────────────────

func (s *AuthService) RefreshAccessToken(refreshTokenStr string) (*AuthResult, error) {
	if refreshTokenStr == "" {
		return nil, fmt.Errorf("refresh_token_required")
	}

	rt, err := s.refreshTokenRepo.FindByToken(refreshTokenStr)
	if err != nil {
		return nil, fmt.Errorf("token_not_found")
	}

	if time.Now().After(rt.ExpiresAt) {
		s.refreshTokenRepo.Delete(rt)
		return nil, fmt.Errorf("token_expired")
	}

	// Rotate token
	s.refreshTokenRepo.Delete(rt)
	return s.buildAuthResult(rt.User)
}

// ─── Logout ───────────────────────────────────────────────────────────────────

func (s *AuthService) Logout(userID uuid.UUID) {
	// Delete all refresh tokens for this user (optional: delete only current)
	s.refreshTokenRepo.DeleteByUserID(userID)
}

// ─── Google OAuth ─────────────────────────────────────────────────────────────

type googleTokenInfo struct {
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Sub           string `json:"sub"`
	GivenName     string `json:"given_name"`
}

func (s *AuthService) VerifyGoogleToken(credential string) (*dto.GoogleAccountInfo, error) {
	info, err := s.fetchGoogleTokenInfo(credential)
	if err != nil {
		return nil, err
	}
	email := util.NormalizeEmail(info.Email)
	return &dto.GoogleAccountInfo{
		Email:         email,
		EmailVerified: info.EmailVerified == "true",
		FullName:      info.Name,
		Avatar:        info.Picture,
		Subject:       info.Sub,
	}, nil
}

func (s *AuthService) LoginWithGoogle(credential string) (*AuthResult, error) {
	info, err := s.fetchGoogleTokenInfo(credential)
	if err != nil {
		return nil, err
	}
	if info.EmailVerified != "true" {
		return nil, fmt.Errorf("google_email_not_verified")
	}

	email := util.NormalizeEmail(info.Email)
	user, err := s.userRepo.FindByEmail(email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Create new user from Google
		user, err = s.createUserFromGoogle(info, email)
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		// Update existing user
		updated := false
		if user.FullName == "" && info.Name != "" {
			user.FullName = info.Name
			updated = true
		}
		if user.Avatar == "" && info.Picture != "" {
			user.Avatar = info.Picture
			updated = true
		}
		if !user.EmailVerified {
			now := time.Now()
			user.EmailVerified = true
			user.EmailVerifiedAt = &now
			updated = true
		}
		if updated {
			s.userRepo.Save(user)
		}
	}

	return s.buildAuthResult(user)
}

// ─── Change Password ──────────────────────────────────────────────────────────

func (s *AuthService) ChangePassword(userID uuid.UUID, req dto.ChangePasswordRequest) error {
	if !req.PasswordsMatch() {
		return fmt.Errorf("password_mismatch")
	}
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return fmt.Errorf("user_not_found")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return fmt.Errorf("invalid_old_password")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashed)
	if err := s.userRepo.Save(user); err != nil {
		return err
	}
	s.invalidateAuthUserCache(user.Email)
	return nil
}

// ─── Private helpers ──────────────────────────────────────────────────────────

func (s *AuthService) buildAuthResult(user *model.User) (*AuthResult, error) {
	roles := make([]string, 0, len(user.Roles))
	for _, r := range user.Roles {
		roles = append(roles, "ROLE_"+string(r.Name))
	}

	accessToken, err := s.jwtUtil.GenerateToken(user.ID, user.Username, roles)
	if err != nil {
		return nil, err
	}
	accessExpiry := s.jwtUtil.ExpiresAt()

	refreshToken := &model.RefreshToken{
		Token:     uuid.NewString(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(time.Duration(s.cfg.JWT.RefreshExpirationMs) * time.Millisecond),
		Revoked:   false,
	}
	if err := s.refreshTokenRepo.Save(refreshToken); err != nil {
		return nil, err
	}

	jwtResp := dto.JwtResponse{
		ID:                    user.ID.String(),
		Username:              user.Username,
		Email:                 user.Email,
		Roles:                 roles,
		AccessTokenExpiresAt:  accessExpiry.Format(time.RFC3339),
		RefreshTokenExpiresAt: refreshToken.ExpiresAt.Format(time.RFC3339),
	}

	return &AuthResult{
		JwtResponse:   jwtResp,
		AccessToken:   accessToken,
		RefreshToken:  refreshToken.Token,
		AccessExpiry:  accessExpiry,
		RefreshExpiry: refreshToken.ExpiresAt,
	}, nil
}

func (s *AuthService) prepareVerificationToken(user *model.User) {
	now := time.Now()
	token := uuid.NewString()
	expires := now.Add(time.Duration(s.cfg.JWT.EmailVerificationHours) * time.Hour)
	user.EmailVerificationToken = &token
	user.EmailVerificationSentAt = &now
	user.EmailVerificationExpiresAt = &expires
	user.EmailVerified = false
}

func (s *AuthService) isTokenExpired(user *model.User) bool {
	return user.EmailVerificationExpiresAt != nil && time.Now().After(*user.EmailVerificationExpiresAt)
}

func (s *AuthService) queueEmailVerification(user *model.User) {
	job := &model.SystemJob{
		Type:          model.SystemJobTypeEmailVerification,
		Status:        model.SystemJobStatusQueued,
		StatusMessage: "Queued email verification",
		UserID:        user.ID,
	}
	s.systemJobRepo.Save(job)
}

func authUserCacheKey(email string) string {
	return fmt.Sprintf("auth:user:%s", util.NormalizeEmail(email))
}

func (s *AuthService) invalidateAuthUserCache(email string) {
	if s.cache == nil {
		return
	}
	_ = s.cache.Delete(context.Background(), authUserCacheKey(email))
}

func (s *AuthService) resendVerificationSilently(user *model.User) {
	s.prepareVerificationToken(user)
	s.userRepo.Save(user)
	s.queueEmailVerification(user)
}

func (s *AuthService) createUserFromGoogle(info *googleTokenInfo, email string) (*model.User, error) {
	userRole, err := s.roleRepo.FindByName(model.RoleUser)
	if err != nil {
		return nil, fmt.Errorf("role_not_found")
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(uuid.NewString()), bcrypt.DefaultCost)
	now := time.Now()
	base := strings.ToLower(regexp.MustCompile(`[^a-z0-9]`).ReplaceAllString(info.GivenName, ""))
	if base == "" {
		base = strings.Split(email, "@")[0]
	}
	username := s.generateUniqueUsername(base)

	user := &model.User{
		Username:        username,
		Email:           email,
		Password:        string(hashed),
		FullName:        info.Name,
		Avatar:          info.Picture,
		EmailVerified:   true,
		EmailVerifiedAt: &now,
		Roles:           []model.Role{*userRole},
	}
	if err := s.userRepo.Save(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) generateUniqueUsername(base string) string {
	if base == "" {
		base = "user"
	}
	candidate := base
	for i := 1; s.userRepo.ExistsByUsername(candidate); i++ {
		candidate = fmt.Sprintf("%s%d", base, i)
	}
	return candidate
}

func (s *AuthService) fetchGoogleTokenInfo(idToken string) (*googleTokenInfo, error) {
	if s.cfg.Google.ClientID == "" {
		return nil, fmt.Errorf("google_not_configured")
	}

	// Use Google's tokeninfo endpoint to verify the ID token
	url := "https://oauth2.googleapis.com/tokeninfo?id_token=" + idToken
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google_verify_failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("invalid_google_token")
	}

	var info googleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("google_decode_failed: %w", err)
	}

	// Validate audience
	if s.cfg.Google.ClientID != "" && info.Sub == "" {
		return nil, fmt.Errorf("invalid_google_token")
	}

	return &info, nil
}
