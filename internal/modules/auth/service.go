package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"github.com/hoerilahyar/lms-api/internal/modules/user"
	"github.com/hoerilahyar/lms-api/pkg/apperror"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials = apperror.ErrUnauthorized.WithMessage("Invalid email or password")
	ErrInactiveUser       = apperror.ErrForbidden.WithMessage("User account is inactive")
	ErrInvalidToken       = apperror.ErrInvalidToken.WithMessage("Invalid or expired refresh token")
)

type Service struct {
	repo       *Repository
	jwtSecret  []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewService(
	repo *Repository,
	secret string,
	accessExpireMinutes int,
	refreshExpireMinutes int,
) *Service {
	return &Service{
		repo:       repo,
		jwtSecret:  []byte(secret),
		accessTTL:  time.Duration(accessExpireMinutes) * time.Minute,
		refreshTTL: time.Duration(refreshExpireMinutes) * time.Minute,
	}
}

func (s *Service) Login(req LoginRequest) (*AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	u, err := s.repo.FindUserByEmail(email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(u.Password),
		[]byte(req.Password),
	); err != nil {
		return nil, ErrInvalidCredentials
	}

	if !u.IsActive {
		return nil, ErrInactiveUser
	}

	if err := s.repo.UpdateLastLogin(u.ID); err != nil {
		return nil, err
	}

	return s.generateTokens(u)
}

func (s *Service) Refresh(rawToken string) (*AuthResponse, error) {
	hash := hashToken(rawToken)

	token, err := s.repo.FindRefreshToken(hash)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}

	if token.RevokedAt != nil || !token.ExpiresAt.After(time.Now()) {
		return nil, ErrInvalidToken
	}

	u, err := s.repo.FindUserByID(token.UserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}

	if !u.IsActive {
		return nil, ErrInactiveUser
	}

	// Revoke the old token before issuing a new one.
	revoked, err := s.repo.RevokeRefreshToken(hash)
	if err != nil {
		return nil, err
	}
	if !revoked {
		return nil, ErrInvalidToken
	}

	return s.generateTokens(u)
}

// Logout should only revoke the refresh token belonging to the currently logged-in user.
func (s *Service) Logout(userID uint64, rawToken string) error {
	hash := hashToken(rawToken)

	token, err := s.repo.FindRefreshToken(hash)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidToken
	}
	if err != nil {
		return err
	}
	if token.UserID != userID {
		return ErrInvalidToken
	}

	revoked, err := s.repo.RevokeRefreshToken(hash)
	if err != nil {
		return err
	}
	if !revoked {
		return ErrInvalidToken
	}

	return nil
}

func (s *Service) generateTokens(u *user.User) (*AuthResponse, error) {
	roles, err := s.repo.GetRoles(u.ID)
	if err != nil {
		return nil, err
	}

	permissions, err := s.repo.GetPermissions(u.ID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	accessExpiry := now.Add(s.accessTTL)

	claims := middleware.AccessClaims{
		UserID:      u.ID,
		Roles:       roles,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strings.TrimSpace(strings.ToLower(u.Email)),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessExpiry),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	accessToken, err := jwtToken.SignedString(s.jwtSecret)
	if err != nil {
		return nil, err
	}

	refreshToken, err := generateRefreshToken()
	if err != nil {
		return nil, err
	}

	refreshRecord := &RefreshToken{
		UserID:    u.ID,
		TokenHash: hashToken(refreshToken),
		ExpiresAt: now.Add(s.refreshTTL),
	}

	if err := s.repo.CreateRefreshToken(refreshRecord); err != nil {
		return nil, err
	}

	return &AuthResponse{
		User: AuthUserResponse{
			ID:          u.ID,
			Name:        u.Name,
			Email:       u.Email,
			Roles:       roles,
			Permissions: permissions,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresAt:    accessExpiry,
	}, nil
}

func generateRefreshToken() (string, error) {
	bytes := make([]byte, 32)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
