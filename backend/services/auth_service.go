package services

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"backend/config"
	"backend/middleware"
	"backend/models"
	"backend/pipeline"
	"backend/repositories"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	users   *repositories.UserRepository
	follows *repositories.FollowRepository
	cfg     *config.Config
}

func NewAuthService(users *repositories.UserRepository, follows *repositories.FollowRepository, cfg *config.Config) *AuthService {
	return &AuthService{users: users, follows: follows, cfg: cfg}
}

type RegisterInput struct {
	Username       string
	Email          string
	PasswordHash   string
	AvatarURL      string
	Timezone       string
	AvatarFilePath string // temp path to process; empty if no avatar
}

func (s *AuthService) ProcessAvatar(tmpPath, username string) (string, error) {
	if tmpPath == "" {
		return "", nil
	}

	if err := os.MkdirAll(s.cfg.UploadDir, 0755); err != nil {
		return "", err
	}
	processedDir := s.cfg.ProcessedDir()
	if err := os.MkdirAll(processedDir, 0755); err != nil {
		return "", err
	}

	avatarName := "avatar_" + username
	avatarURL, err := pipeline.ProcessImage(tmpPath, processedDir, avatarName)
	_ = os.Remove(tmpPath)
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(filepath.Join(processedDir, avatarName+".png")); err != nil {
		return "", err
	}
	return avatarURL, nil
}

func (s *AuthService) Register(in RegisterInput) (*models.User, error) {
	user := &models.User{
		Username:     in.Username,
		Email:        in.Email,
		PasswordHash: in.PasswordHash,
		AvatarURL:    in.AvatarURL,
		Timezone:     NormalizeTimezone(in.Timezone),
	}

	if err := s.users.Create(user); err != nil {
		if s.users.IsDuplicateKey(err) {
			if in.AvatarURL != "" {
				_ = os.Remove(filepath.Join(s.cfg.ProcessedDir(), "avatar_"+in.Username+".png"))
			}
			return nil, ErrConflict
		}
		return nil, err
	}
	return user, nil
}

func (s *AuthService) Login(email, password string) (*models.User, string, error) {
	user, err := s.users.FindByEmail(email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", ErrUnauthorized
	}
	if err != nil {
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", ErrUnauthorized
	}

	token, err := s.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

func (s *AuthService) GenerateToken(userID int, username string) (string, error) {
	claims := middleware.Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}

func (s *AuthService) Unfollow(followerID, followingID int) error {
	if followerID == followingID {
		return ErrCannotUnfollow
	}
	return s.follows.Unfollow(followerID, followingID)
}

// HashPassword helper for handlers
func HashPassword(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}
